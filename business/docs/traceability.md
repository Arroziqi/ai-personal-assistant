# Traceability Matrix

**Project:** Personal AI Assistant
**Purpose:** Setiap requirement terhubung ke E2E + SPEC + impl (freeze section 25, method section 2).

Traceability chain:
```text
SRS (FR-ID) → E2E → SPEC → IMPL (verification)
```

## Legend
- FR: requirement domain
- E2E: behavior contract ID (frozen)
- SPEC: file di `docs/specs/features|api|data`
- IMPL: feature milestone (implementation-plan #N)

## Matrix

| FR Domain | E2E Contract | Specification | Impl Step |
| --------- | ------------ | ------------- | --------- |
| Auth (register/login/logout/session) | E2E-AUTH-001..006 | features/authentication.md, api/authentication.md | 04 (web), 13 (ios) |
| Onboarding | E2E-ONBOARD-001..003 | features/authentication.md | 04 (web), 13 (ios) |
| Home | E2E-HOME-001..003 | features/home.md | 05 |
| Task | E2E-TASK-001..008 | features/tasks.md, api/tasks.md | 05 (web), 15 (ios) |
| Captured/NL | E2E-CAPTURE-001..005 | features/inbox.md, api/messages.md | 06, 07 |
| Reminder | E2E-REMINDER-001..004 | features/reminders.md | 08 |
| Note | E2E-NOTE-001..004 | features/notes.md, api/notes.md | 09 |
| AI summary/extract | E2E-AI-001..004 | features/notes.md, api/ai.md | 09 |
| AI Assistant | E2E-ASSISTANT-001..007 | features/ai-assistant.md, api/ai.md | 10 |
| AI error/ambiguity | E2E-AI-ERROR-001..002 | features/ai-assistant.md | 10 |
| AI data integrity | E2E-AI-DATA-001..003 | features/ai-assistant.md | 07, 08, 10 |
| Inbox | E2E-INBOX-001..004 | features/inbox.md | 06 |
| Search | E2E-SEARCH-001..004 | features/search.md | 11 |
| Persistence | E2E-PERSIST-001..003 | data/persistence.md | 14 (ios) |
| Offline | E2E-OFFLINE-001..004 | data/persistence.md, features/tasks.md | 17 (ios) |
| Notification | E2E-NOTIFICATION-001..004 | features/reminders.md | 16 (ios) |
| Deep link | E2E-DEEPLINK-001..002 | features/reminders.md | 16 (ios) |
| Telegram | E2E-TELEGRAM-001..007 | features/integrations.md, api/integrations.md | 18 |
| Settings | E2E-SETTINGS-001..003 | features/settings.md | 12 |
| Permission | E2E-PERMISSION-001..003 | features/notes.md (capture), settings | 16 (ios) |
| Error states | E2E-ERROR-001..004 | architecture/ios.md, architecture/web.md | throughout |
| Data integrity | E2E-DATA-001..003 | features/tasks.md, data/persistence.md | 05, 17 |
| Cross-feature | E2E-FLOW-001..007 | features/ai-assistant.md, reminders, notes, integrations | 05, 07, 08, 09, 10, 18 |
| Security | E2E-SEC-001..003 | features/authentication.md, architecture/backend.md | 04, 02, throughout |
| Accessibility | E2E-ACCESS-001..002 | architecture/ios.md, SRS 29 | 15 (ios) |

## Journeys
| Journey | Path | Impl Step |
| ------- | ---- | --------- |
| JOURNEY-001 / P0-001 | Register → Login → Home | 04, 05 |
| JOURNEY-002 / P0-002 | Quick Capture → AI → Task → Task List | 06, 07, 05 |
| JOURNEY-003 / P0-003 | NL → Reminder → Notification → Detail | 08, 16 |
| JOURNEY-004 | Assistant → Create Task → Home | 10, 05 |
| JOURNEY-005 | Telegram → AI → Reminder → iOS | 18 |
| JOURNEY-006 | Telegram → Backend → iOS (FLOW-005) | 18 |
| JOURNEY-007 | iOS → Backend → Telegram (FLOW-006) | 18 |
| JOURNEY-008 | Offline → Create → Reconnect → Sync → Relaunch (FLOW-007) | 17 |

## Unverified Risk
Feature tanpa E2E → `⚠️ unverified behavior`. Saat ini seluruh unit E2E
(E2E-AUTH..E2E-TELEGRAM, E2E-FLOW-001..007, E2E-SEC, E2E-ACCESS) sudah ter-mapping
ke SPEC + impl step. Tambahan future (WhatsApp, Calendar, OCR, vector search,
weekly insight) = P2, boundary only, belum ada SPEC detail → perhatikan saat
ditarik ke MVP.
