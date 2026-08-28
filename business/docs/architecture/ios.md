# Architecture — iOS

**Project:** Personal AI Assistant
**Status:** Authoritative
**Derived From:** SRS 10, 11, 21, 22, 23; Constitution 9, 10

---

## 1. Layer

```text
┌──────────────────────────────────────┐
│  SwiftUI  (Views, Screens, Routers)  │
└───────────────┬──────────────────────┘
┌───────────────▼──────────────────────┐
│  Presentation (ViewModels, State)    │
└───────────────┬──────────────────────┘
┌───────────────▼──────────────────────┐
│  Domain (Entities, UseCases, Repo    │
│         Protocols)                   │
└───────────────┬──────────────────────┘
┌───────────────▼──────────────────────┐
│  Data (APIClient, SwiftData,         │
│        Repository Impl)              │
└──────────────────────────────────────┘
```

## 2. Prinsip Layer (Constitution 9, method ARCH rules)

- UI tidak langsung akses networking. → via Presentation → Domain → Data.
- Domain tidak bergantung SwiftUI.
- UI update pada MainActor.
- Async pakai Swift Concurrency (async/await).

## 3. Teknologi

- SwiftUI (UI)
- Swift Concurrency / async-await
- URLSession (networking, SRS 23)
- SwiftData (local persistence, SRS 21)
- Keychain (secure credential, SRS 7.1)
- UserNotifications (SRS 7.21)
- AuthenticationServices (auth, optional)
- Vision / PhotosUI / PDFKit (phase 2, SRS 7.25/7.26/35/36)
- XCTest / XCUITest

## 4. Pattern

MVVM + Clean Architecture + Repository + DI.

## 5. Main Screens (SRS 8, 9)

```text
TabView
├── Home
├── Inbox
├── Assistant
└── Settings
```

Detail pakai NavigationStack. Capture pakai modal/sheet.

## 6. Networking Pipeline (SRS 23)

```text
URLSession
   ↓
APIClient
   ↓
Endpoint
   ↓
DTO
   ↓
Repository
```

APIClient mendukung: cancel, timeout, retry, auth, token refresh, decoding, error mapping.

## 7. Error Handling (SRS 24)

Error dibedakan: Network, Authentication, Validation, AI, Server, Persistence,
Permission, Unknown.

UI states: Loading, Success, Empty, Error, Offline. Tanpa pesan generik tanpa aksi.

## 8. Persistence (SRS 21, 22)

- SwiftData untuk task, note, inbox, cache conversation, settings.
- Data tetap terbuka saat offline.
- Mark task/note tetap bisa dibuat offline → pending sync queue.
