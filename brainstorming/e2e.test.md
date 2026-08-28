# Black-Box E2E Test Suite

**Product:** Personal AI Assistant
**Version:** 1.0
**Test Type:** End-to-End / Black-Box
**Purpose:** Behavioral Contract
**Status:** Authoritative

---

# 1. Purpose

Dokumen ini mendefinisikan seluruh perilaku utama yang harus dapat dilakukan oleh user pada MVP Personal AI Assistant.

Test bersifat **black-box**.

Test hanya boleh berinteraksi dengan sistem melalui:

* UI aplikasi
* user input
* system permissions
* notifications
* supported external integrations

Test tidak boleh bergantung pada:

* internal class
* ViewModel
* database implementation
* repository
* API implementation
* framework yang digunakan
* internal state
* implementation-specific identifiers

---

# 2. Testing Principles

## E2E-PRINCIPLE-001 — Implementation Independence

Test tidak boleh mengetahui bagaimana feature diimplementasikan.

Valid:

```text
User enters "Call Budi tomorrow at 10 AM"
System shows a task with the expected information
```

Invalid:

```text
TaskViewModel.createTask() was called
```

---

## E2E-PRINCIPLE-002 — Observable Behavior

Assertion harus berdasarkan sesuatu yang dapat diamati user.

Valid:

```text
Task appears in Today's Tasks
```

Invalid:

```text
TaskRepository contains one record
```

---

## E2E-PRINCIPLE-003 — Business Outcome

Test memvalidasi hasil bisnis, bukan struktur implementation.

---

## E2E-PRINCIPLE-004 — AI Semantic Validation

Test AI tidak boleh bergantung pada exact wording.

Contoh:

```text
"Call Budi"
```

dan:

```text
"Call Budi tomorrow"
```

dapat dianggap valid selama informasi yang diwajibkan terpenuhi.

---

## E2E-PRINCIPLE-005 — Existing Tests Are Contracts

Implementation harus menyesuaikan test.

Test tidak boleh diubah hanya karena implementation sulit dibuat.

---

# 3. Test Environment

Test environment harus menyediakan:

```text
Clean user account
Known timezone
Known date
Known current time
Network available
Notification permission controllable
AI provider available
Telegram integration available
```

Untuk deterministic testing, environment harus memiliki kemampuan untuk mengontrol:

* current date
* current time
* timezone
* notification delivery
* AI responses apabila diperlukan

---

# 4. Test Data

## User

```text
Name:
Test User

Email:
e2e@example.test

Password:
ValidPassword123!
```

## Existing Tasks

```text
Task:
Prepare portfolio

Due:
Today

Priority:
High
```

## Existing Note

```text
Title:
Client Meeting

Content:
Meeting with Budi regarding portfolio project.
Proposal needs to be sent before Friday.
```

---

# 5. Authentication

## E2E-AUTH-001 — User Registration

### Given

User is not registered.

### When

User opens the application and chooses registration.

User enters:

```text
Name: Test User
Email: unique-test@example.test
Password: ValidPassword123!
```

User submits registration.

### Then

The account is successfully created.

User is authenticated.

User is taken to the application.

---

## E2E-AUTH-002 — Registration Validation

### Given

User is on registration screen.

### When

User submits invalid registration data.

### Then

The application shows validation errors.

Account is not created.

---

## E2E-AUTH-003 — Login

### Given

A registered account exists.

### When

User enters valid credentials.

### Then

User is authenticated.

Home screen is displayed.

---

## E2E-AUTH-004 — Invalid Login

### Given

A registered account exists.

### When

User enters an invalid password.

### Then

Login fails.

The application displays an understandable error.

User remains unauthenticated.

---

## E2E-AUTH-005 — Session Persistence

### Given

User is authenticated.

### When

User closes and relaunches the application.

### Then

User remains authenticated.

User is not asked to login again.

---

## E2E-AUTH-006 — Logout

### Given

User is authenticated.

### When

User chooses logout.

### Then

User becomes unauthenticated.

Login screen is displayed.

Protected user data is no longer accessible.

---

# 6. Onboarding

## E2E-ONBOARD-001 — First Launch Onboarding

### Given

A newly registered user opens the application for the first time.

### When

The application starts.

### Then

Onboarding is displayed.

---

## E2E-ONBOARD-002 — Complete Onboarding

### Given

User is viewing onboarding.

### When

User completes all onboarding steps.

### Then

User reaches the main application.

Onboarding does not appear again on subsequent launches.

---

## E2E-ONBOARD-003 — Skip Onboarding

### Given

User is viewing onboarding.

### When

User chooses Skip.

### Then

User reaches the main application.

---

# 7. Home

## E2E-HOME-001 — Display Daily Overview

### Given

User has tasks and reminders.

### When

User opens Home.

### Then

Home displays:

* today's task count
* relevant tasks
* upcoming items
* available AI insight

---

## E2E-HOME-002 — Empty Home

### Given

User has no tasks, reminders, or notes.

### When

User opens Home.

### Then

The application displays an appropriate empty state.

The application does not display broken or misleading information.

---

## E2E-HOME-003 — Complete Task From Home

### Given

A task appears in Today's Tasks.

### When

User marks the task as completed.

### Then

The task is shown as completed.

The outstanding task count decreases accordingly.

---

# 8. Manual Task Management

## E2E-TASK-001 — Create Task

### Given

User is authenticated.

### When

User creates:

```text
Title:
Prepare portfolio

Priority:
High
```

### Then

The task is created.

The task appears in the appropriate task list.

---

## E2E-TASK-002 — View Task Detail

### Given

A task exists.

### When

User opens the task.

### Then

The task detail displays:

* title
* description if available
* status
* priority
* due date if available

---

## E2E-TASK-003 — Edit Task

### Given

A task exists.

### When

User changes the task title.

### Then

The updated title is displayed.

---

## E2E-TASK-004 — Change Task Priority

### Given

A task exists.

### When

User changes priority from Medium to High.

### Then

The task displays High priority.

---

## E2E-TASK-005 — Complete Task

### Given

An incomplete task exists.

### When

User marks it complete.

### Then

The task status becomes completed.

---

## E2E-TASK-006 — Reopen Task

### Given

A task is completed.

### When

User marks the task incomplete.

### Then

The task becomes active again.

---

## E2E-TASK-007 — Delete Task

### Given

A task exists.

### When

User deletes the task and confirms deletion.

### Then

The task is no longer visible in the task list.

---

## E2E-TASK-008 — Cancel Delete

### Given

A task exists.

### When

User starts deleting the task but cancels.

### Then

The task remains unchanged.

---

# 9. Natural Language Capture

## E2E-CAPTURE-001 — Text Capture

### Given

User is authenticated.

### When

User enters:

```text
Buy a new MacBook charger
```

### Then

The input is captured successfully.

The captured item appears in Inbox or the appropriate destination.

---

## E2E-CAPTURE-002 — Natural Language Task

### Given

User opens Quick Capture.

### When

User enters:

```text
Call Budi tomorrow at 10 AM
```

### Then

The system identifies the input as a task/reminder-related command.

The resulting item represents:

```text
Title:
Call Budi

Date:
Tomorrow

Time:
10:00 AM
```

---

## E2E-CAPTURE-003 — Natural Language Without Time

### Given

User enters:

```text
Call Budi tomorrow
```

### Then

The system creates or proposes a task for tomorrow.

The system must not invent an arbitrary time as if it came from the user.

---

## E2E-CAPTURE-004 — Ambiguous Date

### Given

User enters:

```text
Call Budi next Friday
```

### When

The system cannot determine the intended date confidently.

### Then

The application asks for clarification or presents the interpreted date for confirmation.

---

## E2E-CAPTURE-005 — AI Extraction Confirmation

### Given

User enters a natural-language command.

### When

The AI extracts structured information.

### Then

User can review the extracted information before execution when confirmation is required.

User can:

```text
Confirm
Edit
Cancel
```

---

# 10. Reminder

## E2E-REMINDER-001 — Create Reminder

### Given

User enters:

```text
Remind me tomorrow at 9 AM to call Budi
```

### Then

A reminder is created with:

```text
Title:
Call Budi

Date:
Tomorrow

Time:
09:00
```

---

## E2E-REMINDER-002 — Reminder Appears in Upcoming

### Given

A future reminder exists.

### When

User opens Home.

### Then

The reminder appears under the appropriate upcoming section.

---

## E2E-REMINDER-003 — Edit Reminder

### Given

A reminder exists.

### When

User changes its scheduled time.

### Then

The updated time is displayed.

---

## E2E-REMINDER-004 — Delete Reminder

### Given

A reminder exists.

### When

User deletes it.

### Then

The reminder is no longer scheduled.

---

# 11. Notes

## E2E-NOTE-001 — Create Note

### Given

User opens Notes / Inbox.

### When

User creates:

```text
Title:
Client Meeting

Content:
Meeting with Budi regarding portfolio.
```

### Then

The note is saved.

---

## E2E-NOTE-002 — Edit Note

### Given

A note exists.

### When

User modifies its content.

### Then

The updated content is displayed.

---

## E2E-NOTE-003 — Delete Note

### Given

A note exists.

### When

User deletes the note.

### Then

The note is no longer displayed.

---

## E2E-NOTE-004 — AI Generate Note Title

### Given

A note has content but no meaningful title.

### When

User asks AI to organize the note.

### Then

AI generates a title representing the content.

---

# 12. AI Summarization

## E2E-AI-001 — Summarize Note

### Given

A note contains multiple paragraphs.

### When

User requests AI summary.

### Then

The application displays a summary representing the original content.

---

## E2E-AI-002 — Extract Action Items

### Given

A note contains:

```text
Meeting with Budi.

Need to send proposal before Friday.
Update portfolio page.
Follow up invoice.
```

### When

User requests action extraction.

### Then

The system identifies the action items.

Expected actions include concepts equivalent to:

```text
Send proposal
Update portfolio page
Follow up invoice
```

---

## E2E-AI-003 — Extract Date

### Given

A note contains:

```text
Proposal must be sent before Friday.
```

### When

AI processes the note.

### Then

The system identifies Friday as a relevant date.

---

## E2E-AI-004 — Extract Person

### Given

A note contains:

```text
Meeting with Budi.
```

### When

AI processes the note.

### Then

Budi is identified as a relevant person.

---

# 13. AI Assistant

## E2E-ASSISTANT-001 — Open Assistant

### Given

User is authenticated.

### When

User opens Assistant.

### Then

The assistant interface is displayed.

---

## E2E-ASSISTANT-002 — Basic Question

### Given

Assistant is open.

### When

User asks:

```text
What can you help me with?
```

### Then

The assistant provides a relevant explanation of its capabilities.

---

## E2E-ASSISTANT-003 — Ask About Today's Tasks

### Given

User has:

```text
Prepare portfolio
Call Budi
Send proposal
```

### When

User asks:

```text
What should I focus on today?
```

### Then

The assistant references the user's actual task context.

It must not claim tasks that do not exist.

---

## E2E-ASSISTANT-004 — Ask About Existing Note

### Given

A note contains information about a client meeting.

### When

User asks:

```text
What did I write about the client meeting?
```

### Then

The assistant provides information derived from the user's existing note.

---

## E2E-ASSISTANT-005 — Assistant Creates Task

### Given

Assistant is open.

### When

User says:

```text
Create a task to update my portfolio tomorrow.
```

### Then

The assistant proposes or creates the corresponding task according to the application's confirmation policy.

The task becomes visible in the task list.

---

## E2E-ASSISTANT-006 — Assistant Creates Reminder

### Given

Assistant is open.

### When

User says:

```text
Remind me tomorrow at 10 AM to call Budi.
```

### Then

The corresponding reminder is created or presented for confirmation.

---

## E2E-ASSISTANT-007 — Assistant Does Not Invent Data

### Given

User has no task named:

```text
Prepare tax report
```

### When

User asks:

```text
When should I prepare my tax report?
```

### Then

The assistant must clearly indicate that it does not have that information.

It must not fabricate a deadline.

---

# 14. AI Error Handling

## E2E-AI-ERROR-001 — AI Service Unavailable

### Given

AI processing is unavailable.

### When

User requests an AI operation.

### Then

The application displays a clear error.

Existing user data remains intact.

The application does not create fabricated AI output.

---

## E2E-AI-ERROR-002 — AI Invalid Interpretation

### Given

User provides ambiguous input.

### When

The AI cannot confidently determine the intended action.

### Then

The system asks for clarification or requires confirmation.

It must not silently execute a potentially incorrect action.

---

# 15. Inbox

## E2E-INBOX-001 — View Inbox

### Given

User has captured items.

### When

User opens Inbox.

### Then

Captured items are displayed.

---

## E2E-INBOX-002 — Process Inbox Item

### Given

An unprocessed capture exists.

### When

User asks AI to organize it.

### Then

The system presents the interpreted result.

---

## E2E-INBOX-003 — Convert Capture to Task

### Given

Inbox contains:

```text
"Send proposal to Budi tomorrow"
```

### When

User chooses to convert the capture into a task.

### Then

A corresponding task is created.

---

## E2E-INBOX-004 — Delete Inbox Item

### Given

An inbox item exists.

### When

User deletes it.

### Then

The item disappears from Inbox.

---

# 16. Search

## E2E-SEARCH-001 — Search Task

### Given

A task named:

```text
Prepare portfolio
```

exists.

### When

User searches:

```text
portfolio
```

### Then

The task appears in the search results.

---

## E2E-SEARCH-002 — Search Note

### Given

A note contains:

```text
Client portfolio meeting
```

### When

User searches:

```text
portfolio
```

### Then

The note appears in the search results.

---

## E2E-SEARCH-003 — Search No Results

### Given

No matching content exists.

### When

User performs a search.

### Then

The application displays an appropriate empty state.

---

## E2E-SEARCH-004 — Natural Language Search

### Given

The user has multiple notes.

### When

User searches:

```text
notes about project X from last month
```

### Then

The system returns relevant information according to the supported search capabilities.

---

# 17. Persistence

## E2E-PERSIST-001 — Task Persists After Relaunch

### Given

User creates a task.

### When

User closes and relaunches the app.

### Then

The task remains available.

---

## E2E-PERSIST-002 — Note Persists After Relaunch

### Given

User creates a note.

### When

User relaunches the app.

### Then

The note remains available.

---

## E2E-PERSIST-003 — Completed State Persists

### Given

User completes a task.

### When

User relaunches the app.

### Then

The task remains completed.

---

# 18. Offline Mode

## E2E-OFFLINE-001 — View Data Offline

### Given

User previously loaded data successfully.

### When

Network connectivity becomes unavailable.

### Then

Previously available data remains accessible.

---

## E2E-OFFLINE-002 — Create Task Offline

### Given

The user is offline.

### When

User creates a task.

### Then

The task appears immediately in the application.

The application indicates that synchronization is pending if necessary.

---

## E2E-OFFLINE-003 — Sync After Reconnection

### Given

User created a task while offline.

### When

Network connectivity is restored.

### Then

The task is synchronized.

The task remains available after a subsequent relaunch.

---

## E2E-OFFLINE-004 — Edit Offline

### Given

An existing task is available locally.

### When

User edits it while offline.

### Then

The updated value is displayed locally.

After reconnection, the change is synchronized.

---

# 19. Notifications

## E2E-NOTIFICATION-001 — Notification Permission

### Given

Notification permission has not been granted.

### When

The application requires notification permission.

### Then

The user is informed why notifications are useful before permission is requested.

---

## E2E-NOTIFICATION-002 — Reminder Notification

### Given

A reminder exists for a known test time.

### When

The reminder time is reached.

### Then

A notification is delivered.

---

## E2E-NOTIFICATION-003 — Open Reminder From Notification

### Given

A reminder notification is displayed.

### When

User taps the notification.

### Then

The application opens the corresponding reminder/task.

---

## E2E-NOTIFICATION-004 — Notification Disabled

### Given

User denies notification permission.

### When

A reminder becomes due.

### Then

The application does not crash.

The reminder remains accessible inside the application.

---

# 20. Deep Linking

## E2E-DEEPLINK-001 — Open Task Deep Link

### Given

A valid task exists.

### When

The user opens a supported task deep link.

### Then

The application opens the corresponding task detail.

---

## E2E-DEEPLINK-002 — Invalid Deep Link

### Given

The deep link references a non-existent resource.

### When

The link is opened.

### Then

The application handles the error gracefully.

The application does not crash.

---

# 21. Telegram Integration

## E2E-TELEGRAM-001 — Connect Telegram

### Given

User has a valid Telegram account.

### When

User connects Telegram through the application.

### Then

The integration is shown as connected.

---

## E2E-TELEGRAM-002 — Disconnect Telegram

### Given

Telegram is connected.

### When

User disconnects the integration.

### Then

Telegram is shown as disconnected.

Future messages from the disconnected integration are no longer processed as authenticated user commands.

---

## E2E-TELEGRAM-003 — Create Task Through Telegram

### Given

Telegram integration is connected.

### When

User sends:

```text
Remind me tomorrow at 10 AM to call Budi.
```

### Then

The assistant processes the message.

A corresponding reminder/task is created or presented for confirmation.

---

## E2E-TELEGRAM-004 — Telegram Assistant Response

### Given

Telegram integration is connected.

### When

User sends a supported command.

### Then

The assistant responds through Telegram.

---

## E2E-TELEGRAM-005 — Telegram Task Appears in iOS

### Given

A task was created through Telegram.

### When

User opens the iOS application.

### Then

The task appears in the user's task list.

---

## E2E-TELEGRAM-006 — iOS Task Appears in Telegram Context

### Given

The integration supports synchronized assistant context.

### When

User creates a task through iOS.

### Then

The task can be referenced by the assistant through Telegram.

---

## E2E-TELEGRAM-007 — Unauthorized Telegram Message

### Given

A Telegram message is received from an account that is not connected to the user's assistant.

### When

The message attempts to execute a command.

### Then

The system does not modify the user's data.

---

# 22. Settings

## E2E-SETTINGS-001 — Open Settings

### Given

User is authenticated.

### When

User opens Settings.

### Then

Settings are displayed.

---

## E2E-SETTINGS-002 — Change Appearance

### Given

User is in Settings.

### When

User changes appearance preference.

### Then

The application applies the selected appearance.

---

## E2E-SETTINGS-003 — Integration Status

### Given

Telegram is connected.

### When

User opens Settings.

### Then

Telegram is shown as connected.

---

# 23. Permission Handling

## E2E-PERMISSION-001 — Camera Permission Denied

### Given

Camera permission is denied.

### When

User attempts to capture an image.

### Then

The application explains that camera access is unavailable.

The application does not crash.

---

## E2E-PERMISSION-002 — Photo Permission Denied

### Given

Photo permission is denied.

### When

User attempts to select a photo.

### Then

The application handles the denial gracefully.

---

## E2E-PERMISSION-003 — Microphone Permission Denied

### Given

Microphone permission is denied.

### When

User attempts voice capture.

### Then

The application informs the user that microphone access is required.

---

# 24. Loading & Error States

## E2E-ERROR-001 — Network Failure

### Given

Network connectivity is unavailable.

### When

User performs an operation requiring network access.

### Then

A meaningful error state is displayed.

The application remains usable.

---

## E2E-ERROR-002 — Server Error

### Given

The backend returns an unexpected server error.

### When

User performs a network operation.

### Then

The application displays an appropriate error state.

---

## E2E-ERROR-003 — Retry Failed Operation

### Given

A network operation failed.

### When

The user chooses Retry.

### Then

The application attempts the operation again.

---

## E2E-ERROR-004 — Empty State

### Given

A list contains no items.

### When

User opens the list.

### Then

The application displays an intentional empty state with an appropriate action.

---

# 25. Data Integrity

## E2E-DATA-001 — No Duplicate Task After Retry

### Given

User creates a task.

### When

The request experiences a retryable network condition.

### Then

The user must not end up with unintended duplicate tasks.

---

## E2E-DATA-002 — Task Update Consistency

### Given

A task is updated.

### When

User leaves and returns to the task.

### Then

The latest intended value is displayed.

---

## E2E-DATA-003 — Delete Consistency

### Given

A task is deleted.

### When

User searches for the task.

### Then

The deleted task does not appear as an active item.

---

# 26. AI Data Integrity

## E2E-AI-DATA-001 — AI Cannot Create Unknown Date

### Given

User says:

```text
Remind me sometime next week.
```

### When

The system cannot determine a specific date.

### Then

The system must not silently select a date without user confirmation.

---

## E2E-AI-DATA-002 — AI Cannot Invent Task

### Given

The user has no task matching:

```text
Prepare tax report
```

### When

The user asks the assistant about it.

### Then

The assistant does not claim that such a task exists.

---

## E2E-AI-DATA-003 — AI Mutation Requires Valid Structured Data

### Given

AI produces incomplete information.

### When

The system attempts to create a task.

### Then

The system must either:

* request missing information
* ask for confirmation
* reject the operation

It must not persist malformed data.

---

# 27. Cross-Feature Scenarios

These scenarios are especially important because they validate that features work together.

---

## E2E-FLOW-001 — Capture → AI → Task

### Given

User is authenticated.

### When

User captures:

```text
Tomorrow at 10 AM I need to send the proposal to Budi.
```

### Then

The system identifies the input as a task.

The resulting task contains:

```text
Send proposal to Budi
Tomorrow
10:00 AM
```

The task appears in the task list.

---

## E2E-FLOW-002 — Capture → AI → Reminder → Notification

### Given

User is authenticated.

### When

User says:

```text
Remind me at the test reminder time to call Budi.
```

### Then

A reminder is created.

At the reminder time:

A notification appears.

Tapping the notification opens the relevant item.

---

## E2E-FLOW-003 — Note → AI → Action Items

### Given

User creates a meeting note containing multiple action items.

### When

User asks AI to extract action items.

### Then

The application displays the extracted actions.

User can convert an extracted action into a task.

The task appears in the task list.

---

## E2E-FLOW-004 — Assistant → Task → Home

### Given

User is in Assistant.

### When

User says:

```text
Create a task to update my portfolio tomorrow.
```

### Then

The task is created.

User navigates to Home.

The task appears in the appropriate section.

---

## E2E-FLOW-005 — Telegram → Backend → iOS

### Given

Telegram integration is connected.

### When

User sends:

```text
Tomorrow at 10 AM remind me to send the proposal.
```

### Then

The assistant processes the request.

The reminder is created.

User opens iOS.

The reminder appears.

---

## E2E-FLOW-006 — iOS → Backend → Telegram

### Given

Telegram integration is connected.

### When

User creates a task in iOS.

### Then

The assistant's shared context is updated.

The task can be referenced through the connected assistant channel.

---

## E2E-FLOW-007 — Offline → Reconnect → Sync

### Given

User has previously synchronized data.

### When

User loses network connectivity.

User creates:

```text
Update portfolio
```

### Then

The task appears locally.

When connectivity returns:

The task synchronizes.

After relaunch:

The task remains available.

---

# 28. Security-Oriented E2E Tests

## E2E-SEC-001 — Protected Data Requires Authentication

### Given

User is logged out.

### When

User attempts to access protected application content.

### Then

Protected content is not accessible.

---

## E2E-SEC-002 — User Cannot Access Another User's Data

### Given

Two independent user accounts exist.

### When

User A accesses the application.

### Then

User A can only see User A's tasks, notes, reminders, and conversations.

---

## E2E-SEC-003 — Logout Removes Access

### Given

User has private data.

### When

User logs out.

### Then

Private application content cannot be accessed until authentication is restored.

---

# 29. Accessibility E2E

## E2E-ACCESS-001 — Dynamic Type

### Given

The system text size is increased.

### When

User navigates through the main application.

### Then

Important content remains readable.

Critical controls remain usable.

---

## E2E-ACCESS-002 — VoiceOver Navigation

### Given

VoiceOver is enabled.

### When

User navigates Home and Task Detail.

### Then

Interactive elements expose meaningful accessibility labels.

---

# 30. Critical User Journeys

The following journeys are considered **P0**.

## P0-001

```text
Register
 ↓
Login
 ↓
Home
```

## P0-002

```text
Quick Capture
 ↓
AI
 ↓
Task
 ↓
Home
```

## P0-003

```text
Natural Language
 ↓
Reminder
 ↓
Notification
 ↓
Task Detail
```

## P0-004

```text
Assistant
 ↓
Create Task
 ↓
Task List
```

## P0-005

```text
Telegram
 ↓
Assistant
 ↓
Task
 ↓
iOS
```

## P0-006

```text
Offline
 ↓
Create Task
 ↓
Reconnect
 ↓
Sync
```

---

# 31. Priority Classification

## P0 — Critical

Application cannot be considered functional without these.

```text
Authentication
Task creation
Task completion
Natural language task
Reminder
AI assistant
Persistence
Offline task creation
Sync
Notification
Telegram integration
```

## P1 — Important

```text
Notes
Search
AI summarization
Inbox
Deep linking
Error handling
Settings
```

## P2 — Enhancement

```text
Advanced search
Accessibility automation
Additional integrations
Advanced AI insights
```

---

# 32. MVP Exit Criteria

MVP tidak boleh dianggap selesai hanya karena aplikasi berhasil build.

MVP harus memenuhi:

```text
All P0 E2E tests PASS
```

dan:

```text
No P0 test may be skipped.
```

P1 tests boleh ditunda hanya jika secara eksplisit ditandai sebagai deferred scope.

---

# 33. Regression Rule

Setiap feature baru harus menjalankan:

```text
Feature E2E Tests
+
Affected P0 Tests
+
Full Regression Suite
```

Feature tidak dianggap selesai jika feature test PASS tetapi regression test gagal.

---

# 34. Test Modification Rule

E2E test hanya boleh diubah apabila:

1. SRS berubah secara resmi, atau
2. product behavior memang berubah secara sengaja.

Perubahan implementation:

```text
SwiftUI refactor
API refactor
Database migration
Architecture change
AI provider change
```

**bukan alasan untuk mengubah E2E contract.**

---

# 35. Traceability

Setiap E2E test harus memiliki mapping ke requirement SRS.

Contoh:

```text
FR-AI-001
    ↓
E2E-CAPTURE-002
E2E-FLOW-001
```

```text
FR-NOTIFICATION-001
    ↓
E2E-NOTIFICATION-002
E2E-FLOW-002
```

```text
FR-INTEGRATION-001
    ↓
E2E-TELEGRAM-001
E2E-TELEGRAM-003
E2E-FLOW-005
```

Tidak boleh ada requirement penting tanpa test coverage.

---

# 36. Authoritative Contract

Dokumen ini menjadi **behavioral contract** untuk seluruh proses development.

Urutan authority:

```text
SRS
 ↓
E2E Contract
 ↓
Constitution
 ↓
Feature Specs
 ↓
Implementation
```

Implementation harus memenuhi:

```text
SRS
AND
E2E Contract
AND
Constitution
AND
Feature Specs
```

Jika implementation bertentangan dengan E2E test, implementation dianggap gagal.

---

# 37. Definition of Done

Sebuah feature dianggap DONE apabila:

```text
[ ] Requirement memiliki specification
[ ] Specification tidak melanggar constitution
[ ] Implementation selesai
[ ] Unit tests PASS
[ ] Integration tests PASS
[ ] Relevant E2E tests PASS
[ ] Regression tests PASS
[ ] Error states ditangani
[ ] Loading states ditangani
[ ] Empty states ditangani
[ ] Accessibility diperiksa
[ ] Security implications diperiksa
[ ] Tidak ada known P0 regression
```

---

# 38. Final Contract

Personal AI Assistant harus memungkinkan user melakukan hal berikut tanpa mengetahui bagaimana sistem bekerja:

```text
"Hey, remind me tomorrow at 10
to call Budi."

        ↓

Assistant understands intent

        ↓

Reminder created

        ↓

Notification arrives

        ↓

User taps notification

        ↓

Relevant item opens
```

Dan:

```text
Telegram

"Remind me tomorrow to send
the proposal."

        ↓

Assistant

        ↓

Reminder

        ↓

iOS

        ↓

Home
```

Dan:

```text
No Internet

        ↓

Create Task

        ↓

Task immediately visible

        ↓

Internet returns

        ↓

Task synchronized

        ↓

App relaunch

        ↓

Task still exists
```

**Jika seluruh behavioral contract di atas terpenuhi, implementation bebas memilih teknologi dan struktur internal selama tidak melanggar SRS, Constitution, dan Specification.**

