# API Spec — Assistant Messages & Inbox

**Version:** 1.0
**Base:** `/api/v1`
**Auth:** Bearer token

## Assistant Messages (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| POST | `/messages` | Kirim pesan assistant |
| GET | `/conversations` | Daftar konversasi |
| GET | `/conversations/:id` | Detail konversasi |

## POST /messages
Request: `{ "conversationId": "10", "text": "What tasks do I have today?" }`
Respons: `{ "reply": "...", "conversationId": "10" }`.

## Inbox (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| GET | `/inbox` | List capture |
| POST | `/inbox` | Buat capture |
| PATCH | `/inbox/:id` | Update (mark processed) |

## POST /inbox
Request:
```json
{
  "source": "ios",
  "content": "Buy a new MacBook charger",
  "contentType": "text"
}
```
Respons 201: inbox item (processingStatus unprocessed).

## PATCH /inbox/:id
Setelah AI process: `{ "processingStatus": "processed", "aiResult": {...} }`.

## Messages / Conversations Entity
Conversation punya id, userId, createdAt, updatedAt. Message: id, conversationId,
role, text, createdAt. Cache conversation lokal di iOS (SRS 21).
