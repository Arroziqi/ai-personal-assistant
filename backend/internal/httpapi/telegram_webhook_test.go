package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

func postUpdate(h *TelegramHandler, secret, body string) int {
	req := httptest.NewRequest(http.MethodPost, "/webhooks/telegram", strings.NewReader(body))
	if secret != "" {
		req.Header.Set(secretHeader, secret)
	}
	rec := httptest.NewRecorder()
	h.Webhook(rec, req)
	return rec.Code
}

func TestWebhookSecret(t *testing.T) {
	for _, tc := range []struct {
		name          string
		secret        string
		requireSecret bool
		sent          string
		want          int
	}{
		{"correct", "s3cret", true, "s3cret", http.StatusOK},
		{"wrong", "s3cret", true, "guess", http.StatusUnauthorized},
		{"missing", "s3cret", true, "", http.StatusUnauthorized},
		{"bot configured without a secret", "", true, "", http.StatusUnauthorized},
		{"no bot configured (local development)", "", false, "", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &TelegramHandler{secret: tc.secret, requireSecret: tc.requireSecret}
			if got := postUpdate(h, tc.sent, `{}`); got != tc.want {
				t.Fatalf("want %d, got %d", tc.want, got)
			}
		})
	}
}

type scriptedAI struct {
	failAI
	out  *ai.Organized
	chat ai.ChatRequest
}

func (s *scriptedAI) Organize(context.Context, string) (*ai.Organized, error) { return s.out, nil }
func (s *scriptedAI) Chat(_ context.Context, req ai.ChatRequest) (*ai.ChatReply, error) {
	s.chat = req
	return &ai.ChatReply{Reply: "You have one task."}, nil
}

type recordingSender struct{ last string }

func (r *recordingSender) SendMessage(_ context.Context, _ int64, text string) error {
	r.last = text
	return nil
}

func TestTelegramMessageBecomes(t *testing.T) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		dbURL = "postgres://localhost:5432/aiassist_test?sslmode=disable"
	}
	ctx := context.Background()
	st, err := store.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	jakarta := time.FixedZone("Asia/Jakarta", 7*60*60)
	tomorrow := time.Now().In(jakarta).AddDate(0, 0, 1).Format("2006-01-02")
	yesterday := time.Now().In(jakarta).AddDate(0, 0, -1).Format("2006-01-02")

	for i, tc := range []struct {
		name                     string
		out                      ai.Organized
		tasks, reminders, inboxN int
		reply                    string
	}{
		{"clear reminder", ai.Organized{Intent: "create_reminder", Confidence: .95, Title: "Call Budi", DueDate: tomorrow, DueTime: "10:00"}, 0, 1, 0, "10:00"},
		{"clear task", ai.Organized{Intent: "create_task", Confidence: .95, Title: "Call Budi", Priority: "bogus"}, 1, 0, 0, "Call Budi"},
		{"low confidence task", ai.Organized{Intent: "create_task", Confidence: .5, Title: "Call Budi"}, 0, 0, 1, "Inbox"},
		{"low confidence reminder with a date", ai.Organized{Intent: "create_reminder", Confidence: .5, Title: "Call Budi", DueDate: tomorrow}, 0, 0, 1, "Inbox"},
		{"reminder without a date", ai.Organized{Intent: "create_reminder", Confidence: .95, Title: "Call Budi"}, 0, 0, 1, "Inbox"},
		{"reminder in the past", ai.Organized{Intent: "create_reminder", Confidence: .95, Title: "Call Budi", DueDate: yesterday}, 0, 0, 1, "Inbox"},
		{"unsupported intent", ai.Organized{Intent: "other", Confidence: .95, Title: "Call Budi"}, 0, 0, 1, "Inbox"},
		{"question", ai.Organized{Intent: "answer", Confidence: .95, Title: "Tasks"}, 0, 0, 0, "one task"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uid := newID()
			account := fmt.Sprintf("%d%02d", os.Getpid(), i)
			u := &domain.User{ID: uid, Name: "T", Email: uid + "@example.test", PasswordHash: "x"}
			if err := st.CreateUser(ctx, u); err != nil {
				t.Fatal(err)
			}
			if _, err := st.LinkTelegramFromBot(ctx, uid, account); err != nil {
				t.Fatal(err)
			}
			scripted, sender := &scriptedAI{out: &tc.out}, &recordingSender{}
			h := &TelegramHandler{store: st, ai: scripted, sender: sender, loc: jakarta}

			body, _ := json.Marshal(map[string]any{"message": map[string]any{
				"chat": map[string]any{"id": 1}, "from": map[string]json.Number{"id": json.Number(account)}, "text": "original words",
			}})
			if code := postUpdate(h, "", string(body)); code != http.StatusOK {
				t.Fatalf("status %d", code)
			}

			tasks, err1 := st.ListTasks(ctx, store.TaskFilter{UserID: uid})
			reminders, err2 := st.ListReminders(ctx, uid)
			inbox, err3 := st.ListInboxItems(ctx, uid)
			if err := errors.Join(err1, err2, err3); err != nil {
				t.Fatal(err)
			}
			if len(tasks) != tc.tasks || len(reminders) != tc.reminders || len(inbox) != tc.inboxN {
				t.Fatalf("tasks %d reminders %d inbox %d, want %d %d %d", len(tasks), len(reminders), len(inbox), tc.tasks, tc.reminders, tc.inboxN)
			}
			if !strings.Contains(sender.last, tc.reply) {
				t.Fatalf("reply %q should contain %q", sender.last, tc.reply)
			}
			// 10:00 in Jakarta is 03:00 UTC; it used to be stored as 10:00 UTC.
			if tc.reminders == 1 && reminders[0].RemindAt != tomorrow+"T03:00:00Z" {
				t.Fatalf("remindAt %s", reminders[0].RemindAt)
			}
			if tc.inboxN == 1 && inbox[0].Content != "original words" {
				t.Fatalf("inbox must keep the user's words, got %q", inbox[0].Content)
			}
			if tc.out.Intent == "answer" && !strings.Contains(scripted.chat.Context, "TASKS:") {
				t.Fatal("the answer must be based on the user's data")
			}
		})
	}
}
