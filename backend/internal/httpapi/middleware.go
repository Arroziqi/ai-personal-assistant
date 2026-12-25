package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/auth"
)

type ctxKey string

const userIDKey ctxKey = "userID"

// Auth memastikan request punya Bearer token valid; memasukkan userID pd context.
// Semua endpoint protected wajib memakai ini (SRS 26, E2E-SEC-001).
func Auth(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token")
			return
		}
		uid, err := auth.Verify(secret, strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey, uid)
		next(w, r.WithContext(ctx))
	}
}

func userID(ctx context.Context) string {
	if v, ok := ctx.Value(userIDKey).(string); ok {
		return v
	}
	return ""
}
