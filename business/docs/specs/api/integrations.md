# API Spec — Integrations

**Version:** 1.0
**Base:** `/api/v1`
**Auth:** Bearer token

## Endpoints (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| GET | `/integrations` | Daftar integration |
| POST | `/integrations/:provider/connect` | Connect |
| DELETE | `/integrations/:provider` | Disconnect |

## Get /integrations
Respons 200: list integration status (telegram connected/disconnected, dst).

## Post /integrations/telegram/connect
Request: `{ "authorizationCode": "...", "externalAccountId": "..." }`
Respons 200: `{ "provider": "telegram", "status": "connected" }`.

## Delete /integrations/:provider
→ 204. Setelah disconnect, pesan provider tidak diproses sbg command terautentikasi
(E2E-TELEGRAM-002).

## Integration Entity (SRS 18)
```text
id, userId, provider, externalAccountId, status, accessTokenReference, createdAt, updatedAt
```
Sensitive credentials TIDAK disimpan di tabel normal (referensi token di storage aman).

## Webhook (untuk incoming Telegram)
POST `/webhooks/telegram` — diautentikasi (server-confirmed), unauthorized sender
ditolak tanpa modifikasi data (E2E-TELEGRAM-007, SRS 26 audit webhook).

### Webhook authentication
Telegram sends the `secret_token` given to `setWebhook` in the `X-Telegram-Bot-Api-Secret-Token` header. It must equal
`TELEGRAM_WEBHOOK_SECRET`, otherwise the response is 401 and nothing is processed. If a bot token is configured
without a secret, every call is rejected.
