# Feature Spec — Settings

**Feature:** Settings / Profile
**Status:** Authoritative

## Requirement IDs
FR-SETTINGS-001 .. FR-SETTINGS-00X

## E2E Contract
E2E-SETTINGS-001 (open), -002 (appearance), -003 (integration status).

## Source of Truth
SRS 7.23 (future), 8.6, 27.

## Goal
Halaman pengaturan akun, integrasi, notifikasi, AI, privacy, appearance, logout.

## Behavior Contract
- Open settings → tampil.
- Change appearance (dark/light) → diterapkan.
- Telegram connected → tampil connected (E2E-SETTINGS-003).

## Privacy (SRS 27)
User tahu: data apa disimpan, apa dikirim AI, integrasi aktif, data dari provider.
User bisa: disconnect integration, delete data, delete account.

## Scope MVP
Account, connected integrations, notification settings, appearance, logout.
