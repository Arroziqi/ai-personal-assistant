package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the runtime image has no timezone database

	"github.com/Arroziqi/ai-personal-assistant/backend/internal/ai"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/config"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/httpapi"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/reminder"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/store"
	"github.com/Arroziqi/ai-personal-assistant/backend/internal/telegram"

	_ "github.com/Arroziqi/ai-personal-assistant/backend/docs"
)

// @title         Personal AI Assistant API
// @version       1.0
// @description   Backend API untuk Personal AI Assistant. Semua endpoint
// @description   dilindungi Bearer token kecuali register/login (SRS 14, 26).
// @host          localhost:8080
// @BasePath      /api/v1
// @securityDefinitions.apikey BearerAuth
// @in            header
// @name          Authorization

func main() {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.New(ctx, cfg.DBURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer st.Close()

	// Build AI client chain based on config
	var aiClient ai.Client

	hasOpenAI := cfg.AIKey != ""
	hasGemini := cfg.GeminiKey != ""

	switch cfg.AIProvider {
	case "9router":
		if !hasOpenAI {
			log.Fatal("AI_PROVIDER=9router but AI_API_KEY not set")
		}
		aiClient = ai.NewOpenAICompat(cfg.AIBaseURL, cfg.AIKey, cfg.AIModel, cfg.Location)
		log.Println("AI provider: 9router (primary only)")
	case "gemini":
		if !hasGemini {
			log.Fatal("AI_PROVIDER=gemini but GEMINI_API_KEY not set")
		}
		aiClient = ai.NewGemini(cfg.GeminiKey, cfg.GeminiModel, cfg.Location)
		log.Println("AI provider: Gemini (primary only)")
	default: // "auto"
		switch {
		case hasOpenAI && hasGemini:
			aiClient = ai.NewFallback(
				ai.NewOpenAICompat(cfg.AIBaseURL, cfg.AIKey, cfg.AIModel, cfg.Location),
				ai.NewGemini(cfg.GeminiKey, cfg.GeminiModel, cfg.Location),
			)
			log.Println("AI provider: auto (9router primary → Gemini fallback)")
		case hasOpenAI:
			aiClient = ai.NewOpenAICompat(cfg.AIBaseURL, cfg.AIKey, cfg.AIModel, cfg.Location)
			log.Println("AI provider: 9router (Gemini not configured)")
		case hasGemini:
			aiClient = ai.NewGemini(cfg.GeminiKey, cfg.GeminiModel, cfg.Location)
			log.Println("AI provider: Gemini (9router not configured)")
		default:
			// no keys configured — disabled client that errors on use (503)
			aiClient = ai.NewGemini("", "gemini-3.6-flash", cfg.Location)
			log.Println("warning: no AI API keys configured — AI endpoints will be unavailable")
		}
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewServer(st, cfg, aiClient).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	dispatcherDone := make(chan struct{})
	if cfg.TelegramToken != "" {
		if cfg.TelegramWebhookSecret == "" {
			log.Println("warning: TELEGRAM_WEBHOOK_SECRET is not set — incoming Telegram messages are rejected")
		}
		go func() {
			defer close(dispatcherDone)
			reminder.NewDispatcher(st, telegram.New(cfg.TelegramToken), cfg.Location).Run(ctx)
		}()
	} else {
		close(dispatcherDone)
		log.Println("TELEGRAM_BOT_TOKEN is not set — reminders are not delivered")
	}

	go func() {
		log.Printf("ai-assistant backend listening on %s (swagger: %s/swagger/index.html)", cfg.Addr, cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	<-dispatcherDone // let a message being sent record its outcome
}
