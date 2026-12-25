// Package ai menyediakan abstraction AI provider.
// 9router (OpenAI-compatible) primary client.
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

// OpenAICompat adalah client untuk 9router (OpenAI-compatible API).
type OpenAICompat struct {
	baseURL string
	apiKey  string
	model   string
	loc     *time.Location
	http    *http.Client
}

func NewOpenAICompat(baseURL, apiKey, model string, loc *time.Location) *OpenAICompat {
	// Ensure trailing slash
	url := strings.TrimRight(baseURL, "/")
	return &OpenAICompat{
		baseURL: url,
		apiKey:  apiKey,
		model:   model,
		loc:     loc,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// (prompts shared with other providers — see client.go)

type openaiReq struct {
	Model       string      `json:"model"`
	Messages    []openaiMsg `json:"messages"`
	Temperature float64     `json:"temperature"`
	Stream      bool        `json:"stream"`
}

type openaiMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (o *OpenAICompat) call(ctx context.Context, prompt string) (string, error) {
	if o.apiKey == "" {
		return "", errors.New("AI API key not configured")
	}
	body := openaiReq{
		Model: o.model,
		Messages: []openaiMsg{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.2,
		Stream:      false, // 9router defaults to SSE; force JSON response
	}
	payload, _ := json.Marshal(body)

	url := o.baseURL + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openai http %d: %s", resp.StatusCode, string(raw))
	}

	var or openaiResp
	if err := json.Unmarshal(raw, &or); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}
	if or.Error != nil {
		return "", fmt.Errorf("openai error: %s", or.Error.Message)
	}
	if len(or.Choices) == 0 || or.Choices[0].Message.Content == "" {
		return "", errors.New("openai returned no content")
	}
	return strings.TrimSpace(or.Choices[0].Message.Content), nil
}

// extractJSON mencari JSON di response (beberapa model kasih ```json ...``` atau teks extra)
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	// Jika sudah JSON valid
	if len(s) > 0 && (s[0] == '{' || s[0] == '[') {
		return s
	}
	// Cari JSON di dalam markdown code block
	if idx := strings.Index(s, "```json"); idx >= 0 {
		start := idx + 7
		if end := strings.Index(s[start:], "```"); end >= 0 {
			return strings.TrimSpace(s[start : start+end])
		}
	}
	// Fallback: cari { pertama dan } terakhir
	first := strings.Index(s, "{")
	last := strings.LastIndex(s, "}")
	if first >= 0 && last >= 0 && last > first {
		return s[first : last+1]
	}
	return s
}

func (o *OpenAICompat) Organize(ctx context.Context, text string) (*Organized, error) {
	raw, err := o.call(ctx, buildOrganizePrompt(text, time.Now().In(o.loc)))
	if err != nil {
		return nil, err
	}
	var out Organized
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		return nil, fmt.Errorf("invalid structured output: %w", err)
	}
	return &out, nil
}

func (o *OpenAICompat) Summarize(ctx context.Context, content string) (*Summary, error) {
	raw, err := o.call(ctx, summarizePrompt+content)
	if err != nil {
		return nil, err
	}
	var out Summary
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		return nil, fmt.Errorf("invalid summary output: %w", err)
	}
	return &out, nil
}

func (o *OpenAICompat) Extract(ctx context.Context, content string) (*Extracted, error) {
	raw, err := o.call(ctx, extractPrompt+content)
	if err != nil {
		return nil, err
	}
	var out Extracted
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		return nil, fmt.Errorf("invalid extract output: %w", err)
	}
	return &out, nil
}

func (o *OpenAICompat) Chat(ctx context.Context, req ChatRequest) (*ChatReply, error) {
	prompt := strings.ReplaceAll(chatPrompt, "{PREFIX context}", req.Context)
	prompt = strings.ReplaceAll(prompt, "{HISTORY}", historyString(req.History))
	prompt = strings.ReplaceAll(prompt, "{MESSAGE}", req.Message)

	raw, err := o.call(ctx, prompt)
	if err != nil {
		return nil, err
	}
	var out ChatReply
	if err := json.Unmarshal([]byte(extractJSON(raw)), &out); err != nil {
		return nil, fmt.Errorf("invalid chat output: %w", err)
	}
	return &out, nil
}
