# Implementation Plan

**Project:** Personal AI Assistant
**Derived From:** method.md (section 13), SRS 35/36/37, freeze.md

## Prinsip Eksekusi
- Build **incremental per feature** (method section 13) — bukan "implement entire app".
- Tiap feature: Plan → Implement → Unit Test → Build → E2E → PASS, baru lanjut feature berikutnya.
- E2E **P0 = 100%** gate release (freeze section 27).
- Agent TIDAK boleh ubah/lemahkan/skip test (freeze section 23, constitution section 4).

## Urutan Build (method section 13)

| # | Feature | Scope | E2E Gate |
| - | ------- | ----- | -------- |
| 01 | Project Foundation | scaffold backend/, web/, ios/, docker, DI, CI | build pass |
| 02 | Backend + Swagger | API scaffold + Swagger UI (/swagger) | build + swag init |
| 03 | Design System | Colors, Typography, Spacing, Buttons, Cards | visual |
| 04 | Auth (web-first) | register/login/logout/session + JWT backend | E2E-AUTH-* |
| 05 | Manual Task (web) | CRUD task, task list, detail | E2E-TASK-* |
| 06 | Inbox (web) | capture + inbox list + process | E2E-INBOX-*, E2E-CAPTURE-001 |
| 07 | AI Processing | NL → structured, organize pipeline | E2E-CAPTURE-002..005, E2E-AI-* |
| 08 | Reminder (web) | via NLP + schedule | E2E-REMINDER-*, E2E-AI-DATA-001 |
| 09 | Notes (web) | CRUD + AI title/summary/extract | E2E-NOTE-*, E2E-AI-001..004, E2E-FLOW-003 |
| 10 | AI Assistant (web) | chat, context-aware, create via chat | E2E-ASSISTANT-*, E2E-AI-ERROR-*, E2E-AI-DATA-* |
| 11 | Search (web) | keyword + filter | E2E-SEARCH-* |
| 12 | Settings (web) | appearance, integration status, privacy | E2E-SETTINGS-* |
| 13 | iOS — Auth | port auth + Keychain | E2E-AUTH-* |
| 14 | iOS — Persistence | SwiftData schema (entities.md) | E2E-PERSIST-* |
| 15 | iOS — Task/Inbox/Notes | port web behavior ke SwiftUI | E2E-TASK-*, E2E-INBOX-*, E2E-NOTE-* |
| 16 | iOS — Notification + Deep link | local/remote push, deep link | E2E-NOTIFICATION-*, E2E-DEEPLINK-* |
| 17 | iOS — Offline Sync | sync queue + reconnect + conflict | E2E-OFFLINE-*, E2E-DATA-001 |
| 18 | Telegram | gateway, normalize, response, sync | E2E-TELEGRAM-*, JOURNEY-005 |

> **Strategi:** Client dibangun **web dulu** (mobile-first) karena cepat dev,
> real-time test & demo. iOS port kemudian pakai Web sbg patokan. Backend + API
> distabilkan lebih awal via Swagger (step 02) sehingga client tinggal consume.

## Fase-Map (SRS 35/36/37)
- **MVP** (di atas): till #18. OCR/voice/PDF → Phase 2 (SRS 36).
- **Phase 2** (SRS 36): OCR, Voice, PDF, Calendar, Contacts, semantic search, weekly insight, recurring, smart prioritization.
- **Phase 3** (SRS 37): WhatsApp, Email, multi-device sync, background AI, vector search, knowledge graph, automation.

## Backend Track (paralel dengan client)
1. Go scaffold + Docker + **Swagger**.
2. Auth service + JWT.
3. Task/Note/Inbox API + PostgreSQL.
4. AI service (**Google Gemini**, ADR-006) — structured output, validation.
5. Notification scheduler.
6. Integration gateway + Telegram webhook.

## AI Provider
**Google Gemini** (ADR-006). Env: `GEMINI_API_KEY` (backend). Abstraction
`internal/ai` agar test mock deterministik (E2E-PRINCIPLE-004).

## Definition of Done per Feature
- Spec dibaca (SRS + E2E + Constitution).
- Impl minimal sufficient (Constitution 7).
- Unit test lulus.
- Build lulus.
- E2E terkait lulus (P0 wajib).
