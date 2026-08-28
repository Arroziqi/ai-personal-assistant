# Data Spec — Entities

**Version:** 1.0
**Source of Truth:** SRS 15, 16, 17, 18

## Core Entities (SRS 15)
```text
User, Task, Note, Reminder, Event, InboxItem,
Conversation, Message, Integration, Attachment,
Project, Person, AIInteraction
```

## Relationships (SRS 15)
```text
User
 ├── Tasks
 ├── Notes
 ├── Reminders
 ├── Events
 ├── InboxItems
 ├── Conversations
 ├── Integrations
 └── Projects
```

## User
```text
id, name, email, passwordHash, createdAt, updatedAt
```
Password TIDAK plaintext. Token di Keychain client / server secure storage.

## Task (SRS 16)
```text
id, userId, title, description, status, priority,
dueDate, dueTime, projectId, createdAt, updatedAt, completedAt
```
status: todo | inProgress | completed | cancelled
priority: low | medium | high | urgent

## Note
```text
id, userId, title, content (rich plain), createdAt, updatedAt
```

## Reminder (SRS 7.7)
```text
id, userId, title, remindAt (datetime), taskId? , createdAt, updatedAt
```

## Event (future-ready, SRS 7.23)
```text
id, userId, title, startAt, endAt, taskId?, createdAt, updatedAt
```

## InboxItem (SRS 17)
```text
id, userId, source, content, contentType,
processingStatus, aiResult, createdAt, processedAt
```
source: ios | telegram | whatsapp | email | camera | voice | document | url.
processingStatus: unprocessed | processed.

## Integration (SRS 18)
```text
id, userId, provider, externalAccountId,
status, accessTokenReference, createdAt, updatedAt
```
Credential TIDAK di tabel normal. `accessTokenReference` menunjuk secure storage.

## Conversation / Message
```text
Conversation: id, userId, createdAt, updatedAt
Message: id, conversationId, role, text, createdAt
```

## Attachment
```text
id, userId, parentType, parentId, storageRef, mimeType, createdAt
```

## AIInteraction (SRS 32 observability)
```text
id, userId, requestType, prompt, structuredResult, confidence, createdAt
```
Digunakan utk audit & observability AI request.

## Notes
- Semua entitas scoped oleh `userId` (authorization tiap data).
- Local SwiftData cermin subset server utk offline (SRS 21).
