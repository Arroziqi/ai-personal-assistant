package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/tpcahmad5054/ai-assistent/backend/internal/ai"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/domain"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/store"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/telegram"
)

// TelegramHandler memproses webhook reminder dari Telegram (SRS 7.17, 7.20).
type TelegramHandler struct {
	store  *store.Postgres
	ai     ai.Client
	sender telegram.Sender
}

type tgUpdate struct {
	Message struct {
		Chat  struct{ ID int64 `json:"id"` } `json:"chat"`
		From  struct{ ID int64 `json:"id"` } `json:"from"`
		Text  string                        `json:"text"`
	} `json:"message"`
}

// @Summary      Telegram webhook
// @Description  Terima pesan Telegram, normalisasi → AI → task/reminder, balas.
// @Description  Sender yang tak terhubung TIDAK memodifikasi data (E2E-TELEGRAM-007).
// @Tags         integrations
// @Accept       json
// @Success      200
// @Router       /webhooks/telegram [post]
func (h *TelegramHandler) Webhook(w http.ResponseWriter, r *http.Request) {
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

	reply := h.applyIntent(r.Context(), uid, out)
	_ = h.sender.SendMessage(r.Context(), chatID, reply)
	w.WriteHeader(http.StatusOK)
}

// applyIntent membuat task/reminder atau menaruh ke inbox sesuai hasil AI,
// lalu mengembalikan kalimat balasan.
func (h *TelegramHandler) applyIntent(ctx context.Context, uid string, out *ai.Organized) string {
	title := out.Title
	if title == "" {
		title = "captured item"
	}

	isReminder := out.Intent == "create_reminder" || out.Type == "reminder"

	if isReminder {
		if out.DueDate != "" {
			rm := &domain.Reminder{ID: newID(), UserID: uid, Title: title, RemindAt: buildRemindAt(out.DueDate, out.DueTime), CreatedAt: now(), UpdatedAt: now()}
			if h.store.CreateReminder(ctx, rm) == nil {
				return fmt.Sprintf("Done. I'll remind you: %s at %s.", title, buildRemindAt(out.DueDate, out.DueTime))
			}
		}
		return h.saveToInbox(ctx, uid, title, "Saya belum yakin detilnya, jadi saya simpan ke Inbox.")
	}

	// task tanpa tanggal tetap dibuat (E2E-TELEGRAM-005 / E2E-ASSISTANT-005)
	t := &domain.Task{ID: newID(), UserID: uid, Title: title, Status: domain.TaskStatusTodo, Priority: out.Priority, DueDate: strPtrOrNil(out.DueDate), DueTime: strPtrOrNil(out.DueTime), CreatedAt: now(), UpdatedAt: now()}
	if h.store.CreateTask(ctx, t) == nil {
		return fmt.Sprintf("Done. Task created: %s", title)
	}
	return h.saveToInbox(ctx, uid, title, "Task tak bisa dibuat, jadi saya simpan ke Inbox.")
}

func (h *TelegramHandler) saveToInbox(ctx context.Context, uid, title, msg string) string {
	it := &domain.InboxItem{ID: newID(), UserID: uid, Source: "telegram", Content: title, ContentType: "text", ProcessingStatus: domain.InboxUnprocessed, CreatedAt: now()}
	_ = h.store.CreateInboxItem(ctx, it)
	return msg
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// buildRemindAt menggabungkan date + time jadi RFC3339 (default 12:00 bila tanpa time).
func buildRemindAt(date, timeStr string) string {
	if timeStr == "" {
		return date + "T12:00:00Z"
	}
	return date + "T" + timeStr + ":00Z"
}

func strPtr(s string) *string { return &s }
