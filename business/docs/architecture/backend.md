# Architecture — Backend

**Project:** Personal AI Assistant
**Status:** Authoritative
**Derived From:** SRS 12, 13, 19, 20, 32

---

## 1. Komponen

```text
                 ┌──────────────┐
                 │   iOS App    │
                 └──────┬───────┘
                        │
                 REST / HTTPS
                        │
                 ┌──────▼───────┐
                 │ API Gateway  │
                 └──────┬───────┘
         ┌──────────────┼──────────────┐
         │              │              │
         ▼              ▼              ▼
    Auth Service   Task Service   AI Service
         │              │              │
         └──────────────┼──────────────┘
                        │
                 ┌──────▼───────┐
                 │ PostgreSQL   │
                 └──────────────┘
```

## 2. Integration Path (SRS 7.16, 7.17)

```text
Telegram / WhatsApp / Email
         │
         ▼
  Integration Gateway
         │
         ▼
   Message Queue
         │
         ▼
   Message Processor
         │
         ▼
      AI Service
```

## 3. Teknologi (SRS 13)

- Go
- REST API
- PostgreSQL
- JWT (auth)
- Redis (optional)
- Background Worker (notification scheduler)
- Docker
- **Swagger** (swaggo) — dokumentasi API interaktif di `/swagger/*`

Optional: object storage, message queue, vector DB (TIDAK untuk MVP).

## 4. AI Service Rule (SRS 19, 20)

Provider AI: **Google Gemini** (ADR-006). Key `GEMINI_API_KEY` di environment
backend, TIDAK pernah di client (SRS 26).

```text
AI
  ↓
Structured Command
  ↓
Validation
  ↓
Domain Use Case
  ↓
Database
```

AI SHALL NOT langsung mutasi DB (Constitution 16). Struktur output wajib saat operasi memodifikasi state.

AI request via abstraction `internal/ai` agar test bisa mock deterministik (E2E-PRINCIPLE-004).

## 5. Observability (SRS 32)

- structured logging
- request ID (ditrace dari API → AI → DB)
- error tracking
- latency tracking
- AI request tracking
- integration webhook logging

## 6. Security (SRS 26)

- HTTPS
- authz tiap protected endpoint
- input validation
- rate limiting
- secret di backend environment
- AI API key HANYA di backend, tidak pernah di client iOS
- audit integration webhook

## 7. Notifikasi

Notification Scheduler background worker → Push Provider. Untuk MVP memakai
remote + local notif di iOS. Reminder terjadwal di backend, notifikasi dikirim
saat trigger.

## 8. Swagger (API Documentation)

- Endpoint `/swagger/*` menyajikan Swagger UI.
- Handler ditandai komentar `swaggo` (`@Summary`, `@Router`, `@Param`, `@Success`, `@Failure`).
- Docs di-generate via `swag init` (dari komentar) → `docs/` di backend.
- Tiap API spec (`docs/specs/api/*.md`) mencerminkan kontrak Swagger.
- Berguna developer utk test API real-time sebelum build client.

