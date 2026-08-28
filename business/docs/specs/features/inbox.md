# Feature Spec — Inbox

**Feature:** Inbox
**Status:** Authoritative

## Requirement IDs
FR-INBOX-001 .. FR-INBOX-00X

## E2E Contract
E2E-INBOX-001 (view), -002 (process), -003 (convert to task), -004 (delete).
E2E-CAPTURE-001 (text capture).
JOURNEY-002.

## Source of Truth
SRS 6, 7.4, 8.3, 17.

## Goal
Inbox menampung semua capture (processed / unprocessed). User melihat hasil AI
processing dan bisa konversi jadi task.

## Behavior Contract
- Inbox menampilkan captured items.
- Unprocessed capture → user minta AI organize → diperlihatkan hasil interpretasi.
- Convert capture ke task → task dibuat.
- "Send proposal to Budi tomorrow" → task dibuat.
- Delete → hilang dari Inbox.

## Entity (SRS 17)
```text
InboxItem
---------
id, userId, source, content, contentType,
processingStatus, aiResult, createdAt, processedAt
```
source: ios, telegram, whatsapp, email, camera, voice, document, url.

## ProcessingStatus
unprocessed → processed (hasil AI divisualkan sebelum di-commit).

## AI Contract
Interpretasi divisualkan untuk review bila perlu (E2E-INBOX-002, E2E-CAPTURE-005).
Convert hanya via aksi user (E2E-INBOX-003).

## Acceptance Criteria
- Semua E2E-INBOX-* lulus.
- Capture text tetap tersimpan.
