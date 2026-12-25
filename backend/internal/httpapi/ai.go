package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type AIHandler struct {
	ai    ai.Client
	store *store.Postgres
	loc   *time.Location
}

type organizeReq struct {
	Text string `json:"text"`
}

// @Summary      Organize
// @Description  Ubah natural language jadi structured intent. Tidak memutasi
// @Description  data — kembali structured output utk review/konfirmasi (SRS 19, 20).
// @Tags         ai
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body organizeReq true "text to organize"
// @Success      200 {object} ai.Organized
// @Failure      503 {object} httpError "AI unavailable"
// @Router       /api/v1/ai/organize [post]
func (h *AIHandler) Organize(w http.ResponseWriter, r *http.Request) {
	var req organizeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Text == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "text is required")
		return
	}
	out, err := h.ai.Organize(r.Context(), req.Text)
	if err != nil {
		log.Printf("ai organize: %v", err)
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service unavailable")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

type summarizeReq struct {
	Content string `json:"content"`
}

// @Summary      Summarize
// @Description  Ringkas content → summary + key points + action items (SRS 7.9).
// @Tags         ai
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body summarizeReq true "content"
// @Success      200 {object} ai.Summary
// @Failure      503 {object} httpError
// @Router       /api/v1/ai/summarize [post]
func (h *AIHandler) Summarize(w http.ResponseWriter, r *http.Request) {
	var req summarizeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "content is required")
		return
	}
	out, err := h.ai.Summarize(r.Context(), req.Content)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service unavailable")
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// @Summary      Extract
// @Description  Tarik entity: action items, people, dates (SRS 7.8).
// @Tags         ai
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body summarizeReq true "content"
// @Success      200 {object} ai.Extracted
// @Failure      503 {object} httpError
// @Router       /api/v1/ai/extract [post]
func (h *AIHandler) Extract(w http.ResponseWriter, r *http.Request) {
	var req summarizeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Content == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "content is required")
		return
	}
	out, err := h.ai.Extract(r.Context(), req.Content)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service unavailable")
		return
	}
	writeJSON(w, http.StatusOK, out)
}
