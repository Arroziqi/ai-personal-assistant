package ai

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Without the current time a model cannot resolve "tomorrow" (E2E-CAPTURE-002).
func TestOrganizePromptHasCurrentTime(t *testing.T) {
	jakarta := time.FixedZone("Asia/Jakarta", 7*60*60)
	p := buildOrganizePrompt("Call Budi tomorrow at 10 AM", time.Date(2026, 9, 1, 9, 0, 0, 0, jakarta))
	for _, want := range []string{"Tuesday 2026-09-01 09:00", "Asia/Jakarta", "Message: Call Budi tomorrow at 10 AM"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt is missing %q", want)
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGeminiKeyIsNotInErrors(t *testing.T) {
	const key = "not-a-real-key"
	g := NewGemini(key, "m", time.UTC)
	var header string
	g.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		header = r.Header.Get("x-goog-api-key")
		return nil, errors.New("network down")
	})
	_, err := g.Organize(context.Background(), "x")
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatalf("want an error without the key, got %v", err)
	}
	if header != key {
		t.Fatal("key must be sent in the x-goog-api-key header")
	}
}
