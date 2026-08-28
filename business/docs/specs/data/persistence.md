# Data Spec — Persistence

**Version:** 1.0
**Source of Truth:** SRS 21, 22; ADR-001, ADR-005

## Prinsip Local-First (SRS 22, ADR-005)
```text
Local DB → Sync Queue → (online) → Backend
```
Data tetap terbuka saat offline. Mutasi offline disimpan pending lalu sinkron.

## iOS — SwiftData (ADR-001, SRS 21)
Persistence lokal utk:
- tasks
- notes
- inbox
- cache conversation
- settings

Var tetap terbuka saat offline. Mark task/note dapat dibuat offline.

## Sync Queue
- Menyimpan pending mutations.
- Idempotent (Constitution 12) agar retry tak bikin duplikat (E2E-DATA-001).
- Sinkron saat koneksi pulih (E2E-OFFLINE-003).

## Conflict Resolution (SRS 22)
Pakai `updatedAt` + `version`. Server penentu akhir saat konflik; client
pertahankan nilai user.

## Backend — PostgreSQL (SRS 13)
Schema mengikuti entities.md. Semua tabel scoped user.

## Secure Storage
- iOS: Keychain utk credential/token (SRS 7.1, 26).
- Backend: secret di environment; credential integration via secure store.
- AI API key HANYA backend (ADR-003).

## Test Environment (freeze section 5, 7)
- Data reset sebelum suite.
- Deterministic clock (2026-09-01 09:00, tz Asia/Jakarta).
