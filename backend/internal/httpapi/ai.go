package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/tpcahmad5054/ai-assistent/backend/internal/ai"
)

type AIHandler struct {
	ai ai.Client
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
		writeError(w, http.StatusServiceUnavailable, "ai_unavailable", "AI service unavailable: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
