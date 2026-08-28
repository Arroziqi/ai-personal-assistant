package config

import (
	"bufio"
	"os"
	"strings"
)

// Config membaca segala pengaturan dari environment variable.
// Seluruh secret (JWT, DB, Gemini) HANYA dari env / .env — tidak pernah hardcode (SRS 26).
type Config struct {
	Addr           string
	DBURL          string
	JWTSecret      string
	GeminiKey      string
	GeminiModel    string
	TelegramToken  string
	TokenTTL       int // menit
}

func Load() Config {
	loadEnvFile(".env")
	return Config{
		Addr:          getenv("APP_ADDR", ":8080"),
		DBURL:         getenv("DB_URL", "postgres://localhost:5432/aiassist?sslmode=disable"),
		JWTSecret:     getenv("JWT_SECRET", "dev-secret-change-me"),
		GeminiKey:     os.Getenv("GEMINI_API_KEY"),
		GeminiModel:   getenv("GEMINI_MODEL", "gemini-3.6-flash"),
		TelegramToken: os.Getenv("TELEGRAM_BOT_TOKEN"),
		TokenTTL:      60 * 24, // 1 hari (menit)
	}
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
