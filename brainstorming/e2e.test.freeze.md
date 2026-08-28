Gas. Kita masuk ke **E2E Contract Freeze v1.0**.

Aku akan jadikan ini sebagai artifact yang **lebih ketat daripada suite sebelumnya**: bukan cuma daftar test case, tapi kontrak yang nantinya bisa dibaca agent untuk menentukan apa yang boleh dan tidak boleh dilakukan.

# E2E Contract v1.0 — Freeze

## 1. Status

```yaml
contract:
  name: Personal AI Assistant E2E Contract
  version: 1.0.0
  status: FROZEN
  authority: product_behavior
  mutable_by_agent: false
```

Prinsip utamanya:

> **Implementation harus berubah untuk memenuhi contract, bukan contract yang diubah agar implementation pass.**

---

# 2. Contract Hierarchy

Kita tetapkan hierarchy:

```text
SRS
 │
 ▼
E2E Contract
 │
 ▼
Constitution
 │
 ▼
Feature Specification
 │
 ▼
Implementation
```

Tapi ada satu nuance penting:

**SRS mendefinisikan "what/why", E2E mendefinisikan observable behavior.**

Jadi kalau agent menemukan:

```text
SRS:
"User can create reminders using natural language."
```

E2E menjelaskan bentuk behavior konkretnya:

```text
"Remind me tomorrow at 10 AM to call Budi."
        ↓
Reminder
        ↓
Tomorrow
        ↓
10:00
```

---

# 3. Test ID Convention

Semua test menggunakan immutable ID.

```text
E2E-{DOMAIN}-{NUMBER}
```

Contoh:

```text
E2E-AUTH-001
E2E-TASK-001
E2E-AI-001
E2E-REMINDER-001
E2E-TELEGRAM-001
E2E-OFFLINE-001
```

ID **tidak boleh berubah** walaupun:

* wording berubah
* UI berubah
* implementation berubah
* API berubah
* architecture berubah

---

# 4. Severity

Kita gunakan tiga level.

### P0 — Critical

Tanpa ini product tidak berfungsi.

```text
Authentication
Task
Natural Language
AI Assistant
Reminder
Notification
Persistence
Offline
Telegram
```

### P1 — Important

Product tetap usable tetapi capability berkurang.

```text
Notes
Search
Inbox
Deep Link
AI Summarization
Settings
```

### P2 — Enhancement

Tidak memblokir release.

```text
Advanced AI
Advanced Search
Additional Integrations
Advanced Accessibility
```

---

# 5. Deterministic Test Environment

E2E tidak boleh tergantung pada waktu dunia nyata.

Environment standar:

```yaml
environment:
  timezone: Asia/Jakarta

  clock:
    date: 2026-09-01
    time: 09:00

  network:
    default: online

  ai:
    mode: deterministic

  notifications:
    controllable: true

  data:
    reset_before_suite: true
```

Dengan demikian:

```text
"tomorrow"
```

selalu berarti:

```text
2026-09-02
```

---

# 6. Test Account

E2E memakai account khusus.

```yaml
user:
  name: E2E Test User
  email: e2e-user@example.test
```

Test account harus:

* isolated
* resettable
* disposable
* tidak memakai data production

---

# 7. Data Isolation

Setiap test harus dimulai dari state yang diketahui.

Default:

```text
RESET
 ↓
SEED
 ↓
RUN TEST
 ↓
VERIFY
```

Contoh:

```text
Reset user
 ↓
Create "Prepare portfolio"
 ↓
Run E2E-TASK-001
```

Test tidak boleh mengandalkan hasil test sebelumnya.

---

# 8. AI Contract

Ini bagian yang paling penting.

Kita **tidak menjadikan wording LLM sebagai contract**.

Misalnya:

```text
"Sure! I've created the reminder."
```

atau:

```text
"Done — reminder created."
```

keduanya valid.

Yang diuji adalah:

```text
intent
entities
action
side effect
```

---

# 9. AI Semantic Contract

Contoh:

```text
Input:

Call Budi tomorrow at 10 AM
```

Expected semantic result:

```yaml
intent: create_reminder

title:
  semantic: "Call Budi"

date:
  relative: tomorrow

time:
  value: "10:00"
```

AI boleh menghasilkan wording berbeda.

Tetapi tidak boleh menghasilkan:

```text
date: today
time: 14:00
title: Buy groceries
```

---

# 10. AI Confidence Rule

Kalau AI tidak yakin:

```text
LOW CONFIDENCE
      ↓
CLARIFICATION
```

Bukan:

```text
LOW CONFIDENCE
      ↓
GUESS
      ↓
MUTATE USER DATA
```

Ini akan kita jadikan **Constitution rule** nanti.

---

# 11. Mutation Safety

Ada dua kategori AI interaction:

### Read

Contoh:

```text
"What tasks do I have today?"
```

Tidak membutuhkan confirmation.

### Mutation

Contoh:

```text
"Delete my task."
"Create reminder."
"Complete this task."
```

Mutation harus mengikuti confirmation policy.

Untuk MVP:

```text
Ambiguous mutation → confirmation
Clear mutation → execute
```

---

# 12. P0 Contract Matrix

Sekarang kita freeze P0.

| ID               | Capability                    | Severity |
| ---------------- | ----------------------------- | -------- |
| E2E-AUTH-001     | Register                      | P0       |
| E2E-AUTH-002     | Login                         | P0       |
| E2E-AUTH-003     | Session persistence           | P0       |
| E2E-TASK-001     | Create task                   | P0       |
| E2E-TASK-002     | View task                     | P0       |
| E2E-TASK-003     | Edit task                     | P0       |
| E2E-TASK-004     | Complete task                 | P0       |
| E2E-CAPTURE-001  | Text capture                  | P0       |
| E2E-CAPTURE-002  | Natural language task         | P0       |
| E2E-CAPTURE-003  | Ambiguous input               | P0       |
| E2E-AI-001       | Assistant                     | P0       |
| E2E-AI-002       | Context-aware answer          | P0       |
| E2E-AI-003       | Create task through AI        | P0       |
| E2E-AI-004       | Create reminder through AI    | P0       |
| E2E-AI-005       | No hallucinated data          | P0       |
| E2E-REMINDER-001 | Create reminder               | P0       |
| E2E-REMINDER-002 | Reminder notification         | P0       |
| E2E-PERSIST-001  | Task persistence              | P0       |
| E2E-OFFLINE-001  | Offline task creation         | P0       |
| E2E-OFFLINE-002  | Sync after reconnect          | P0       |
| E2E-TELEGRAM-001 | Connect Telegram              | P0       |
| E2E-TELEGRAM-002 | Telegram command              | P0       |
| E2E-TELEGRAM-003 | Telegram → iOS sync           | P0       |
| E2E-TELEGRAM-004 | Unauthorized Telegram command | P0       |

---

# 13. P1 Contract

```text
E2E-NOTE-*
E2E-SEARCH-*
E2E-INBOX-*
E2E-DEEPLINK-*
E2E-AI-SUMMARY-*
E2E-SETTINGS-*
E2E-ACCESS-*
```

P1 boleh dikerjakan setelah P0 stabil.

---

# 14. P2 Contract

Untuk sekarang kita **hanya define boundary**, belum implement.

```text
E2E-WHATSAPP-*
E2E-CALENDAR-*
E2E-CONTACTS-*
E2E-OCR-*
E2E-VECTOR-SEARCH-*
E2E-KNOWLEDGE-GRAPH-*
E2E-WEEKLY-INSIGHT-*
```

Ini sengaja belum masuk implementation scope.

---

# 15. Critical Journey Contract

Selain individual test, kita punya journey.

## JOURNEY-001

```text
Register
 ↓
Login
 ↓
Home
```

## JOURNEY-002

```text
Natural Language
 ↓
AI Interpretation
 ↓
Task
 ↓
Task List
```

## JOURNEY-003

```text
Natural Language
 ↓
Reminder
 ↓
Notification
 ↓
Reminder Detail
```

## JOURNEY-004

```text
AI Assistant
 ↓
Create Task
 ↓
Home
```

## JOURNEY-005

```text
Telegram
 ↓
AI
 ↓
Reminder
 ↓
iOS
```

## JOURNEY-006

```text
Offline
 ↓
Create Task
 ↓
Reconnect
 ↓
Sync
 ↓
Relaunch
 ↓
Task exists
```

---

# 16. Black-Box Boundary

Agent **boleh melihat**:

```text
UI
User input
Visible state
Notifications
External integration behavior
```

Agent **tidak boleh menggunakan** sebagai E2E assertion:

```text
Database
API response
HTTP status
Swift class
SwiftUI view
ViewModel
Repository
MST
MobX
CoreData
SwiftData
SQL
LLM SDK
```

Misalnya:

❌

```text
POST /tasks returned 201
```

✅

```text
Task appears in task list.
```

---

# 17. Network Simulation

E2E environment wajib mampu:

```text
ONLINE
OFFLINE
ONLINE
```

Minimal scenario:

```text
ONLINE
 ↓
Create task
 ↓
OFFLINE
 ↓
Create task
 ↓
ONLINE
 ↓
Verify synchronization
```

---

# 18. Notification Simulation

Kita **tidak menunggu real-world clock**.

Test environment harus bisa advance time:

```text
09:00
 ↓
Create reminder at 10:00
 ↓
Advance clock → 10:00
 ↓
Notification appears
```

Ini jauh lebih reliable.

---

# 19. Telegram Test Environment

Telegram juga harus deterministic.

Idealnya kita punya:

```text
Test Telegram Account
        │
        ▼
Test Integration
        │
        ▼
Application
```

Agent tidak boleh menggunakan personal Telegram account.

---

# 20. External Service Failure

Kita wajib punya simulated failures.

```text
AI unavailable
Backend unavailable
Telegram unavailable
Network unavailable
Notification denied
```

Expected:

```text
No crash
No data corruption
No fabricated success
```

---

# 21. E2E Assertion Levels

Assertion dibagi menjadi:

### Level 1 — Exact

Untuk deterministic value.

```text
10:00
```

### Level 2 — Structural

```text
Task exists
Reminder exists
Notification exists
```

### Level 3 — Semantic

Untuk AI.

```text
Intent = create_reminder
Person = Budi
Date = tomorrow
```

### Level 4 — Negative

```text
Task must NOT exist
Unauthorized user must NOT mutate data
```

Ini akan sangat membantu agent.

---

# 22. Flakiness Rule

Test yang flaky **tidak boleh sekadar di-retry sampai PASS**.

Default:

```text
FAIL
 ↓
Investigate
```

Retry hanya diperbolehkan untuk:

```text
known transient infrastructure failure
```

Bukan:

```text
AI output random
timing race
bad implementation
```

---

# 23. Agent Test Modification Policy

Ini akan menjadi rule keras:

```yaml
agent_permissions:
  read_tests: true
  execute_tests: true
  modify_tests: false
  delete_tests: false
  skip_tests: false
  weaken_assertions: false
```

Untuk mengubah test:

```text
Human approval
+
SRS change
```

---

# 24. Failure Protocol

Jika E2E gagal:

```text
TEST FAILURE
      ↓
Collect:
├── Test ID
├── Expected
├── Actual
├── Screenshot
├── Logs
├── Relevant Spec
└── Environment
      ↓
Agent analyzes
      ↓
Fix implementation
      ↓
Run test again
```

Maximum:

```text
3 repair attempts
```

Setelah itu:

```text
HUMAN REVIEW REQUIRED
```

---

# 25. Traceability Contract

Setiap requirement harus punya hubungan:

```text
SRS
 ↓
E2E
 ↓
SPEC
 ↓
CODE
```

Contoh:

```text
FR-AI-001
    │
    ├── E2E-CAPTURE-002
    ├── E2E-AI-003
    └── E2E-FLOW-002
             │
             ▼
        SPEC-AI-001
             │
             ▼
       implementation
```

Kalau sebuah feature tidak punya E2E:

```text
⚠️ unverified behavior
```

---

# 26. Freeze Rules

Mulai dari sini:

### Agent tidak boleh:

```text
❌ menambah requirement
❌ menghapus requirement
❌ mengubah expected behavior
❌ melemahkan assertion
❌ menghapus failing test
❌ skip P0
```

### Agent boleh:

```text
✅ implement feature
✅ refactor implementation
✅ optimize architecture
✅ improve performance
✅ fix bug
✅ add internal tests
```

---

# 27. Release Gate

Definition of Release:

```yaml
release:
  p0:
    required: true
    passing: 100%

  p1:
    required: false

  p2:
    required: false

  known_p0_failures:
    allowed: false
```

Jadi:

```text
P0 = 100%
```

atau tidak release.

---

# 28. Final Frozen Contract

Secara sederhana:

```text
             ┌─────────────────┐
             │       SRS       │
             └────────┬────────┘
                      │
                      ▼
             ┌─────────────────┐
             │   E2E CONTRACT  │ 🔒
             └────────┬────────┘
                      │
              ┌───────┴───────┐
              │               │
              ▼               ▼
       Deterministic AI   Real AI Eval
              │
              ▼
        CONSTITUTION
              │
              ▼
           SPECS
              │
              ▼
       IMPLEMENTATION
              │
              ▼
           E2E RUN
              │
        ┌─────┴─────┐
        │           │
       FAIL        PASS
        │           │
        ▼           ▼
      REPAIR       DONE
        │
        └──────► E2E
```

---

## Yang sekarang sudah kita "kunci"

Dengan ini, **E2E bukan lagi sekadar test suite**. Ia sudah menjadi:

> **Frozen Behavioral Contract v1.0**

Dan menurutku ini sudah cukup kuat untuk masuk ke fase berikutnya.

### Next: `CONSTITUTION.md`

Di tahap berikutnya kita bikin aturan untuk AI coding agent, bukan aturan product.

Misalnya agent akan dikunci oleh prinsip seperti:

```text
1. Never modify a frozen E2E contract to make implementation pass.
2. Never invent requirements.
3. Never implement unspecified behavior.
4. Never silently guess ambiguous user intent.
5. Never mutate user data without satisfying confirmation policy.
6. Prefer simple architecture over premature abstraction.
7. Every implementation must be traceable to a spec.
8. Every spec must be traceable to SRS + E2E.
9. P0 failures block completion.
10. Maximum 3 autonomous repair attempts.
```

Setelah `CONSTITUTION.md` selesai, barulah kita punya **tiga fondasi utama**:

```text
SRS
 │
 ├── WHY / WHAT
 │
 E2E CONTRACT 🔒
 │
 ├── OBSERVABLE BEHAVIOR
 │
 CONSTITUTION 🔒
 │
 └── HOW THE AGENT IS ALLOWED TO WORK
```

Baru setelah itu kita generate **`SPEC.md + implementation plan` per feature**. Itu titik di mana AI agent sudah punya pagar yang cukup kuat untuk mulai menghasilkan code tanpa terlalu banyak "halu".

