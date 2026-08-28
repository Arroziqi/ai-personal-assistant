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

	"github.com/tpcahmad5054/ai-assistent/backend/internal/ai"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/config"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/httpapi"
	"github.com/tpcahmad5054/ai-assistent/backend/internal/store"

	_ "github.com/tpcahmad5054/ai-assistent/backend/docs"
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

	if cfg.GeminiKey == "" {
		log.Println("warning: GEMINI_API_KEY not set — AI endpoints will be unavailable")
	}

	aiClient := ai.NewGemini(cfg.GeminiKey, cfg.GeminiModel)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.NewServer(st, cfg, aiClient).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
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
}
