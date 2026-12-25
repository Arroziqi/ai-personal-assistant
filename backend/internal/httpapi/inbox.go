package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type InboxHandler struct {
	store *store.Postgres
	ai    ai.Client
}

type createInboxReq struct {
	Source      string `json:"source"`
	Content     string `json:"content"`
	ContentType string `json:"contentType"`
}

// @Summary      List inbox items
// @Description  Daftar capture milik user.
// @Tags         inbox
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.InboxItem
// @Router       /api/v1/inbox [get]
func (h *InboxHandler) List(w http.ResponseWriter, r *http.Request) {
	uid := userID(r.Context())
	items, err := h.store.ListInboxItems(r.Context(), uid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list inbox")
		return
	}
	if items == nil {
		items = []domain.InboxItem{}
	}
	writeJSON(w, http.StatusOK, items)
}

// @Summary      Create inbox item (capture)
// @Description  Simpan capture baru (unprocessed).
// @Tags         inbox
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body createInboxReq true "capture"
// @Success      201 {object} domain.InboxItem
// @Failure      422 {object} httpError
// @Router       /api/v1/inbox [post]
func (h *InboxHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createInboxReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "content is required")
		return
	}
	source := req.Source
	if source == "" {
		source = "ios"
	}
	contentType := req.ContentType
	if contentType == "" {
		contentType = "text"
	}
	it := &domain.InboxItem{
		ID: newID(), UserID: userID(r.Context()), Source: source,
		Content: req.Content, ContentType: contentType,
		ProcessingStatus: domain.InboxUnprocessed,
		CreatedAt:        now(),
	}
	if err := h.store.CreateInboxItem(r.Context(), it); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not create inbox item")
		return
	}
	writeJSON(w, http.StatusCreated, it)
}

// @Summary      Process inbox item
// @Description  Jalankan AI utk capture, simpan hasil terstruktur, tandai processed.
// @Description  AI TIDAK langsung memutasi data lain (SRS 19/20).
// @Tags         inbox
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "inbox item id"
// @Success      200 {object} domain.InboxItem
// @Failure      404 {object} httpError
// @Failure      503 {object} httpError
// @Router       /api/v1/inbox/{id}/process [post]
func (h *InboxHandler) Process(w http.ResponseWriter, r *http.Request) {
	if h.ai == nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service not configured")
		return
	}
	id := r.PathValue("id")
	uid := userID(r.Context())

	// ambil konten capture utk diproses
	items, err := h.store.ListInboxItems(r.Context(), uid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not read inbox")
		return
	}
	var content string
	found := false
	for _, it := range items {
		if it.ID == id {
			content = it.Content
			found = true
		}
	}
	if !found {
		writeError(w, http.StatusNotFound, "not_found", "inbox item not found")
		return
	}

	out, err := h.ai.Organize(r.Context(), content)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service unavailable")
		return
	}
	result, _ := json.Marshal(out)
	updated, err := h.store.ProcessInboxItem(r.Context(), uid, id, result)
	if errors.Is(err, store.ErrInboxNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "inbox item not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not process inbox item")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// @Summary      Delete inbox item
// @Description  Hapus capture.
// @Tags         inbox
// @Security     BearerAuth
// @Param        id path string true "inbox item id"
// @Success      204
// @Failure      404 {object} httpError
// @Router       /api/v1/inbox/{id} [delete]
func (h *InboxHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.store.DeleteInboxItem(r.Context(), userID(r.Context()), r.PathValue("id"))
	if errors.Is(err, store.ErrInboxNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "inbox item not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not delete inbox item")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
