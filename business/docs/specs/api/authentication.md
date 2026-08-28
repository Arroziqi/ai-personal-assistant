# API Spec — Authentication

**Version:** 1.0
**Base:** `/api/v1`
**Auth:** - (public, kecuali refresh/logout pakai token)

## Endpoints (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| POST | `/auth/register` | Buat akun |
| POST | `/auth/login` | Login |
| POST | `/auth/refresh` | Refresh session |
| POST | `/auth/logout` | Logout |

## POST /auth/register

Request:
```json
{
  "name": "Test User",
  "email": "user@example.test",
  "password": "ValidPassword123!"
}
```
Respons 201:
```json
{
  "accessToken": "...",
  "refreshToken": "...",
  "user": { "id": "1", "name": "Test User", "email": "user@example.test" }
}
```
Errors: 409 email already exists; 422 validation.

## POST /auth/login
Request:
```json
{ "email": "user@example.test", "password": "ValidPassword123!" }
```
Respons 200: token + user. Errors: 401 invalid credentials.

## POST /auth/refresh
Request: `{ "refreshToken": "..." }` → 200 `{ "accessToken": "..." }`.

## POST /auth/logout
Header Bearer token. → 204.

## Security
- Password TIDAK dikirim/disimpan plaintext (hash).
- Token TIDAK plaintext di client; simpan Keychain (SRS 7.1, 26).
- Refresh token valid/rotated.
