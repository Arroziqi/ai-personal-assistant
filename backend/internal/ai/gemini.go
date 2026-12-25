package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Gemini adalah client Google Gemini (ADR-006) lewat REST API.
// Setiap response minta output JSON terstruktur; hasil divalidasi sebelum dipakai
// (Constitution 16, 13).
type Gemini struct {
	apiKey string
	model  string
	loc    *time.Location
	http   *http.Client
}

func NewGemini(apiKey, model string, loc *time.Location) *Gemini {
	return &Gemini{
		apiKey: apiKey,
		model:  model,
		loc:    loc,
		http:   &http.Client{Timeout: 30 * time.Second},
	}
}

// (prompts shared with other providers — see client.go)

type geminiReq struct {
	Contents         []geminiContent `json:"contents"`
	GenerationConfig genConfig       `json:"generationConfig"`
}

type genConfig struct {
	ResponseMIMEType string  `json:"responseMimeType"`
	Temperature      float64 `json:"temperature"`
}

type geminiContent struct {
	Parts []map[string]string `json:"parts"`
}

type geminiResp struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// generate mengirim prompt dan mengembalikan raw JSON dari Gemini.
func (g *Gemini) generate(ctx context.Context, prompt string) ([]byte, error) {
	if g.apiKey == "" {
		return nil, errors.New("gemini api key not configured")
	}
	body := geminiReq{
		Contents: []geminiContent{{Parts: []map[string]string{{"text": prompt}}}},
		GenerationConfig: genConfig{
			ResponseMIMEType: "application/json",
			Temperature:      0.2,
		},
	}
	payload, _ := json.Marshal(body)

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", g.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	// Header, not ?key=: transport errors print the URL and would leak the key.
	req.Header.Set("x-goog-api-key", g.apiKey)

	resp, err := g.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini http %d: %s", resp.StatusCode, string(raw))
	}

	var gr geminiResp
	if err := json.Unmarshal(raw, &gr); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	if gr.Error != nil {
		return nil, fmt.Errorf("gemini error: %s", gr.Error.Message)
	}
	if len(gr.Candidates) == 0 || len(gr.Candidates[0].Content.Parts) == 0 {
		return nil, errors.New("gemini returned no content")
	}
	return []byte(gr.Candidates[0].Content.Parts[0].Text), nil
}

func (g *Gemini) Organize(ctx context.Context, text string) (*Organized, error) {
	raw, err := g.generate(ctx, buildOrganizePrompt(text, time.Now().In(g.loc)))
	if err != nil {
		return nil, err
	}
	var out Organized
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid structured output: %w", err)
	}
	return &out, nil
}

func (g *Gemini) Summarize(ctx context.Context, content string) (*Summary, error) {
	raw, err := g.generate(ctx, summarizePrompt+content)
	if err != nil {
		return nil, err
	}
	var out Summary
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid summary output: %w", err)
	}
	return &out, nil
}

func (g *Gemini) Extract(ctx context.Context, content string) (*Extracted, error) {
	raw, err := g.generate(ctx, extractPrompt+content)
	if err != nil {
		return nil, err
	}
	var out Extracted
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid extract output: %w", err)
	}
	return &out, nil
}

func (g *Gemini) Chat(ctx context.Context, req ChatRequest) (*ChatReply, error) {
	prompt := strings.ReplaceAll(chatPrompt, "{PREFIX context}", req.Context)
	prompt = strings.ReplaceAll(prompt, "{HISTORY}", historyString(req.History))
	prompt = strings.ReplaceAll(prompt, "{MESSAGE}", req.Message)
	raw, err := g.generate(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var out ChatReply
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("invalid chat output: %w", err)
	}
	return &out, nil
}
