# Feature Spec — Home Dashboard

**Feature:** Home
**Status:** Authoritative

## Requirement IDs
FR-HOME-001 .. FR-HOME-00X

## E2E Contract
E2E-HOME-001 (daily overview), E2E-HOME-002 (empty), E2E-HOME-003 (complete task from home).

Journey: JOURNEY-001, JOURNEY-004.

## Source of Truth
SRS 7.3, SRS 8.2, SRS 9.

## Goal
Halaman utama menampilkan overview harian: tasks, reminders, upcoming, AI insight,
dan quick capture.

## Behavior Contract

- Home tampil Today's Overview (jumlah task/reminder/meeting).
- Today's Tasks: uncompleted, due hari ini, priority tinggi.
- Upcoming: task/reminder/event mendatang.
- AI Insight: insight seperti "3 high-priority tasks today, most overdue item: ...".
- Quick Capture: input teks/voice/foto/document.
- Empty state saat tidak ada data — TIDAK tampil info menyesatkan.
- Complete task dari Home → task jadi completed, count berkurang.

## Data Dependency
Task list (uncompleted), reminder list, events, AI insight.

## AI Insight Contract
Insight TIDAK boleh mengarang data (Constitution 14, SRS 7.27). Hanya dari data nyata.

## Acceptance Criteria
- Home menampilkan data relevan user.
- Empty state sesuai.
- Complete task dari Home berhasil, count turun.
