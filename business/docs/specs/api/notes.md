# API Spec — Notes

**Version:** 1.0
**Base:** `/api/v1`
**Auth:** Bearer token

## Endpoints (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| GET | `/notes` | List |
| POST | `/notes` | Create |
| GET | `/notes/:id` | Detail |
| PATCH | `/notes/:id` | Update |
| DELETE | `/notes/:id` | Delete |

## POST /notes
Request:
```json
{
  "title": "Client Meeting",
  "content": "Meeting with Budi regarding portfolio."
}
```
Respons 201: note entity.

## Note Entity
```text
id, userId, title, content, createdAt, updatedAt
```
Schema sama di Inbox capture (content asli).

## Errors
401 / 403 / 404 / 422.
