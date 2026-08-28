# Feature Spec — Messaging Integration (Telegram)

**Feature:** Messaging Integration (Telegram primary)
**Status:** Authoritative

## Requirement IDs
FR-INTEGRATION-001 .. FR-INTEGRATION-00X

## E2E Contract
E2E-TELEGRAM-001 (connect), -002 (disconnect), -003 (create task via Telegram),
-004 (response), -005 (telegram task appears in iOS), -006 (iOS task in telegram context),
-007 (unauthorized message).
E2E-SETTINGS-003 (integration status).
JOURNEY-005.

## Source of Truth
SRS 7.16, 7.17, 7.18, 7.19, 7.20, 18; ADR-004.

## Goal
User berinteraksi dengan assistant via Telegram. Pesan dinormalisasi jadi internal
command. Response dikirim balik via Telegram. Task dari Telegram muncul di iOS.

## Architecture (SRS 7.16)
```text
Messaging Gateway
 ├── Telegram Adapter   (primary)
 ├── WhatsApp Adapter   (future)
 └── Email Adapter      (future)
        ↓
Message Normalizer
        ↓
AI Processing
        ↓
Assistant Service
```

## Normalized Message (SRS 7.19)
```json
{
  "provider": "telegram",
  "externalMessageId": "123456",
  "senderId": "external-user-id",
  "text": "Remind me tomorrow to call Budi",
  "timestamp": "2026-08-27T08:00:00Z"
}
```
Setelah normalisasi, core TIDAK peduli provider mana.

## Behavior Contract
- Connect Telegram → tampil connected.
- Disconnect → tampil disconnected; pesan berikutnya tidak diproses sbg command terautentikasi.
- "Remind me tomorrow at 10 AM to call Budi." → reminder/task dibuat / konfirmasi.
- Command didukung → assistant jawab via Telegram.
- Task dibuat via Telegram → muncul di task list iOS.
- Task dibuat via iOS → assistant bisa refer via Telegram (sync context).
- Pesan dari account tak terhubung → TIDAK modifikasi data user (E2E-TELEGRAM-007).

## WhatsApp Constraint (SRS 7.18)
TIDAK pakai unofficial scraping / reverse-engineered private API / credential harvesting.
Bila API restrict tak tersedia di dev → Telegram primary demonstration. (ADR-004)

## Security
- Webhook diautentikasi; unauthorized sender ditolak (Constitution 13, SRS 26 audit webhook).
- Sensitive credential TIDAK di tabel normal (SRS 18).

## Acceptance Criteria
- Semua E2E-TELEGRAM-* lulus.
- JOURNEY-005 lulus (Telegram→AI→Reminder→iOS).
