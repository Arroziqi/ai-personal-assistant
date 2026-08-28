# Architecture — System Overview

**Project:** Personal AI Assistant
**Status:** Authoritative (derived from SRS + Constitution)
**Authority:** Architecture / ADR (lower than SRS, E2E, Constitution)

---

## 1. Purpose

Mendefinisikan arsitektur sistem secara keseluruhan: komponen, aliran data,
batas tanggung jawab, dan prinsip yang mengikat.

Arsitektur TIDAK boleh menambah requirement. Ia hanya menjabarkan bagaimana
requirement (SRS) dipenuhi sambil mematuhi Constitution.

## 2. Prinsip Mengikat

Dari Constitution (tidak boleh dilanggar):

- UI layer TIDAK langsung akses networking atau AI.
- Domain layer TIDAK bergantung pada SwiftUI / UIKit / framework UI.
- AI TIDAK pernah langsung mutasi persistence (SRS 19, 20; Constitution 13, 16).
- Credential / API key TIDAK pernah ada di client iOS (SRS 26; Constitution).
- Setiap state punya satu source of truth (Constitution 10).

## 3. Komponen Tingkat Tinggi

```text
┌─────────────────────────────────────────────┐
│                CHANNELS                     │
│   Web App      iOS App      Telegram        │
└──────┬─────────────┬──────────────┬─────────┘
       │             │              │
       │             │              ▼
       │             │       Integration Gateway
       │             │              │
       │             │              ▼
       │             │       Integration Worker
       ▼             ▼
┌─────────────────────────────────────────────┐
│                 BACKEND                     │
│                                             │
│   REST API ── Auth ── Task ── Note ── AI    │
│   (+ Swagger UI)          │                 │
│        │                │                   │
│        ▼                ▼                   │
│   PostgreSQL        AI Service (LLM)        │
│                                             │
│   Notification Scheduler ──→ Push Provider  │
└──────┬──────────────────────────────────────┘
       │
       ▼
┌─────────────────────────────────────────────┐
│                CLIENTS                      │
│   Web (mobile-first)        iOS             │
│   Next.js + Tailwind        SwiftUI         │
│   (cepat dev + demo)   SwiftData/Keychain   │
└─────────────────────────────────────────────┘
```

### Urutan Pengembangan Client

1. **Web (mobile-first)** dibangun dulu — cepat dev, real-time test, demo
   langsung ke orang. UI responsive mengikuti mobile pattern.
2. **iOS** dibangun kemudian — Web jadi patokan behavior/UX, mudah migrasi
   konsep ke SwiftUI. Backend + API sudah stabil.

Web TIDAK menggantikan iOS. iOS tetap produk primary native (SRS 11, 33); Web
adalah fast-path untuk develop & validate.

## 4. Aliran Proses Inti (Core Journey)

### 4.1 Natural Language → Task (SRS 7.5, 7.6)

```text
Input (iOS / Telegram)
   ↓
Preprocessing
   ↓
AI Understanding  (LLM)
   ↓
Intent Detection + Entity Extraction
   ↓
Structured Data   (intent, task, date, time, priority)
   ↓
Validation         (schema + business rule)
   ↓
Confirmation?      (ambiguity → confirm; clear → execute)
   ↓
Domain Use Case
   ↓
Persistence         (local + backend)
   ↓
Notification Schedule
```

### 4.2 Mutasi TIDAK pernah langsung dari LLM

```text
USER → LLM → Structured Intent → Validation → Business Rules → Mutation → Result
```
Bukan:
```text
USER → LLM → direct database mutation
```
(Constitution 16)

## 5. Batas Komponen

| Komponen | Tanggung jawab | Tidak boleh |
| -------- | -------------- | ----------- |
| iOS UI (SwiftUI) | render, input user, navigasi | langsung API/AI, logic bisnis |
| iOS Presentation | ViewModel/state, konversi UI | akses network langsung |
| iOS Domain | entity, use case, protocol repo | ketergantungan SwiftUI |
| iOS Data | API client, SwiftData, repo impl | aturan bisnis |
| Backend API | HTTP contract, auth, routing | AI raw output tanpa validasi |
| AI Service | LLM call, structured output | mutasi DB langsung |
| Integration Gateway | normalize pesan, adapter | core business logic |

## 6. Prinsip Local-First (SRS 21, 22)

```text
Local DB (SwiftData)
   ↓
Sync Queue (pending ops)
   ↓ Internet available
Backend
   ↓
Conflict: updatedAt + version
```

iClient TIDAK blocking pada backend. Task/note dapat dibuat offline lalu disinkronkan.

## 7. AI Confidence Rule (SRS 20, freeze section 10, 11)

- **High confidence + clear mutation** → execute.
- **Low confidence / ambiguous** → clarification / confirmation.
- TIDAK pernah guess lalu mutate.

## 8. Portofolio Stack Reference (SRS 39)

- iOS: Swift, SwiftUI, Swift Concurrency, SwiftData, Keychain, Vision, PhotosUI,
  PDFKit, UserNotifications, AuthenticationServices, XCTest/XCUITest, SPM.
- Backend: Go, REST, PostgreSQL, JWT, background worker, Docker.
- AI: LLM API, structured output, prompt engineering, context retrieval.
