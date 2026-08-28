package httpapi

import (
	"encoding/json"
	"net/http"
)

// httpError adalah bentuk respons error terstandar (SRS 24).
type httpError struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, httpError{Error: code, Message: message})
}

type healthResponse struct {
	Status string `json:"status"`
}

// @Summary      Health check
// @Description  Cek ketersediaan layanan backend.
// @Tags         health
// @Produce      json
// @Success      200 {object} healthResponse
// @Router       /api/v1/health [get]
func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}
