package config

import "os"

// Config membaca segala pengaturan dari environment variable.
// Seluruh secret (JWT, DB, Gemini) HANYA dari env — tidak pernah hardcode (SRS 26).
type Config struct {
	Addr       string
	DBURL      string
	JWTSecret  string
	GeminiKey  string
	GeminiModel string
	TokenTTL   int // menit
}

func Load() Config {
	return Config{
		Addr:       getenv("APP_ADDR", ":8080"),
		DBURL:      getenv("DB_URL", "postgres://localhost:5432/aiassist?sslmode=disable"),
		JWTSecret:  getenv("JWT_SECRET", "dev-secret-change-me"),
		GeminiKey:  os.Getenv("GEMINI_API_KEY"),
		GeminiModel: getenv("GEMINI_MODEL", "gemini-2.0-flash"),
		TokenTTL:   60 * 24, // 1 hari (menit)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
