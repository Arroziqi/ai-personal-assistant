package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type ReminderHandler struct {
	store *store.Postgres
}

type createReminderReq struct {
	Title    string  `json:"title"`
	RemindAt string  `json:"remindAt"`
	TaskID   *string `json:"taskId"`
}

type updateReminderReq struct {
	Title    *string `json:"title"`
	RemindAt *string `json:"remindAt"`
}

// @Summary      List reminders
// @Description  Seluruh reminder user (terdekat dulu).
// @Tags         reminders
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.Reminder
// @Router       /api/v1/reminders [get]
func (h *ReminderHandler) List(w http.ResponseWriter, r *http.Request) {
	rs, err := h.store.ListReminders(r.Context(), userID(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list reminders")
		return
	}
	if rs == nil {
		rs = []domain.Reminder{}
	}
	writeJSON(w, http.StatusOK, rs)
}

// @Summary      List upcoming reminders
// @Description  Reminder dengan remindAt >= sekarang (E2E-REMINDER-002).
// @Tags         reminders
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.Reminder
// @Router       /api/v1/reminders/upcoming [get]
func (h *ReminderHandler) ListUpcoming(w http.ResponseWriter, r *http.Request) {
	rs, err := h.store.ListUpcomingReminders(r.Context(), userID(r.Context()))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list upcoming reminders")
		return
	}
	if rs == nil {
		rs = []domain.Reminder{}
	}
	writeJSON(w, http.StatusOK, rs)
}

// @Summary      Create reminder
// @Description  Buat reminder baru (E2E-REMINDER-001).
// @Tags         reminders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body createReminderReq true "reminder"
// @Success      201 {object} domain.Reminder
// @Failure      422 {object} httpError
// @Router       /api/v1/reminders [post]
func (h *ReminderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createReminderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Title == "" || req.RemindAt == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "title and remindAt are required")
		return
	}
	if _, err := time.Parse(time.RFC3339, req.RemindAt); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation", "remindAt must be RFC3339")
		return
	}
	rm := &domain.Reminder{
		ID: newID(), UserID: userID(r.Context()), Title: req.Title,
		RemindAt: req.RemindAt, TaskID: req.TaskID,
		CreatedAt: now(), UpdatedAt: now(),
	}
	if err := h.store.CreateReminder(r.Context(), rm); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not create reminder")
		return
	}
	writeJSON(w, http.StatusCreated, rm)
}

// @Summary      Update reminder
// @Description  Ubah title dan/atau waktu (E2E-REMINDER-003).
// @Tags         reminders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "reminder id"
// @Param        body body updateReminderReq true "patch"
// @Success      200 {object} domain.Reminder
// @Failure      404 {object} httpError
// @Router       /api/v1/reminders/{id} [patch]
func (h *ReminderHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req updateReminderReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	uid := userID(r.Context())
	updated, err := h.store.UpdateReminder(r.Context(), uid, r.PathValue("id"), req.Title, req.RemindAt)
	if errors.Is(err, store.ErrReminderNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "reminder not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not update reminder")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// @Summary      Delete reminder
// @Description  Hapus reminder (E2E-REMINDER-004).
// @Tags         reminders
// @Security     BearerAuth
// @Param        id path string true "reminder id"
// @Success      204
// @Failure      404 {object} httpError
// @Router       /api/v1/reminders/{id} [delete]
func (h *ReminderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.store.DeleteReminder(r.Context(), userID(r.Context()), r.PathValue("id"))
	if errors.Is(err, store.ErrReminderNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "reminder not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not delete reminder")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
