package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/tpcahmad5054/ai-assistent/backend/internal/ai"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/domain"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/store"
)

type chatReq struct {
	Message        string `json:"message"`
	ConversationID string `json:"conversationId"`
}

type chatResp struct {
	Reply          string `json:"reply"`
	ConversationID string `json:"conversationId"`
}

// @Summary      Chat
// @Description  Asisten context-aware. Menjawab berdasar data user nyata
// @Description  (tasks/notes/reminders); TIDAK mengarang data (E2E-ASSISTANT-007).
// @Tags         ai
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body chatReq true "chat message"
// @Success      200 {object} chatResp
// @Failure      503 {object} httpError
// @Router       /api/v1/ai/chat [post]
func (h *AIHandler) Chat(w http.ResponseWriter, r *http.Request) {
	var req chatReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Message == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "message is required")
		return
	}
	uid := userID(r.Context())

	convID := req.ConversationID
	if convID == "" {
		conv := &domain.Conversation{ID: newID(), UserID: uid, CreatedAt: now(), UpdatedAt: now()}
		if err := h.store.CreateConversation(r.Context(), conv); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "could not create conversation")
			return
		}
		convID = conv.ID
	} else if _, err := h.store.GetConversation(r.Context(), uid, convID); err != nil {
		if errors.Is(err, store.ErrConversationNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "conversation not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "could not load conversation")
		return
	}

	history, err := h.store.ListMessages(r.Context(), uid, convID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load history")
		return
	}

	userCtx, err := h.buildUserContext(r.Context(), uid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not build context")
		return
	}

	aiReq := ai.ChatRequest{
		Message: req.Message,
		Context: userCtx,
		History: toChatHistory(history),
	}
	reply, err := h.ai.Chat(r.Context(), aiReq)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service unavailable")
		return
	}

	nowT := now()
	userMsg := &domain.Message{ID: newID(), ConversationID: convID, Role: domain.RoleUser, Text: req.Message, CreatedAt: nowT}
	assistantMsg := &domain.Message{ID: newID(), ConversationID: convID, Role: domain.RoleAssistant, Text: reply.Reply, CreatedAt: nowT}
	_ = h.store.CreateMessage(r.Context(), userMsg)
	_ = h.store.CreateMessage(r.Context(), assistantMsg)

	writeJSON(w, http.StatusOK, chatResp{Reply: reply.Reply, ConversationID: convID})
}

// buildUserContext menyusun ringkasan data nyata user utk konteks AI (SRS 7.11).
// AI TIDAK boleh mencipta di luar ini (prompt + uji E2E-ASSISTANT-007).
func (h *AIHandler) buildUserContext(ctx context.Context, uid string) (string, error) {
	var sb strings.Builder
	fmt.Fprintln(&sb, "TASKS:")
	tasks, err := h.store.ListTasks(ctx, store.TaskFilter{UserID: uid})
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		fmt.Fprintln(&sb, "(none)")
	}
	for _, t := range tasks {
		fmt.Fprintf(&sb, "- %s [%s, %s] due:%s\n", t.Title, t.Status, t.Priority, strPtrOr(t.DueDate, "none"))
	}

	fmt.Fprintln(&sb, "NOTES:")
	notes, err := h.store.ListNotes(ctx, uid)
	if err != nil {
		return "", err
	}
	if len(notes) == 0 {
		fmt.Fprintln(&sb, "(none)")
	}
	for _, n := range notes {
		fmt.Fprintf(&sb, "- %s: %s\n", strOr(n.Title, "untitled"), truncate(stripHTMLTag(n.Content), 80))
	}

	fmt.Fprintln(&sb, "REMINDERS:")
	rem, err := h.store.ListReminders(ctx, uid)
	if err != nil {
		return "", err
	}
	if len(rem) == 0 {
		fmt.Fprintln(&sb, "(none)")
	}
	for _, rd := range rem {
		fmt.Fprintf(&sb, "- %s at %s\n", rd.Title, rd.RemindAt)
	}
	return sb.String(), nil
}

// @Summary      List conversations
// @Description  Daftar konversasi assistant milik user.
// @Tags         ai
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.Conversation
// @Router       /api/v1/conversations [get]
func (h *AIHandler) ListConversations(w http.ResponseWriter, r *http.Request) {
	cs, err := h.store.ListConversations(r.Context(), userID(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list conversations")
		return
	}
	if cs == nil {
		cs = []domain.Conversation{}
	}
	writeJSON(w, http.StatusOK, cs)
}

func toChatHistory(ms []domain.Message) []ai.ChatMessage {
	out := make([]ai.ChatMessage, 0, len(ms))
	for _, m := range ms {
		out = append(out, ai.ChatMessage{Role: m.Role, Text: m.Text})
	}
	return out
}

func strPtrOr(p *string, def string) string {
	if p == nil {
		return def
	}
	return *p
}

func strOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// stripHTMLTag menghapus tag HTML dari konten note yang disimpan rich-text,
// agar konteks AI tetap teks bersih (bukan tag). Decode entity dasar + collapse spasi.
func stripHTMLTag(s string) string {
	if !strings.Contains(s, "<") {
		return strings.Join(strings.Fields(s), " ")
	}
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch r {
		case '<':
			inTag = true
		case '>':
			inTag = false
		default:
			if !inTag {
				b.WriteRune(r)
			}
		}
	}
	out := strings.NewReplacer(
		"&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'",
	).Replace(b.String())
	return strings.Join(strings.Fields(out), " ")
}
