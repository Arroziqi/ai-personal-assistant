package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/auth"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/config"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/domain"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
)

type AuthHandler struct {
	store *store.Postgres
	cfg   config.Config
}

type registerReq struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type tokenResp struct {
	AccessToken string  `json:"accessToken"`
	User        userDTO `json:"user"`
}

type userDTO struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func toUserDTO(u *domain.User) userDTO {
	return userDTO{ID: u.ID, Name: u.Name, Email: u.Email}
}

func (h *AuthHandler) issueTokens(w http.ResponseWriter, u *domain.User) {
	token, err := auth.Sign(h.cfg.JWTSecret, u.ID, h.cfg.TokenTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not issue token")
		return
	}
	writeJSON(w, http.StatusOK, tokenResp{AccessToken: token, User: toUserDTO(u)})
}

// @Summary      Register
// @Description  Buat akun baru; user langsung authenticated.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body registerReq true "Registration"
// @Success      200 {object} tokenResp
// @Failure      409 {object} httpError "email already taken"
// @Failure      422 {object} httpError "validation"
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Name == "" || req.Email == "" || len(req.Password) < 8 {
		writeError(w, http.StatusUnprocessableEntity, "validation", "name, valid email, and password (min 8 chars) required")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not hash password")
		return
	}
	u := &domain.User{ID: newID(), Name: req.Name, Email: req.Email, PasswordHash: hash}
	if err := h.store.CreateUser(r.Context(), u); err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			writeError(w, http.StatusConflict, "email_taken", "email already registered")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal", "could not create account")
		return
	}
	h.issueTokens(w, u)
}

// @Summary      Login
// @Description  Login dgn credential valid.
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body loginReq true "Credentials"
// @Success      200 {object} tokenResp
// @Failure      401 {object} httpError "invalid credentials"
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "invalid json")
		return
	}
	u, err := h.store.GetUserByEmail(r.Context(), strings.TrimSpace(strings.ToLower(req.Email)))
	if err != nil || u == nil || !auth.VerifyPassword(u.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect")
		return
	}
	h.issueTokens(w, u)
}

// @Summary      Refresh
// @Description  Terbitkan token baru dari token valid (Bearer).
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} tokenResp
// @Failure      401 {object} httpError
// @Router       /api/v1/auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	uid := userID(r.Context())
	u, err := h.store.GetUserByID(r.Context(), uid)
	if err != nil || u == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "account not found")
		return
	}
	h.issueTokens(w, u)
}

// @Summary      Logout
// @Description  Client menanggalkan token valid. Server tidak menyimpan sesi utk MVP.
// @Tags         auth
// @Security     BearerAuth
// @Success      204
// @Router       /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
