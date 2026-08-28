# Architecture — Web Client (mobile-first)

**Project:** Personal AI Assistant
**Status:** Authoritative
**Purpose:** Fast-path development & real-time demo sebelum iOS native.

## 1. Mengapa Web Dulu

- Cepat dibangun & diubah.
- Real-time test langsung di browser.
- Bisa didemokan fungsionalitas ke orang tanpa build iOS.
- Jadi **patokan behavior/UX** sebelum migrasi ke SwiftUI.

iOS tetap produk native primary (SRS 11, 33). Web adalah fast-path validator.

## 2. Stack

- **Next.js** (App Router) + **React** + **TypeScript**
- **Tailwind CSS** — mobile-first utility, responsif
- Data fetching: Server Components / fetch ke backend API (REST)

## 3. Mobile-First Design

- Desain dari ukuran layar kecil dulu (375px), kemudian naik ke tablet/desktop.
- Layout mobile: tab bar bawah (Home, Inbox, Assistant, Settings) — mirror iOS (SRS 9).
- Komponen reusable, styling tersentralisasi (mirror Design System SRS 30):
  Colors / Typography / Spacing / Buttons / Cards / Inputs / Badges / Sheets / Feedback.

## 4. Alur Konsisten dengan iOS

Behavior contract SAMA dengan iOS (dari E2E frozen). Web hanya beda tech.

Screens (mirror SRS 8):
- Onboarding
- Home (overview + quick capture)
- Inbox
- Task/Note/Reminder detail
- Assistant (chat)
- Settings

## 5. Integrasi Backend

- REST ke `/api/v1/*` (docs/specs/api).
- Auth: JWT di httpOnly cookie/secure storage.
- SEMUA aturan bisnis di backend; Web TIDAK memegang AI key (ADR-003).
- AI via `/ai/*` endpoint; mutation harus terstruktur + konfirmasi policy.

## 6. Batas

- Web TIDAK implementasi fitur native-only (Keychain, Push Notification fisik, OCR Vision).
- Offline Web bisa sesederhana cache; offline penuh (SwiftData) milik iOS.
- E2E yang bergantung native (permission iOS, push, Vision) tetap di iOS scope.
