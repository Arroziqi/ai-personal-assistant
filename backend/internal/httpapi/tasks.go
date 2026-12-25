package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type TaskHandler struct {
	store *store.Postgres
}

type createTaskReq struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"dueDate"`
	DueTime     *string `json:"dueTime"`
	ProjectID   *string `json:"projectId"`
}

type updateTaskReq struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
	Priority    *string `json:"priority"`
	DueDate     *string `json:"dueDate"`
	DueTime     *string `json:"dueTime"`
}

// @Summary      List tasks
// @Description  Daftar task milik user (opsional filter ?status=).
// @Tags         tasks
// @Produce      json
// @Security     BearerAuth
// @Param        status query string false "filter by status"
// @Success      200 {array} domain.Task
// @Router       /api/v1/tasks [get]
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	uid := userID(r.Context())
	tasks, err := h.store.ListTasks(r.Context(), store.TaskFilter{UserID: uid, Status: r.URL.Query().Get("status")})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list tasks")
		return
	}
	if tasks == nil {
		tasks = []domain.Task{}
	}
	writeJSON(w, http.StatusOK, tasks)
}

// @Summary      Create task
// @Description  Buat task baru utk user.
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body createTaskReq true "Task"
// @Success      201 {object} domain.Task
// @Failure      422 {object} httpError
// @Router       /api/v1/tasks [post]
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Title == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "title is required")
		return
	}
	status := req.Status
	if status == "" {
		status = domain.TaskStatusTodo
	}
	priority := req.Priority
	if priority == "" {
		priority = domain.TaskPriorityMedium
	}
	t := &domain.Task{
		ID:          newID(),
		UserID:      userID(r.Context()),
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     req.DueDate,
		DueTime:     req.DueTime,
		ProjectID:   req.ProjectID,
		CreatedAt:   now(),
		UpdatedAt:   now(),
	}
	if err := h.store.CreateTask(r.Context(), t); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not create task")
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// @Summary      Get task
// @Description  Detail task by id.
// @Tags         tasks
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "task id"
// @Success      200 {object} domain.Task
// @Failure      404 {object} httpError
// @Router       /api/v1/tasks/{id} [get]
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	uid := userID(r.Context())
	id := r.PathValue("id")
	t, err := h.store.GetTask(r.Context(), uid, id)
	if errors.Is(err, store.ErrTaskNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not get task")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// @Summary      Update task
// @Description  Perbarui task (partial).
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "task id"
// @Param        body body updateTaskReq true "patch"
// @Success      200 {object} domain.Task
// @Failure      404 {object} httpError
// @Router       /api/v1/tasks/{id} [patch]
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req updateTaskReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	patch := store.TaskPatch{
		Title: req.Title, Description: req.Description, Status: req.Status,
		Priority: req.Priority, DueDate: req.DueDate, DueTime: req.DueTime,
	}
	uid := userID(r.Context())
	t, err := h.store.UpdateTask(r.Context(), uid, r.PathValue("id"), patch)
	if errors.Is(err, store.ErrTaskNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not update task")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// @Summary      Delete task
// @Description  Hapus task.
// @Tags         tasks
// @Security     BearerAuth
// @Param        id path string true "task id"
// @Success      204
// @Failure      404 {object} httpError
// @Router       /api/v1/tasks/{id} [delete]
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.store.DeleteTask(r.Context(), userID(r.Context()), r.PathValue("id"))
	if errors.Is(err, store.ErrTaskNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "task not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not delete task")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
