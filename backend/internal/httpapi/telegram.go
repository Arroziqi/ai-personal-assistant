package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/telegram"
)

// TelegramHandler memproses webhook reminder dari Telegram (SRS 7.17, 7.20).
type TelegramHandler struct {
	store  *store.Postgres
	ai     ai.Client
	sender telegram.Sender
	loc    *time.Location
	secret string
	// requireSecret is set when a real bot is configured. The webhook then
	// rejects every call if the secret is missing, instead of trusting anyone.
	requireSecret bool
}

// secretHeader is sent by Telegram when setWebhook was given a secret_token.
const secretHeader = "X-Telegram-Bot-Api-Secret-Token"

func (h *TelegramHandler) authentic(r *http.Request) bool {
	if h.secret == "" {
		return !h.requireSecret
	}
	return subtle.ConstantTimeCompare([]byte(r.Header.Get(secretHeader)), []byte(h.secret)) == 1
}

type tgUpdate struct {
	Message struct {
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
		From struct {
			ID int64 `json:"id"`
		} `json:"from"`
		Text string `json:"text"`
	} `json:"message"`
}

// @Summary      Telegram webhook
// @Description  Terima pesan Telegram. Alur:
// @Description  1. /start <token>  → consume link token, bind from.id ke user (E2E-TELEGRAM-001)
// @Description  2. Pesan biasa dari sender terhubung → AI → task/reminder (E2E-TELEGRAM-003/005)
// @Description  3. Pesan dari sender tak terhubung → ack 200, no-op (E2E-TELEGRAM-007)
// @Tags         integrations
// @Accept       json
// @Param        X-Telegram-Bot-Api-Secret-Token header string false "secret_token given to setWebhook"
// @Success      200
// @Failure      401 {object} httpError "missing or wrong secret token"
// @Router       /webhooks/telegram [post]
func (h *TelegramHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	if !h.authentic(r) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "invalid webhook secret")
		return
	}
	var upd tgUpdate
	if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
		// webhook tak bisa di-parse -> ack 200 tanpa aksi
		w.WriteHeader(http.StatusOK)
		return
	}
	msg := upd.Message
	if msg.Text == "" {
		w.WriteHeader(http.StatusOK)
		return
	}
	chatID := msg.Chat.ID
	fromID := fmt.Sprintf("%d", msg.From.ID)

	// /start <token> handled BEFORE authorization check: sender belum
	// terhubung di titik ini — justru itulah yang mau di-bind.
	if token, ok := parseStartToken(msg.Text); ok {
		h.handleStart(r.Context(), fromID, chatID, token)
		w.WriteHeader(http.StatusOK)
		return
	}

	// E2E-TELEGRAM-007: hanya sender yang terhubung (authorization)
	uid, err := h.store.GetUserIDByIntegration(r.Context(), "telegram", fromID)
	if err != nil || uid == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// AI process (SRS 7.5)
	out, err := h.ai.Organize(r.Context(), msg.Text)
	if err != nil {
		_ = h.sender.SendMessage(r.Context(), chatID, "Sorry, I couldn't process that.")
		w.WriteHeader(http.StatusOK)
		return
	}

	reply := h.applyIntent(r.Context(), uid, msg.Text, out)
	_ = h.sender.SendMessage(r.Context(), chatID, reply)
	w.WriteHeader(http.StatusOK)
}

// parseStartToken extract token dari "/start <token>" atau "/start<token>".
// Return ("", false) bila bukan command /start.
func parseStartToken(text string) (string, bool) {
	t := strings.TrimSpace(text)
	if !strings.HasPrefix(t, "/start") {
		return "", false
	}
	rest := strings.TrimSpace(strings.TrimPrefix(t, "/start"))
	if rest == "" {
		return "", true // /start tanpa token — treat as command tapi no-op
	}
	return rest, true
}

// handleStart consume link token + bind from.id. Reply singkat ke user.
// Idempotent: token invalid/expired → diam.
func (h *TelegramHandler) handleStart(ctx context.Context, fromID string, chatID int64, token string) {
	uid, err := h.store.ConsumeLinkToken(ctx, token)
	if err != nil || uid == "" {
		_ = h.sender.SendMessage(ctx, chatID,
			"Link expired or invalid. Please generate a new one from the app.")
		return
	}
	// deteksi akun ganti
	if existing, _ := h.store.GetUserIDByTelegramAccount(ctx, fromID); existing != "" && existing != uid {
		_ = h.sender.SendMessage(ctx, chatID,
			"This Telegram account is already linked to another user.")
		return
	}
	if _, err := h.store.LinkTelegramFromBot(ctx, uid, fromID); err != nil {
		_ = h.sender.SendMessage(ctx, chatID, "Failed to link account. Try again later.")
		return
	}
	_ = h.sender.SendMessage(ctx, chatID, "Linked! Send me any message and I'll organize it for you.")
}

// applyIntent turns the AI result into a task, a reminder or an answer. Anything
// uncertain goes to the inbox with the user's original words, never a guess
// (Constitution 15).
func (h *TelegramHandler) applyIntent(ctx context.Context, uid, text string, out *ai.Organized) string {
	if out.Intent == "answer" {
		return h.answer(ctx, uid, text)
	}
	if out.RequiresConfirmation() || out.Title == "" {
		return h.saveToInbox(ctx, uid, text)
	}

	switch {
	case out.Intent == "create_reminder" || out.Type == "reminder":
		at, err := remindAt(out.DueDate, out.DueTime, h.loc)
		if err != nil || !at.After(time.Now()) {
			return h.saveToInbox(ctx, uid, text)
		}
		rm := &domain.Reminder{ID: newID(), UserID: uid, Title: out.Title, RemindAt: at.UTC().Format(time.RFC3339), CreatedAt: now(), UpdatedAt: now()}
		if err := h.store.CreateReminder(ctx, rm); err != nil {
			return h.saveToInbox(ctx, uid, text)
		}
		return fmt.Sprintf("Done. I'll remind you: %s on %s.", out.Title, at.Format("Mon 2 Jan 2006 at 15:04"))

	case out.Intent == "create_task" || out.Type == "task":
		// A task without a date is still a valid task (E2E-TELEGRAM-005).
		t := &domain.Task{ID: newID(), UserID: uid, Title: out.Title, Status: domain.TaskStatusTodo, Priority: validPriority(out.Priority), DueDate: strPtrOrNil(out.DueDate), DueTime: strPtrOrNil(out.DueTime), CreatedAt: now(), UpdatedAt: now()}
		if err := h.store.CreateTask(ctx, t); err != nil {
			return h.saveToInbox(ctx, uid, text)
		}
		return fmt.Sprintf("Done. Task created: %s", out.Title)
	}
	return h.saveToInbox(ctx, uid, text)
}

// answer replies from the user's own data and changes nothing (E2E-TELEGRAM-004, -006).
func (h *TelegramHandler) answer(ctx context.Context, uid, question string) string {
	userCtx, err := buildUserContext(ctx, h.store, uid, time.Now().In(h.loc))
	if err != nil {
		return "Sorry, I couldn't read your data right now."
	}
	reply, err := h.ai.Chat(ctx, ai.ChatRequest{Message: question, Context: userCtx})
	if err != nil {
		return "Sorry, I couldn't process that."
	}
	return reply.Reply
}

func (h *TelegramHandler) saveToInbox(ctx context.Context, uid, text string) string {
	it := &domain.InboxItem{ID: newID(), UserID: uid, Source: "telegram", Content: text, ContentType: "text", ProcessingStatus: domain.InboxUnprocessed, CreatedAt: now()}
	if err := h.store.CreateInboxItem(ctx, it); err != nil {
		return "Sorry, I couldn't save that. Please send it again."
	}
	return "I'm not sure about the details, so I saved this to your Inbox."
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func validPriority(p string) string {
	switch p {
	case domain.TaskPriorityLow, domain.TaskPriorityHigh, domain.TaskPriorityUrgent:
		return p
	}
	return domain.TaskPriorityMedium
}

// remindAt reads the date and time in the user's timezone (12:00 when no time is given).
func remindAt(date, clock string, loc *time.Location) (time.Time, error) {
	if clock == "" {
		clock = "12:00"
	}
	return time.ParseInLocation("2006-01-02 15:04", date+" "+clock, loc)
}
