package httpapi

import (
	"net/http"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type SearchHandler struct {
	store *store.Postgres
}

// @Summary      Search
// @Description  Cari task, note, reminder by keyword (SRS 7.12, E2E-SEARCH).
// @Tags         search
// @Produce      json
// @Security     BearerAuth
// @Param        q query string true "keyword"
// @Success      200 {object} store.SearchResult
// @Router       /api/v1/search [get]
func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	res, err := h.store.Search(r.Context(), userID(r.Context()), q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not search")
		return
	}
	writeJSON(w, http.StatusOK, res)
}
