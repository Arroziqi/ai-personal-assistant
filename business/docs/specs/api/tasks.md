# API Spec — Tasks

**Version:** 1.0
**Base:** `/api/v1`
**Auth:** Bearer token, semua endpoint protected (SRS 26 authz tiap endpoint)

## Endpoints (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| GET | `/tasks` | List task |
| POST | `/tasks` | Create |
| GET | `/tasks/:id` | Detail |
| PATCH | `/tasks/:id` | Update |
| DELETE | `/tasks/:id` | Delete |

## POST /tasks
Request:
```json
{
  "title": "Send proposal",
  "description": "to Budi",
  "status": "todo",
  "priority": "high",
  "dueDate": "2026-09-02",
  "dueTime": "10:00",
  "projectId": null
}
```
Respons 201: task entity.

## Idempotency (Constitution 12, E2E-DATA-001)
Client retry harus tidak bikin duplikat. Server mendukung idempotency key
(headers `Idempotency-Key`) pada POST /tasks.

## Task Entity (SRS 16)
```text
id, userId, title, description, status, priority,
dueDate, dueTime, projectId, createdAt, updatedAt, completedAt
```
Status: todo | inProgress | completed | cancelled
Priority: low | medium | high | urgent

## Errors
- 401 unauthenticated
- 403 unauthorized
- 404 not found
- 422 validation
- 409 conflict (idempotency/version)

## Sync (SRS 22)
Update client kirim `version`/`updatedAt`; server resolve conflict (ADR-005).
