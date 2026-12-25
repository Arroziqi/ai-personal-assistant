package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type NoteHandler struct {
	store *store.Postgres
}

type createNoteReq struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type updateNoteReq struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

// @Summary      List notes
// @Description  Daftar note milik user.
// @Tags         notes
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.Note
// @Router       /api/v1/notes [get]
func (h *NoteHandler) List(w http.ResponseWriter, r *http.Request) {
	ns, err := h.store.ListNotes(r.Context(), userID(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list notes")
		return
	}
	if ns == nil {
		ns = []domain.Note{}
	}
	writeJSON(w, http.StatusOK, ns)
}

// @Summary      Create note
// @Description  Buat note baru (title boleh kosong; E2E-NOTE-001).
// @Tags         notes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body createNoteReq true "note"
// @Success      201 {object} domain.Note
// @Failure      422 {object} httpError
// @Router       /api/v1/notes [post]
func (h *NoteHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createNoteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "content is required")
		return
	}
	n := &domain.Note{
		ID: newID(), UserID: userID(r.Context()), Title: req.Title,
		Content: req.Content, CreatedAt: now(), UpdatedAt: now(),
	}
	if err := h.store.CreateNote(r.Context(), n); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not create note")
		return
	}
	writeJSON(w, http.StatusCreated, n)
}

// @Summary      Get note
// @Description  Detail note by id.
// @Tags         notes
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "note id"
// @Success      200 {object} domain.Note
// @Failure      404 {object} httpError
// @Router       /api/v1/notes/{id} [get]
func (h *NoteHandler) Get(w http.ResponseWriter, r *http.Request) {
	n, err := h.store.GetNote(r.Context(), userID(r.Context()), r.PathValue("id"))
	if errors.Is(err, store.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "note not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not get note")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

// @Summary      Update note
// @Description  Perbarui title dan/atau content.
// @Tags         notes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "note id"
// @Param        body body updateNoteReq true "patch"
// @Success      200 {object} domain.Note
// @Failure      404 {object} httpError
// @Router       /api/v1/notes/{id} [patch]
func (h *NoteHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req updateNoteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	n, err := h.store.UpdateNote(r.Context(), userID(r.Context()), r.PathValue("id"), req.Title, req.Content)
	if errors.Is(err, store.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "note not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not update note")
		return
	}
	writeJSON(w, http.StatusOK, n)
}

// @Summary      Delete note
// @Description  Hapus note.
// @Tags         notes
// @Security     BearerAuth
// @Param        id path string true "note id"
// @Success      204
// @Failure      404 {object} httpError
// @Router       /api/v1/notes/{id} [delete]
func (h *NoteHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.store.DeleteNote(r.Context(), userID(r.Context()), r.PathValue("id"))
	if errors.Is(err, store.ErrNoteNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "note not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not delete note")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
