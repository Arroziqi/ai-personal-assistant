// Package httpapi mendaftarkan seluruh route HTTP dan menyajikan Swagger UI.
package httpapi

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/config"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/telegram"
)

// Server memegang dependensi bersama untuk handler.
type Server struct {
	store *store.Postgres
	cfg   config.Config
	ai    ai.Client
	tg    telegram.Sender
}

func NewServer(st *store.Postgres, cfg config.Config, aiClient ai.Client) *Server {
	s := &Server{store: st, cfg: cfg, ai: aiClient}
	if cfg.TelegramToken != "" {
		s.tg = telegram.New(cfg.TelegramToken)
	} else {
		s.tg = telegram.NoopSender{}
	}
	return s
}

// Routes membangun seluruh endpoint dan membungkus dgn middleware CORS.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// Health (public)
	mux.HandleFunc("GET /api/v1/health", handleHealth)

	// Telegram webhook (secret header checked in the handler, then sender authorization, E2E-TELEGRAM-007)
	if s.ai != nil {
		tgH := TelegramHandler{
			store: s.store, ai: s.ai, sender: s.tg, loc: s.cfg.Location,
			secret:        s.cfg.TelegramWebhookSecret,
			requireSecret: s.cfg.TelegramToken != "",
		}
		mux.HandleFunc("POST /webhooks/telegram", tgH.Webhook)
	}

	// Auth (public kecuali refresh/logout)
	authH := AuthHandler{store: s.store, cfg: s.cfg}
	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", Auth(s.cfg.JWTSecret, authH.Refresh))
	mux.HandleFunc("POST /api/v1/auth/logout", Auth(s.cfg.JWTSecret, authH.Logout))

	// Tasks (protected)
	taskH := TaskHandler{store: s.store}
	mux.HandleFunc("GET /api/v1/tasks", Auth(s.cfg.JWTSecret, taskH.List))
	mux.HandleFunc("POST /api/v1/tasks", Auth(s.cfg.JWTSecret, taskH.Create))
	mux.HandleFunc("GET /api/v1/tasks/{id}", Auth(s.cfg.JWTSecret, taskH.Get))
	mux.HandleFunc("PATCH /api/v1/tasks/{id}", Auth(s.cfg.JWTSecret, taskH.Update))
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", Auth(s.cfg.JWTSecret, taskH.Delete))

	// AI (protected)
	if s.ai != nil {
		aiH := AIHandler{ai: s.ai, store: s.store, loc: s.cfg.Location}
		mux.HandleFunc("POST /api/v1/ai/organize", Auth(s.cfg.JWTSecret, aiH.Organize))
		mux.HandleFunc("POST /api/v1/ai/summarize", Auth(s.cfg.JWTSecret, aiH.Summarize))
		mux.HandleFunc("POST /api/v1/ai/extract", Auth(s.cfg.JWTSecret, aiH.Extract))
		mux.HandleFunc("POST /api/v1/ai/chat", Auth(s.cfg.JWTSecret, aiH.Chat))
		mux.HandleFunc("GET /api/v1/conversations", Auth(s.cfg.JWTSecret, aiH.ListConversations))
	}

	// Notes (protected)
	noteH := NoteHandler{store: s.store}
	mux.HandleFunc("GET /api/v1/notes", Auth(s.cfg.JWTSecret, noteH.List))
	mux.HandleFunc("POST /api/v1/notes", Auth(s.cfg.JWTSecret, noteH.Create))
	mux.HandleFunc("GET /api/v1/notes/{id}", Auth(s.cfg.JWTSecret, noteH.Get))
	mux.HandleFunc("PATCH /api/v1/notes/{id}", Auth(s.cfg.JWTSecret, noteH.Update))
	mux.HandleFunc("DELETE /api/v1/notes/{id}", Auth(s.cfg.JWTSecret, noteH.Delete))

	// Search (protected)
	searchH := SearchHandler{store: s.store}
	mux.HandleFunc("GET /api/v1/search", Auth(s.cfg.JWTSecret, searchH.Search))

	// Integrations (protected)
	integH := IntegrationHandler{
		store:  s.store,
		bot:    s.cfg.TelegramBotUsername,
		ttl:    s.cfg.LinkTokenTTL,
		sender: s.tg,
	}
	mux.HandleFunc("GET /api/v1/integrations", Auth(s.cfg.JWTSecret, integH.List))
	mux.HandleFunc("PATCH /api/v1/integrations/{provider}", Auth(s.cfg.JWTSecret, integH.Update))
	mux.HandleFunc("GET /api/v1/integrations/telegram/start", Auth(s.cfg.JWTSecret, integH.TelegramStart))
	mux.HandleFunc("POST /api/v1/integrations/telegram/complete", Auth(s.cfg.JWTSecret, integH.TelegramComplete))

	// Inbox (protected)
	inboxH := InboxHandler{store: s.store, ai: s.ai}
	mux.HandleFunc("GET /api/v1/inbox", Auth(s.cfg.JWTSecret, inboxH.List))
	mux.HandleFunc("POST /api/v1/inbox", Auth(s.cfg.JWTSecret, inboxH.Create))
	mux.HandleFunc("POST /api/v1/inbox/{id}/process", Auth(s.cfg.JWTSecret, inboxH.Process))
	mux.HandleFunc("DELETE /api/v1/inbox/{id}", Auth(s.cfg.JWTSecret, inboxH.Delete))

	// Reminders (protected)
	remH := ReminderHandler{store: s.store}
	mux.HandleFunc("GET /api/v1/reminders/upcoming", Auth(s.cfg.JWTSecret, remH.ListUpcoming))
	mux.HandleFunc("GET /api/v1/reminders", Auth(s.cfg.JWTSecret, remH.List))
	mux.HandleFunc("POST /api/v1/reminders", Auth(s.cfg.JWTSecret, remH.Create))
	mux.HandleFunc("PATCH /api/v1/reminders/{id}", Auth(s.cfg.JWTSecret, remH.Update))
	mux.HandleFunc("DELETE /api/v1/reminders/{id}", Auth(s.cfg.JWTSecret, remH.Delete))

	// Swagger UI (backend/docs generated via `swag init`)
	mux.Handle("GET /swagger/", httpSwagger.WrapHandler)

	return withCORS(mux)
}

// withCORS mengizinkan akses lintas-origin dari Web dev client (SRS 23).
// Mencatat OPTIONS preflight sebelum handler metode-spesifik dijalankan.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
