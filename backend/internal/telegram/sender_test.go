package telegram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const testToken = "123:not-a-real-token"

func newTestSender(baseURL string) *Telegram {
	s := New(testToken)
	s.baseURL = baseURL
	return s
}

func TestSendRateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"ok":false,"description":"Too Many Requests","parameters":{"retry_after":7}}`))
	}))
	defer srv.Close()

	err := newTestSender(srv.URL).SendMessage(context.Background(), 1, "hi")
	if outcome, wait := Classify(err); outcome != NotSent || wait != 7*time.Second {
		t.Fatalf("got %v %v (%v)", outcome, wait, err)
	}
}

func TestConnectionRefusedIsNotSentAndHidesToken(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	err := newTestSender(srv.URL).SendMessage(context.Background(), 1, "hi")
	if outcome, _ := Classify(err); outcome != NotSent {
		t.Fatalf("got %v (%v)", outcome, err)
	}
	if strings.Contains(err.Error(), testToken) {
		t.Fatalf("error leaks the bot token: %v", err)
	}
}

func TestTimeoutIsUnknown(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := newTestSender(srv.URL).SendMessage(ctx, 1, "hi")
	if outcome, _ := Classify(err); err == nil || outcome != Unknown {
		t.Fatalf("got %v (%v)", outcome, err)
	}
}
