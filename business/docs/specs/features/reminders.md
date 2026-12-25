# Feature Spec — Reminder

**Feature:** Reminder
**Status:** Authoritative

## Requirement IDs
FR-REMINDER-001 .. FR-REMINDER-00X

## E2E Contract
E2E-REMINDER-001 (create), -002 (upcoming), -003 (edit), -004 (delete).
E2E-NOTIFICATION-001 (permission), -002 (notification), -003 (open from notification),
-004 (notification disabled).
E2E-CAPTURE-002/003/004 (NLP). E2E-AI-DATA-001 (unknown date).
JOURNEY-003, JOURNEY-005.

## Source of Truth
SRS 7.7, 7.21, 17, 25, 35.

## Goal
User membuat reminder via natural language; reminder memicu notifikasi; notif membuka item.

## Behavior Contract
- Create reminder via NLP → title, date, time benar.
  Contoh: "Remind me tomorrow at 9 AM to call Budi" → { Call Budi, tomorrow, 09:00 }.
- Reminder muncul di section Upcoming Home.
- Edit time → nilai baru tampil.
- Delete → tak lagi terjadwal.
- Permintaan permission dijelaskan kegunaan sebelum minta (SRS 25, notif E2E-001).
- Saat time reached → notifikasi dikirim.
- Tap notif → buka reminder/task terkait (deep link).
- Permission ditolak → tidak crash, reminder tetap aksesibel di dalam app.
- Ambiguous date → clarification, JANGAN pilih tanggal sewenang-wenang (Constitution 15, E2E-AI-DATA-001).
- TIDAK mengarang waktu yang bukan dari user (E2E-CAPTURE-003).

## Scheduling
- Backend notification scheduler (SRS 13) menjadwalkan.
- Test pakai clock deterministic (freeze section 18: advance clock).

## Validation
- Hanya buat saat confidence tinggi; ambigu → tanya.
- Data reminder divalidasi sebelum persist.

## Acceptance Criteria
- Semua E2E-REMINDER-* dan E2E-NOTIFICATION-* lulus.
- Notification deterministic di test env.

## Delivery to Telegram (ADR-007)
- A due reminder is sent once to the Telegram account the user linked with `/start`.
- Reminders that became due while the server was down are sent after it starts, up to 24 hours late.
- A send with an unknown outcome is not repeated.
- Tests: `backend/internal/reminder/dispatcher_test.go`.
