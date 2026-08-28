package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Gemini adalah client Google Gemini (ADR-006) lewat REST API.
// Prompt meminta output JSON terstruktur; response divalidasi sebelum dipakai
// (Constitution 16, 13).
type Gemini struct {
	apiKey string
	model  string
	http   *http.Client
}

func NewGemini(apiKey, model string) *Gemini {
	return &Gemini{
		apiKey: apiKey,
		model:  model,
		http:   &http.Client{Timeout: 20 * time.Second},
	}
}

const organizePrompt = `You are a personal assistant. Convert the user's message into
structured JSON. Only use information present in the message — never invent dates,
times, or details. Output this JSON shape:
{
  "intent": "create_task" | "create_reminder" | "create_note" | "create_event" | "answer" | "other",
  "confidence": <0..1>,
  "title": "<short title>",
  "type": "task" | "reminder" | "note" | "event",
  "dueDate": "<ISO date if explicit>",
  "dueTime": "<HH:MM 24h if explicit>",
  "priority": "low" | "medium" | "high" | "urgent"
}
If a required detail (like a date/time for a reminder) is missing or ambiguous,
set confidence below 0.8 so the user can confirm.
Message: `

type geminiReq struct {
	Contents         []geminiContent `json:"contents"`
	GenerationConfig genConfig       `json:"generationConfig"`
}

type genConfig struct {
	ResponseMIMEType string `json:"responseMimeType"`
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

func (g *Gemini) Organize(ctx context.Context, text string) (*Organized, error) {
	if g.apiKey == "" {
		return nil, errors.New("gemini api key not configured")
	}
	body := geminiReq{
		Contents: []geminiContent{{Parts: []map[string]string{
			{"text": organizePrompt + text},
		}}},
		GenerationConfig: genConfig{ResponseMIMEType: "application/json", Temperature: 0.2},
	}
	payload, _ := json.Marshal(body)

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", g.model, g.apiKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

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

	rawOut := gr.Candidates[0].Content.Parts[0].Text
	var out Organized
	if err := json.Unmarshal([]byte(rawOut), &out); err != nil {
		return nil, fmt.Errorf("invalid structured output: %w", err)
	}
	return &out, nil
}
