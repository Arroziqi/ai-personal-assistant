package config

import (
	"bufio"
	"log"
	"os"
	"strings"
	"time"
)

// Config membaca segala pengaturan dari environment variable.
// Seluruh secret (JWT, DB, AI) HANYA dari env / .env — tidak pernah hardcode (SRS 26).
type Config struct {
	Addr      string
	DBURL     string
	JWTSecret string
	// 9router (OpenAI-compatible) — primary
	AIBaseURL string
	AIKey     string
	AIModel   string
	// Google Gemini — fallback
	GeminiKey   string
	GeminiModel string
	// Provider selection
	AIProvider          string
	TelegramToken       string
	TelegramBotUsername string
	// Shared secret Telegram echoes back on every webhook call.
	TelegramWebhookSecret string
	// Timezone used to resolve "tomorrow at 10" and to print reminder times.
	Location     *time.Location
	LinkTokenTTL time.Duration
	TokenTTL     int // menit
}

func Load() Config {
	loadEnvFile(".env")
	return Config{
		Addr:      getenv("APP_ADDR", ":8080"),
		DBURL:     getenv("DB_URL", "postgres://localhost:5432/aiassist?sslmode=disable"),
		JWTSecret: getenv("JWT_SECRET", "dev-secret-change-me"),
		// 9router (OpenAI-compatible)
		AIBaseURL: getenv("AI_BASE_URL", "http://localhost:20128/v1"),
		AIKey:     os.Getenv("AI_API_KEY"),
		AIModel:   getenv("AI_MODEL", "free"),
		// Gemini fallback
		GeminiKey:             os.Getenv("GEMINI_API_KEY"),
		GeminiModel:           getenv("GEMINI_MODEL", "gemini-3.6-flash"),
		AIProvider:            getenv("AI_PROVIDER", "auto"),
		TelegramToken:         os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramBotUsername:   getenv("TELEGRAM_BOT_USERNAME", ""),
		TelegramWebhookSecret: os.Getenv("TELEGRAM_WEBHOOK_SECRET"),
		Location:              mustLocation(getenv("APP_TIMEZONE", "Asia/Jakarta")),
		LinkTokenTTL:          10 * time.Minute,
		TokenTTL:              60 * 24, // 1 hari (menit)
	}
}

// mustLocation fails at startup: a wrong timezone would silently shift every reminder.
func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		log.Fatalf("APP_TIMEZONE %q: %v", name, err)
	}
	return loc
}

// loadEnvFile membaca file KEY=VALUE (ignores # dan kosong) dan meng-set env
// bila variabel tsb belum ada. File .env TIDAK di-commit (lihat .gitignore).
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, strings.TrimSpace(v))
		}
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
