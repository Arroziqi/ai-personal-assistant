# Feature Spec — Task Management

**Feature:** Task
**Status:** Authoritative

## Requirement IDs
FR-TASK-001 .. FR-TASK-00X

## E2E Contract
E2E-TASK-001 (create), -002 (view detail), -003 (edit), -004 (priority), -005 (complete),
-006 (reopen), -007 (delete), -008 (cancel delete).
E2E-PERSIST-001, E2E-OFFLINE-002/003/004, E2E-DATA-001/002/003, E2E-DEEPLINK-001/002.
E2E-CAPTURE-001/002/003/004/005 (natural language).
JOURNEY-002.

## Source of Truth
SRS 7.6, 7.14, 7.15, 14, 16, 21, 22, 33.

## Goal
User mengelola task: create, view, edit, change priority, complete, reopen, delete —
namun juga menerima task dari AI / natural-language (SRS 7.6).

## Domain Entity (SRS 16)
```text
Task
----
id, userId, title, description, status, priority,
dueDate, dueTime, projectId, createdAt, updatedAt, completedAt
```
Status: todo, inProgress, completed, cancelled (SRS 7.14).
Priority: low, medium, high, urgent (SRS 7.14).

## Behavior Contract
- Create task manual → muncul di task list.
- View detail → tampil title, description (jika ada), status, priority, due date.
- Edit title → tampil update.
- Change priority → nilai baru tampil.
- Complete → status completed.
- Reopen → jadi aktif lagi.
- Delete → hilang dari list (dengan konfirmasi).
- Cancel delete → task tidak berubah.
- Persist setelah relaunch.
- Offline create → muncul seketika, sync pending → tersinkron setelah reconnect.
- Edit offline → nilai lokal tampil, sinkron setelah reconnect.
- Retry tidak bikin duplikat (E2E-DATA-001, Constitution 12 idempotency).
- Deep link task dibuka → detail sesuai; invalid → graceful, tidak crash.

## NLP to Task (SRS 7.6)
Input natural language → AI intisari + konfirmasi bila relevan.
Contoh structured output yang dihasilkan sistem:
```json
{
  "type": "task",
  "title": "Send proposal to Budi",
  "dueDate": "tomorrow",
  "dueTime": "10:00",
  "priority": "medium"
}
```
Ambiguity → clarification / confirmation (Constitution 15, E2E-CAPTURE-004).

## Validation
- title wajib non-kosong.
- priority dalam himpunan yang diizinkan.
- status valid.
- data hasil AI divalidasi sebelum persist (Constitution 13).

## Acceptance Criteria
- Semua E2E-TASK-* lulus.
- Persist & offline behavior lulus.
- Idempotent (tak ada duplikat karena retry).
