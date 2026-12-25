package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/telegram"
)

type IntegrationHandler struct {
	store  *store.Postgres
	bot    string
	ttl    time.Duration
	sender telegram.Sender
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

// ---------- Telegram link flow (one-time /start token) ----------

type telegramLinkStartResp struct {
	Token     string `json:"token"`
	DeepLink  string `json:"deepLink"`
	Bot       string `json:"bot"`
	ExpiresAt string `json:"expiresAt"`
}

// @Summary      Start Telegram link
// @Description  Generate one-time token + deep-link utk di-klik user di HP.
// @Description  User mengetik /start <token> di bot; backend consume token lalu
// @Description  bind from.id Telegram ke akun ini (E2E-TELEGRAM-001).
// @Tags         integrations
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} telegramLinkStartResp
// @Router       /api/v1/integrations/telegram/start [get]
func (h *IntegrationHandler) TelegramStart(w http.ResponseWriter, r *http.Request) {
	if h.bot == "" {
		writeError(w, http.StatusServiceUnavailable, "bot_not_configured",
			"TELEGRAM_BOT_USERNAME belum diset di server")
		return
	}
	uid := userID(r.Context())
	token, err := newLinkToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not generate token")
		return
	}
	if err := h.store.CreateLinkToken(r.Context(), token, uid, h.ttl); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not store token")
		return
	}
	expires := time.Now().UTC().Add(h.ttl).Format(time.RFC3339)
	writeJSON(w, http.StatusOK, telegramLinkStartResp{
		Token:     token,
		DeepLink:  fmt.Sprintf("https://t.me/%s?start=%s", h.bot, token),
		Bot:       h.bot,
		ExpiresAt: expires,
	})
}

type telegramLinkCompleteReq struct {
	Token  string `json:"token"`
	FromID string `json:"fromId"`
}

// @Summary      Complete Telegram link (internal-ish)
// @Description  Dipanggil webhook handler saat /start <token> diterima.
// @Description  Consume token lalu bind from.id ke user. Endpoint ini
// @Description  tetaap diproteksi (back-channel safety net); happy path
// @Description  tidak memerlukan client call.
// @Tags         integrations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body telegramLinkCompleteReq true "token + fromId"
// @Success      200 {object} domain.Integration
// @Router       /api/v1/integrations/telegram/complete [post]
func (h *IntegrationHandler) TelegramComplete(w http.ResponseWriter, r *http.Request) {
	var req telegramLinkCompleteReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	if req.Token == "" || req.FromID == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation", "token and fromId required")
		return
	}
	uid, err := h.store.ConsumeLinkToken(r.Context(), req.Token)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not consume token")
		return
	}
	if uid == "" {
		writeError(w, http.StatusGone, "token_invalid", "token expired or already used")
		return
	}
	// deteksi akun ganti: fromId sudah di-bind ke user lain → tolak.
	if existing, err := h.store.GetUserIDByTelegramAccount(r.Context(), req.FromID); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "lookup failed")
		return
	} else if existing != "" && existing != uid {
		writeError(w, http.StatusConflict, "account_already_linked",
			"telegram account already linked to another user")
		return
	}
	it, err := h.store.BindTelegramAccount(r.Context(), uid, req.FromID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not bind account")
		return
	}
	writeJSON(w, http.StatusOK, it)
}

func newLinkToken() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// keep ctx import used in handler signatures
var _ = context.TODO
