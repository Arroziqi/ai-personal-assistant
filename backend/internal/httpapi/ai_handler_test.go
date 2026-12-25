package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
)

type failAI struct{}

func (failAI) Organize(_ context.Context, _ string) (*ai.Organized, error) {
	return nil, errors.New("gemini down")
}
func (failAI) Summarize(_ context.Context, _ string) (*ai.Summary, error) {
	return nil, errors.New("gemini down")
}
func (failAI) Extract(_ context.Context, _ string) (*ai.Extracted, error) {
	return nil, errors.New("gemini down")
}
func (failAI) Chat(_ context.Context, _ ai.ChatRequest) (*ai.ChatReply, error) {
	return nil, errors.New("gemini down")
}

// E2E-AI-ERROR-001: AI service unavailable → 503, no fabricated data.
func TestAIOrganizeUnavailable(t *testing.T) {
	h := &AIHandler{ai: failAI{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ai/organize",
		strings.NewReader(`{"text":"Remind me tomorrow to call Budi"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Organize(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("E2E-AI-ERROR-001 want 503, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ai_unavailable") {
		t.Fatalf("expected ai_unavailable in body, got %s", rec.Body.String())
	}
}
