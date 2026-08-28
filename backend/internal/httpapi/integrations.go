package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/tpcahmad5054/ai-assistent/backend/internal/domain"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/store"
)

type IntegrationHandler struct {
	store *store.Postgres
}

// @Summary      List integrations
// @Description  Daftar integration aktif (status connected/disconnected) (SRS 14).
// @Tags         integrations
// @Produce      json
// @Security     BearerAuth
// @Success      200 {array} domain.Integration
// @Router       /api/v1/integrations [get]
func (h *IntegrationHandler) List(w http.ResponseWriter, r *http.Request) {
	uid := userID(r.Context())
	// pastikan Telegram tercatat (MVP primary channel, ADR-004)
	if _, err := h.store.EnsureIntegration(r.Context(), uid, "telegram"); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load integrations")
		return
	}
	list, err := h.store.ListIntegrations(r.Context(), uid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load integrations")
		return
	}
	if list == nil {
		list = []domain.Integration{}
	}
	writeJSON(w, http.StatusOK, list)
}

type setIntegrationReq struct {
	Status            string `json:"status"`
	ExternalAccountID string `json:"externalAccountId"`
}

// @Summary      Set integration status
// @Description  Tandai integration connected/disconnected (SRS 14, E2E-TELEGRAM-001/002).
// @Tags         integrations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        provider path string true "provider (telegram)"
// @Param        body body setIntegrationReq true "status"
// @Success      200 {object} domain.Integration
// @Router       /api/v1/integrations/{provider} [patch]
func (h *IntegrationHandler) Update(w http.ResponseWriter, r *http.Request) {
	var req setIntegrationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	provider := r.PathValue("provider")
	if req.Status != domain.IntegrationConnected && req.Status != domain.IntegrationDisconnected {
		writeError(w, http.StatusUnprocessableEntity, "validation", "status must be connected or disconnected")
		return
	}
	uid := userID(r.Context())
	if _, err := h.store.EnsureIntegration(r.Context(), uid, provider); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not update integration")
		return
	}
	it, err := h.store.SetIntegrationStatus(r.Context(), uid, provider, req.Status, req.ExternalAccountID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not update integration")
		return
	}
	writeJSON(w, http.StatusOK, it)
}
