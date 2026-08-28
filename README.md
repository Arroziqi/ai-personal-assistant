# Personal AI Assistant

Cross-channel personal assistant. User cukup "ngomong", AI ubah jadi task,
reminder, note, event. iOS native primary + Web mobile-first fast-path + Telegram.

## Stack
- **Backend**: Go, REST, PostgreSQL, JWT, Swagger (swaggo)
- **Web** (fast-path, dulu): Next.js + React + Tailwind (mobile-first)
- **iOS** (native primary): SwiftUI + SwiftData + Keychain (belum diisi)
- **AI**: Google Gemini (ADR-006) — via backend, key tak pernah di client
- **Docs**: `business/docs/` (SRS, E2E contract frozen, Constitution, specs, plan, traceability)

## Struktur
```text
├── backend/   Go API + Swagger + migrations
├── web/       Next.js mobile-first client
├── ios/       SwiftUI native client (belum diisi)
├── scripts/   tooling helpers
├── .github/   CI/CD
├── brainstorming/  original ideation (sejarah)
└── business/docs/  concrete docs (authoritative)
```

## Prinsip (ringkas)
- E2E contract FROZEN — agent TIDAK boleh ubah test (P0 = 100% gate).
- Specification before implementation (SRS → E2E → Constitution → SPEC → code).
- AI HANYA lewat backend, tidak pernah langsung mutasi DB.
- Build client: **Web dulu** (cepat dev + demo) → **iOS port** dari patokan
  behavior yang sudah stable.

## Prasyarat
- Go 1.26, Node 24, PostgreSQL 18 (atau `docker compose up -d db`).
- Buat DB: `createdb aiassist`.

## Konfigurasi
Salin `backend/.env.example` → `backend/.env`, isi sesuai:
```bash
DB_URL=postgres://localhost:5432/aiassist?sslmode=disable   # dev homebrew
# atau utk docker: postgres://postgres:postgres@localhost:5432/aiassist?sslmode=disable
JWT_SECRET=<ganti-secret>
GEMINI_API_KEY=<key-gemini>   # pending — kosong dulu, AI/status 503 sampai diisi
```

## Cara start
```bash
# 1. DB (opsional kalau pakai docker, bukan homebrew)
docker compose up -d db

# 2. backend — Swagger di http://localhost:8080/swagger/index.html
cd backend && go run ./cmd/api

# 3. web — di terminal lain
cd web && npm run dev   # http://localhost:3000
```
Atau sekali perintah: `./scripts/dev.sh` (backend + web).
