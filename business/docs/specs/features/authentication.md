# Feature Spec — Authentication

**Feature:** Authentication
**Module:** account / auth
**Status:** Authoritative

## Requirement IDs
FR-AUTH-001 .. FR-AUTH-006 (register, login, logout, session refresh, secure mechanism, no plaintext token)

## E2E Contract
E2E-AUTH-001 (register), E2E-AUTH-002 (registration validation), E2E-AUTH-003 (login),
E2E-AUTH-004 (invalid login), E2E-AUTH-005 (session persistence), E2E-AUTH-006 (logout).

Journey: JOURNEY-001 (Register → Login → Home).

## Goal
User dapat membuat akun, login, logout, dan sesi tetap bertahan setelah app ditutup.

## Source of Truth
SRS 7.1, SRS 25, SRS 26.

## Behavior Contract

- Register: buat akun baru → otomatis authenticated → masuk app.
- Registration validation: data invalid → tampil error, akun TIDAK dibuat.
- Login: credential valid → authenticated → Home ditampilkan.
- Invalid login: tampil error jelas, user tetap unauthenticated.
- Session persistence: tutup & buka lagi app → tetap authenticated, tidak minta login ulang.
- Logout: jadi unauthenticated → login screen, data user tidak lagi diakses.

## Validation
- Email format valid.
- Password policy (mis. min length + kombinasi) — sesuai E2E test data `ValidPassword123!`.
- Unique email pada register.

## Error Cases
- Email sudah terpakai → error validasi.
- Password salah → error login.
- Token expired → sesi invalid / perlu refresh.

## Storage / Security
- Credential/token di **Keychain**, bukan plaintext (SRS 7.1, 26).
- Authentication state bertahan lintas relaunch.

## iOS Design Notes
- Screen: Login, Register.
- State berisi `isAuthenticated`.
- Boot: cek Keychain → tampilkan Home atau Login.

## Acceptance Criteria
- Register berhasil → authenticated.
- Login valid → Home.
- Invalid → error + tetap unauthenticated.
- Relaunch → tetap authenticated.
- Logout → parameter unauthenticated, data tak terlihat.
