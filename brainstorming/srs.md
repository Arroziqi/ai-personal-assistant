# Software Requirements Specification (SRS)

## Personal AI Assistant

**Version:** 1.0
**Status:** Draft
**Platform:** iOS + Backend Service
**Primary Interface:** iOS App
**Secondary Interfaces:** Telegram / WhatsApp / External Messaging Channels
**Document Type:** Software Requirements Specification

---

# 1. Introduction

## 1.1 Purpose

Personal AI Assistant adalah aplikasi personal productivity yang bertindak sebagai **asisten pribadi berbasis AI**.

Aplikasi memungkinkan pengguna menangkap informasi dari berbagai sumber seperti:

* text
* task
* note
* image
* document
* voice
* chat message
* external messaging platform

Kemudian sistem menggunakan AI untuk memahami konteks informasi tersebut dan membantu pengguna:

* membuat task
* membuat reminder
* mencatat informasi
* mengorganisir informasi
* merangkum percakapan atau dokumen
* menentukan prioritas
* mencari informasi
* memberikan rekomendasi
* menjawab pertanyaan berdasarkan data pribadi pengguna

Tujuan utama aplikasi adalah:

> **User tidak perlu memikirkan cara mengorganisir informasi. User cukup "ngomong" kepada assistant, kemudian AI yang mengubahnya menjadi informasi terstruktur.**

---

# 2. Product Vision

## 2.1 Vision

Membangun sebuah **personal command center** yang selalu tersedia dan dapat menerima input dari berbagai channel.

Contoh:

User sedang berada di WhatsApp dan mengirim pesan kepada assistant:

> "Besok jam 10 meeting sama client ABC, habis itu ingetin aku kirim proposal."

Sistem akan memahami pesan tersebut dan menghasilkan:

```text
Tomorrow
10:00
Client ABC Meeting

After Meeting
Send proposal

Reminder
Tomorrow 11:30
Send proposal to Client ABC
```

User tidak perlu membuka aplikasi, membuat task secara manual, mengisi tanggal, kemudian membuat reminder.

---

# 3. Goals

## 3.1 Primary Goals

1. Membuat personal productivity assistant berbasis AI.
2. Memungkinkan user memasukkan informasi dengan natural language.
3. Mengubah unstructured information menjadi structured data.
4. Menyediakan satu tempat untuk task, note, reminder, dan knowledge.
5. Mendukung interaksi melalui iOS app.
6. Mendukung integrasi messaging platform melalui backend.
7. Menyediakan AI assistant yang memahami data pribadi user.
8. Menyediakan local-first experience pada iOS.
9. Menunjukkan kemampuan native iOS secara mendalam.
10. Menunjukkan kemampuan backend, API design, database, AI integration, dan third-party integration.

---

# 4. Non-Goals

Versi awal tidak ditujukan untuk menjadi:

* full project management tool
* enterprise collaboration platform
* social network
* full-featured chat application
* accounting application
* CRM
* replacement untuk WhatsApp/Telegram
* general-purpose AI chatbot

Fokus utama tetap:

> **Personal organization + AI assistant.**

---

# 5. Target Users

## 5.1 Primary User

Individu yang memiliki banyak:

* task
* meeting
* reminder
* personal notes
* ideas
* conversations
* documents
* information

dan ingin mengorganisasikannya tanpa banyak input manual.

## 5.2 Example User

Seorang software engineer yang menerima informasi dari:

* WhatsApp
* Telegram
* email
* meeting
* notes
* documents

dan sering lupa:

* follow-up
* deadline
* meeting
* pekerjaan kecil
* ide yang pernah muncul.

---

# 6. Core User Experience

Prinsip utama aplikasi:

> **Capture first, organize automatically.**

User tidak diwajibkan menentukan apakah sebuah input adalah:

* task
* note
* reminder
* event
* idea

AI yang menentukan.

Contoh:

```text
User Input

"Jumat depan jam 3 ketemu Andi buat bahas project X.
Jangan lupa bawa proposal."
```

AI menghasilkan:

```text
Event
Friday
15:00
Meeting with Andi

Task
Bring proposal

Project
Project X
```

---

# 7. Functional Requirements

# 7.1 Authentication

System SHALL menyediakan authentication.

### Requirements

* User dapat melakukan registration.
* User dapat melakukan login.
* User dapat logout.
* User dapat melakukan session refresh.
* Session harus menggunakan secure authentication mechanism.
* Credential/token tidak boleh disimpan dalam plain text.

### iOS

Authentication state harus dapat bertahan setelah aplikasi ditutup.

Secure credential storage menggunakan:

* Keychain

---

# 7.2 Onboarding

Aplikasi menyediakan onboarding singkat.

Onboarding menjelaskan:

1. Apa fungsi assistant.
2. Bagaimana AI bekerja.
3. Bagaimana user memberikan input.
4. Bagaimana integrasi messaging bekerja.
5. Privacy & data handling.

User dapat melewati onboarding.

---

# 7.3 Home Dashboard

Home merupakan halaman utama aplikasi.

Home menampilkan:

### Today's Overview

```text
Good morning

3 Tasks
2 Reminders
1 Meeting
```

### Today's Tasks

Menampilkan task yang:

* belum selesai
* jatuh tempo hari ini
* memiliki priority tinggi

### Upcoming

Menampilkan:

* upcoming task
* reminder
* event

### AI Insight

AI dapat memberikan insight seperti:

```text
You have 3 high-priority tasks today.

Your most overdue item is:
"Send project proposal"
```

### Quick Capture

User dapat langsung:

* mengetik
* voice input
* mengambil foto
* memilih document

---

# 7.4 Capture

Capture merupakan fitur inti aplikasi.

User dapat membuat input melalui:

### Text

```text
"Call Budi tomorrow at 4"
```

### Voice

User berbicara:

> "Besok jam empat telepon Budi."

### Image

User mengambil foto:

* handwritten note
* screenshot
* document

### Document

User dapat memasukkan:

* PDF
* text document

### URL

User dapat menyimpan link.

---

# 7.5 AI Processing

Setiap capture dapat diproses oleh AI.

Pipeline:

```text
Input
  ↓
Preprocessing
  ↓
AI Understanding
  ↓
Intent Detection
  ↓
Entity Extraction
  ↓
Structured Data
  ↓
Validation
  ↓
Persistence
```

AI harus dapat mengidentifikasi:

* intent
* task
* date
* time
* people
* location
* priority
* category
* project
* reminder
* relationships

---

# 7.6 Natural Language Task Creation

User dapat membuat task menggunakan natural language.

Example:

```text
"Besok jam 10 kirim proposal ke Budi"
```

System menghasilkan:

```json
{
  "type": "task",
  "title": "Send proposal to Budi",
  "dueDate": "tomorrow",
  "dueTime": "10:00",
  "priority": "medium"
}
```

System harus menampilkan confirmation apabila AI tidak yakin terhadap informasi penting.

Contoh:

```text
Did you mean tomorrow at 10:00 AM?

[Confirm]
[Edit]
```

---

# 7.7 Smart Reminder

Reminder dapat dibuat melalui natural language.

Example:

> "Ingatkan aku beli tiket pesawat minggu depan."

AI menentukan:

```text
Reminder
Buy flight ticket

Date
Next week
```

Apabila tanggal ambigu, system meminta clarification.

---

# 7.8 Notes

User dapat membuat notes.

Note dapat berisi:

* plain text
* rich text
* images
* links
* attachments

AI dapat:

* summarize
* categorize
* generate title
* extract tasks
* extract people
* extract dates
* generate keywords

---

# 7.9 AI Summarization

User dapat meminta summary dari:

* note
* document
* conversation
* captured information

Output:

```text
Summary

3 Key Points

1. Project deadline moved to Friday.
2. Client requested additional revision.
3. Proposal needs to be sent before Thursday.

Action Items

- Update proposal
- Send revision
```

---

# 7.10 AI Assistant

Aplikasi menyediakan AI conversational assistant.

User dapat bertanya:

> "What should I focus on today?"

AI mengambil context dari:

* tasks
* reminders
* events
* notes
* recent captures

Kemudian memberikan response.

Contoh:

```text
You have 5 tasks today.

I recommend focusing on:

1. Client proposal
   High priority
   Due today

2. Follow up invoice
   Overdue by 2 days

You have a meeting at 15:00,
so I recommend finishing the proposal first.
```

---

# 7.11 Context-Aware AI

AI tidak hanya menggunakan conversation context.

AI dapat menggunakan:

```text
User Context
├── Tasks
├── Notes
├── Reminders
├── Events
├── Projects
├── People
└── Recent Activity
```

AI harus dapat menjawab pertanyaan berdasarkan data tersebut.

Example:

> "Apa yang belum aku follow up minggu ini?"

System melakukan retrieval terhadap task/activity terkait.

---

# 7.12 Search

User dapat mencari:

* tasks
* notes
* reminders
* conversations
* documents
* people

Search mendukung:

* keyword search
* filters
* date
* category
* status

Future version dapat menggunakan semantic search.

---

# 7.13 Smart Search

User dapat melakukan query natural language:

> "Cari catatan tentang project X bulan lalu."

System memahami:

```text
query = project X
dateRange = previous month
type = note
```

---

# 7.14 Task Management

Task memiliki:

```text
id
title
description
status
priority
dueDate
dueTime
category
project
createdAt
updatedAt
completedAt
```

Status:

```text
todo
inProgress
completed
cancelled
```

Priority:

```text
low
medium
high
urgent
```

User dapat:

* create
* update
* complete
* delete
* postpone
* reschedule

---

# 7.15 Task Detail

Task detail menampilkan:

* title
* description
* due date
* reminder
* priority
* project
* related notes
* related conversations
* AI context

Example:

```text
Send proposal

Due
Tomorrow 10:00

Priority
High

Related

Client ABC Meeting
Meeting Notes
Conversation with Budi
```

---

# 7.16 Messaging Integration

System menyediakan integration layer untuk external messaging platforms.

Target platform:

1. Telegram
2. WhatsApp
3. Email

Integration harus menggunakan adapter architecture sehingga setiap provider tidak mengubah core business logic.

Architecture:

```text
Messaging Gateway

        │
        ├── Telegram Adapter
        │
        ├── WhatsApp Adapter
        │
        └── Email Adapter

                ↓

        Message Normalizer

                ↓

          AI Processing

                ↓

        Assistant Service
```

---

# 7.17 Telegram Integration

Telegram digunakan sebagai integration pertama karena cocok untuk MVP.

User dapat mengirim:

```text
"Remind me tomorrow to call Budi"
```

Assistant memproses pesan.

Response:

```text
Done.

I'll remind you tomorrow at 09:00
to call Budi.
```

Telegram message harus dapat dikonversi menjadi internal command.

---

# 7.18 WhatsApp Integration

WhatsApp disediakan sebagai integration target.

System harus menggunakan official/business-supported integration mechanism.

WhatsApp integration tidak boleh bergantung pada:

* unofficial WhatsApp scraping
* reverse-engineered private API
* user credential harvesting

Apabila provider/API restriction membuat integration tidak tersedia untuk development environment, Telegram digunakan sebagai primary demonstration channel.

---

# 7.19 Message Normalization

Semua incoming message harus diubah ke format internal.

Contoh:

```json
{
  "provider": "telegram",
  "externalMessageId": "123456",
  "senderId": "external-user-id",
  "text": "Remind me tomorrow to call Budi",
  "timestamp": "2026-08-27T08:00:00Z"
}
```

Setelah normalization, core application tidak perlu mengetahui apakah pesan berasal dari Telegram atau WhatsApp.

---

# 7.20 Outgoing Message

Assistant dapat mengirim response kembali ke provider.

Contoh:

```text
User
 ↓
Telegram
 ↓
Backend
 ↓
AI
 ↓
Task Service
 ↓
Telegram
 ↓
Assistant Response
```

---

# 7.21 Notifications

iOS app mendukung local dan remote notification.

Notification digunakan untuk:

* task reminder
* upcoming event
* overdue task
* AI-generated reminder
* important assistant message

Example:

```text
10 minutes until your meeting with Client ABC.
```

Notification dapat membuka detail terkait menggunakan deep link.

---

# 7.22 Deep Linking

Notification atau external source dapat membuka resource tertentu.

Example:

```text
assistant://task/123
assistant://note/456
assistant://reminder/789
```

System harus melakukan routing ke detail screen yang sesuai.

---

# 7.23 Calendar Integration

Future-ready integration dengan Apple Calendar.

User dapat:

* melihat event
* menghubungkan task dengan event
* membuat event melalui AI

Example:

> "Schedule a meeting with Budi tomorrow at 3 PM."

AI dapat membuat calendar event setelah confirmation.

---

# 7.24 Contacts Integration

AI dapat mengenali nama person.

Example:

> "Call John tomorrow."

System dapat melakukan matching terhadap contact lokal jika permission diberikan.

---

# 7.25 OCR

Image dapat diproses menggunakan native iOS Vision framework.

Pipeline:

```text
Camera / Photos
       ↓
Vision OCR
       ↓
Extracted Text
       ↓
AI
       ↓
Structured Information
```

Example:

Foto handwritten note:

```text
Meeting with Budi
Friday 3PM
Bring proposal
```

menjadi:

```text
Event
Meeting with Budi
Friday 15:00

Task
Bring proposal
```

---

# 7.26 Document Processing

System mendukung document ingestion.

Minimal:

* PDF
* TXT

PDF processing:

```text
PDF
 ↓
Text Extraction
 ↓
Chunking
 ↓
AI Processing
 ↓
Summary / Tasks / Knowledge
```

---

# 7.27 AI Generated Insights

System dapat menghasilkan insight berkala.

Example:

```text
Weekly Insight

You completed 18 tasks this week.

Most common category:
Work

3 tasks were repeatedly postponed.

You may want to review:
"Update portfolio"
```

Insight tidak boleh dianggap sebagai fakta apabila AI tidak memiliki data yang cukup.

---

# 8. Main Screens

Aplikasi dibatasi pada beberapa screen utama.

## 8.1 Onboarding

Purpose:

* explain application
* permissions
* authentication

---

## 8.2 Home

Contains:

* daily overview
* tasks
* reminders
* upcoming events
* AI insight
* quick capture

---

## 8.3 Inbox

Inbox berisi seluruh capture yang belum atau sudah diproses.

Example:

```text
Inbox

Today

"Meeting with Budi..."
"Buy Mac charger..."
Screenshot
Voice note
```

User dapat melihat hasil AI processing.

---

## 8.4 Detail

Detail screen bersifat reusable.

Dapat menampilkan:

* Task
* Note
* Reminder
* Event
* Document

---

## 8.5 AI Assistant

Chat interface untuk berkomunikasi dengan assistant.

Features:

* text input
* voice input
* conversation history
* suggested prompts
* contextual answers

---

## 8.6 Profile / Settings

Contains:

* account
* connected integrations
* notification settings
* AI settings
* privacy
* appearance
* logout

---

# 9. Navigation

Recommended navigation:

```text
TabView

├── Home
├── Inbox
├── Assistant
└── Settings
```

Detail menggunakan NavigationStack.

Capture menggunakan modal / sheet.

---

# 10. Architecture

Recommended architecture:

```text
┌──────────────────────────────────┐
│             SwiftUI              │
│             UI Layer             │
└────────────────┬─────────────────┘
                 │
┌────────────────▼─────────────────┐
│          Presentation            │
│       ViewModel / State           │
└────────────────┬─────────────────┘
                 │
┌────────────────▼─────────────────┐
│              Domain              │
│                                  │
│ Entities                         │
│ Use Cases                        │
│ Repository Protocols             │
└────────────────┬─────────────────┘
                 │
┌────────────────▼─────────────────┐
│               Data               │
│                                  │
│ API                             │
│ Persistence                     │
│ Repository Implementations      │
└──────────────────────────────────┘
```

---

# 11. iOS Technology Stack

Recommended:

```text
Swift
SwiftUI
Swift Concurrency
async/await
URLSession
SwiftData
Keychain
PhotosUI
Vision
PDFKit
UserNotifications
AuthenticationServices
XCTest
XCUITest
Swift Package Manager
```

Architecture:

```text
MVVM
+
Clean Architecture
+
Repository Pattern
+
Dependency Injection
```

Tidak perlu menggunakan terlalu banyak third-party framework.

Tujuannya justru untuk menunjukkan kemampuan native iOS.

---

# 12. Backend Architecture

Backend menggunakan Go.

```text
                ┌──────────────┐
                │   iOS App    │
                └──────┬───────┘
                       │
                REST / HTTPS
                       │
                ┌──────▼───────┐
                │ API Gateway  │
                └──────┬───────┘
                       │
        ┌──────────────┼──────────────┐
        │              │              │
        ▼              ▼              ▼
   Auth Service   Task Service   AI Service
        │              │              │
        └──────────────┼──────────────┘
                       │
                ┌──────▼───────┐
                │ PostgreSQL   │
                └──────────────┘
```

Integration worker:

```text
Telegram / WhatsApp / Email
             │
             ▼
      Integration Gateway
             │
             ▼
       Message Queue
             │
             ▼
      Message Processor
             │
             ▼
        AI Service
```

---

# 13. Backend Technology

Recommended:

```text
Go
REST API
PostgreSQL
JWT
Redis (optional)
Background Worker
Docker
```

Optional:

```text
Object Storage
Message Queue
Vector Database
```

Vector database tidak diperlukan untuk MVP.

---

# 14. API Requirements

## Authentication

```text
POST /api/v1/auth/register
POST /api/v1/auth/login
POST /api/v1/auth/refresh
POST /api/v1/auth/logout
```

## Tasks

```text
GET    /api/v1/tasks
POST   /api/v1/tasks
GET    /api/v1/tasks/:id
PATCH  /api/v1/tasks/:id
DELETE /api/v1/tasks/:id
```

## Notes

```text
GET    /api/v1/notes
POST   /api/v1/notes
GET    /api/v1/notes/:id
PATCH  /api/v1/notes/:id
DELETE /api/v1/notes/:id
```

## Inbox

```text
GET   /api/v1/inbox
POST  /api/v1/inbox
PATCH /api/v1/inbox/:id
```

## AI

```text
POST /api/v1/ai/organize
POST /api/v1/ai/summarize
POST /api/v1/ai/extract
POST /api/v1/ai/chat
```

## Integrations

```text
GET    /api/v1/integrations
POST   /api/v1/integrations/:provider/connect
DELETE /api/v1/integrations/:provider
```

## Assistant Messages

```text
POST /api/v1/messages
GET  /api/v1/conversations
GET  /api/v1/conversations/:id
```

---

# 15. Data Model

Core entities:

```text
User
Task
Note
Reminder
Event
InboxItem
Conversation
Message
Integration
Attachment
Project
Person
AIInteraction
```

Relationship:

```text
User
 │
 ├── Tasks
 ├── Notes
 ├── Reminders
 ├── Events
 ├── InboxItems
 ├── Conversations
 ├── Integrations
 └── Projects
```

---

# 16. Task Entity

```text
Task
-----
id
userId
title
description
status
priority
dueDate
dueTime
projectId
createdAt
updatedAt
completedAt
```

---

# 17. Inbox Entity

```text
InboxItem
---------
id
userId
source
content
contentType
processingStatus
aiResult
createdAt
processedAt
```

Source:

```text
ios
telegram
whatsapp
email
camera
voice
document
url
```

---

# 18. Integration Entity

```text
Integration
-----------
id
userId
provider
externalAccountId
status
accessTokenReference
createdAt
updatedAt
```

Sensitive credentials must not be stored directly in normal application tables.

---

# 19. AI Processing

AI must return structured output whenever the operation modifies application state.

Example:

```json
{
  "intent": "create_task",
  "confidence": 0.94,
  "task": {
    "title": "Send proposal",
    "dueDate": "2026-08-28",
    "dueTime": "10:00",
    "priority": "high"
  }
}
```

AI output must be validated before persistence.

AI SHALL NOT directly execute database mutations.

Recommended:

```text
AI
 ↓
Structured Command
 ↓
Validation
 ↓
Domain Use Case
 ↓
Database
```

---

# 20. AI Safety & Reliability

AI dapat salah memahami user input.

Karena itu:

### High Confidence

```text
AI
 ↓
Validation
 ↓
Execute
```

### Low Confidence

```text
AI
 ↓
Clarification
 ↓
User Confirmation
 ↓
Execute
```

Example:

> "Remind me next Friday."

System:

> "What time should I remind you?"

AI tidak boleh mengarang informasi yang tidak diberikan user.

---

# 21. Local Persistence

iOS harus menggunakan local persistence untuk:

* tasks
* notes
* inbox
* cached conversations
* settings

Recommended:

```text
SwiftData
```

App harus tetap dapat membuka data yang sudah tersimpan ketika offline.

---

# 22. Offline Behavior

Ketika offline:

User dapat:

* melihat existing data
* membuat task
* membuat note
* mengedit task
* menyelesaikan task

Mutation disimpan sebagai pending operation.

```text
Local Database
      │
      ▼
Sync Queue
      │
      │ Internet Available
      ▼
Backend
```

Conflict resolution menggunakan:

```text
updatedAt
version
```

---

# 23. Networking

Networking layer harus mendukung:

* request cancellation
* timeout
* retry
* authentication
* token refresh
* decoding
* error mapping

Example:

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

---

# 24. Error Handling

Error harus dibedakan menjadi:

```text
Network Error
Authentication Error
Validation Error
AI Error
Server Error
Persistence Error
Permission Error
Unknown Error
```

UI states:

```text
Loading
Success
Empty
Error
Offline
```

Tidak boleh menggunakan generic:

```text
Something went wrong
```

tanpa memberikan tindakan yang dapat dilakukan user.

---

# 25. Permissions

Permission yang mungkin diperlukan:

* Notifications
* Camera
* Photos
* Microphone
* Contacts
* Calendar

Permission diminta **just-in-time**, bukan semuanya ketika pertama kali membuka app.

---

# 26. Security Requirements

System harus:

* menggunakan HTTPS
* menyimpan credential menggunakan secure storage
* tidak menyimpan API key AI di iOS app
* tidak mengirim data user ke AI tanpa authorization
* melakukan authorization di setiap protected endpoint
* melakukan input validation
* melakukan rate limiting
* menjaga secret di backend environment
* melakukan audit terhadap integration webhook

AI API key hanya berada di backend.

---

# 27. Privacy

User harus dapat mengetahui:

* data apa yang disimpan
* data apa yang dikirim ke AI
* integration apa yang aktif
* data apa yang berasal dari external provider

User harus dapat:

* disconnect integration
* delete data
* delete account

---

# 28. Performance Requirements

Target:

### App Launch

Cold launch:

```text
< 2 seconds
```

pada device modern dalam kondisi normal.

### UI

UI harus tetap responsive ketika:

* API request berlangsung
* AI processing berlangsung
* image processing berlangsung
* database synchronization berlangsung

Heavy processing tidak boleh dilakukan pada main thread.

---

# 29. Accessibility

App harus mendukung:

* Dynamic Type
* VoiceOver
* sufficient contrast
* accessibility labels
* reduce motion
* keyboard navigation jika relevan

---

# 30. Design System

Project harus memiliki reusable design system.

```text
DesignSystem
├── Colors
├── Typography
├── Spacing
├── Radius
├── Shadows
├── Buttons
├── Cards
├── Inputs
├── Badges
├── Sheets
└── Feedback
```

Tujuan:

> UI tidak memiliki styling yang tersebar di setiap screen.

---

# 31. Analytics

Analytics digunakan untuk memahami penggunaan fitur.

Events contoh:

```text
app_opened
task_created
task_completed
ai_request
ai_success
ai_failure
capture_created
integration_connected
notification_opened
```

Analytics tidak boleh mengandung data sensitif user secara langsung.

---

# 32. Observability

Backend harus memiliki:

* structured logging
* request ID
* error tracking
* latency tracking
* AI request tracking
* integration webhook logging

Example:

```text
Request ID
 ↓
API
 ↓
AI Service
 ↓
Database
```

Semua log harus dapat ditrace menggunakan request ID.

---

# 33. Testing

## Unit Testing

Test:

* domain logic
* use cases
* date parsing
* AI command parsing
* task creation
* reminder calculation
* repository behavior

## Integration Testing

Test:

* API
* database
* authentication
* AI service
* integration webhook

## UI Testing

Test critical flow:

```text
Login
 ↓
Create Task
 ↓
AI Processing
 ↓
Task Appears
 ↓
Complete Task
```

---

# 34. CI/CD

GitHub Actions digunakan untuk:

```text
Pull Request
     ↓
Lint
     ↓
Unit Test
     ↓
Build
     ↓
UI Test
     ↓
Deploy
```

Backend dapat di-deploy secara otomatis.

iOS dapat menggunakan TestFlight untuk distribution.

---

# 35. MVP Scope

Agar project tidak menjadi terlalu besar, MVP hanya mencakup:

## iOS

* Authentication
* Home
* Inbox
* Task
* Notes
* AI Assistant
* Quick Capture
* Local persistence
* Push notification
* Dark/light mode

## AI

* Natural language → task
* Natural language → reminder
* Summarization
* Task extraction
* Contextual assistant

## Backend

* Authentication
* Task API
* Note API
* Inbox API
* AI API
* Notification service
* PostgreSQL

## Integration

Primary:

```text
Telegram
```

Secondary / showcase:

```text
WhatsApp
```

---

# 36. Phase 2

Setelah MVP stabil:

* OCR
* Voice input
* PDF processing
* Calendar
* Contacts
* semantic search
* AI weekly insights
* recurring tasks
* smart prioritization

---

# 37. Phase 3

Advanced:

* WhatsApp integration
* Email integration
* multi-device sync
* background AI processing
* vector search
* personal knowledge graph
* advanced automation

---

# 38. Example End-to-End Scenario

User mengirim Telegram:

> "Besok jam 10 meeting sama Budi buat bahas portfolio. Setelah itu ingetin aku update CV."

System:

```text
Telegram
   ↓
Webhook
   ↓
Message Normalizer
   ↓
AI
   ↓
Intent Extraction
   ↓
┌─────────────────────────┐
│ Event                   │
│ Meeting with Budi       │
│ Tomorrow 10:00          │
└─────────────────────────┘

┌─────────────────────────┐
│ Task                    │
│ Update CV               │
│ Tomorrow                │
└─────────────────────────┘
   ↓
Domain
   ↓
PostgreSQL
   ↓
Notification Scheduler
   ↓
Telegram Response
```

Assistant:

> "Done. I created your meeting with Budi tomorrow at 10:00 and added a reminder to update your CV afterward."

Ketika user membuka iOS:

```text
Home

TODAY

10:00
Meeting with Budi

After meeting
Update CV

AI INSIGHT

"You have one important
task immediately after
your portfolio meeting."
```

---

# 39. Portfolio Showcase

Project ini sengaja dirancang untuk menunjukkan kemampuan berikut.

## Native iOS

```text
Swift
SwiftUI
Swift Concurrency
SwiftData
Keychain
Vision
PhotosUI
PDFKit
Push Notifications
Deep Linking
Accessibility
```

## Architecture

```text
MVVM
Clean Architecture
Repository Pattern
Dependency Injection
Modular Design
```

## Networking

```text
REST API
URLSession
Authentication
Token Refresh
Retry
Caching
Offline Sync
```

## Backend

```text
Go
REST API
PostgreSQL
JWT
Background Worker
Webhooks
Docker
```

## AI

```text
LLM API
Structured Output
Prompt Engineering
Context Retrieval
AI Validation
AI Summarization
Natural Language Processing
```

## Integration

```text
Telegram
WhatsApp
Webhooks
Push Notifications
Calendar
```

## Engineering

```text
Unit Testing
UI Testing
CI/CD
Logging
Error Handling
Security
Observability
```

---

# 40. Success Criteria

MVP dianggap berhasil apabila user dapat melakukan workflow berikut:

```text
1. Login
2. Open Home
3. Capture natural language
4. AI understands input
5. AI generates structured task
6. User confirms
7. Task saved locally
8. Task synced to backend
9. Reminder scheduled
10. Notification received
11. User completes task
12. Backend synchronized
```

Selain itu:

```text
Telegram
   ↓
Message
   ↓
AI
   ↓
Task
   ↓
iOS
```

harus dapat berjalan end-to-end.

---

# 41. Product Principle

Aplikasi harus mengikuti prinsip:

### 1. Capture without friction

User tidak perlu berpikir mengenai struktur data.

### 2. AI assists, user decides

AI membantu, tetapi user tetap memiliki kontrol.

### 3. Local first

Data yang sudah tersedia harus tetap dapat diakses offline.

### 4. Native first

Fitur yang dapat dilakukan native iOS sebaiknya memanfaatkan native capability.

### 5. Privacy first

Data personal tidak boleh diperlakukan sebagai data publik.

### 6. Small surface, deep capability

Aplikasi tidak perlu memiliki banyak screen.

Target:

```text
~5–6 main screens
```

tetapi setiap screen memiliki functionality yang cukup dalam.

---

# 42. Final Product Definition

Personal AI Assistant adalah:

> **A cross-channel personal assistant yang memungkinkan user cukup mengirimkan informasi secara natural, kemudian AI mengubahnya menjadi task, reminder, note, event, dan knowledge yang dapat digunakan kembali untuk membantu user mengambil keputusan dan mengatur aktivitas sehari-hari.**

Core experience:

```text
               USER
                 │
        ┌────────┼────────┐
        │        │        │
       iOS    Telegram   WhatsApp
        │        │        │
        └────────┼────────┘
                 ▼
          PERSONAL ASSISTANT
                 │
              AI ENGINE
                 │
       ┌─────────┼──────────┐
       │         │          │
      Task      Notes     Events
       │         │          │
       └─────────┼──────────┘
                 ▼
           PERSONAL DATA
                 │
                 ▼
          AI CONTEXT LAYER
                 │
                 ▼
       Personalized Insights
```

**Core philosophy:**

> **"Don't organize your life. Just tell your assistant."**

