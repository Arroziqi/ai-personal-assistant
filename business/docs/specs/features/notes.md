# Feature Spec — Notes

**Feature:** Notes
**Status:** Authoritative

## Requirement IDs
FR-NOTE-001 .. FR-NOTE-00X

## E2E Contract
E2E-NOTE-001 (create), -002 (edit), -003 (delete), -004 (AI generate title).
E2E-AI-001 (summarize), E2E-AI-002 (extract action items), E2E-AI-003 (extract date),
E2E-AI-004 (extract person).
E2E-PERSIST-002 (persist), E2E-FLOW-003 (note → AI → action items → task).
E2E-SEARCH-002 (search note).

## Source of Truth
SRS 7.8, 7.9, 15.

## Goal
User membuat & mengelola notes; AI membantu: summarize, generate title, extract tasks/people/dates.

## Behavior Contract
- Create note (title + content) → saved.
- Edit content → update tampil.
- Delete → hilang dari list.
- AI generate title dari content tanpa title.
- AI summarize note → ringkasan mewakili konten asli (semantic, bukan exact wording).
- Extract action items → item seperti { Send proposal, Update portfolio page, Follow up invoice }.
- Extract date / person → entity relevan diidentifikasi.
- Persist setelah relaunch.
- Flow: note → extract action items → convert action jadi task → muncul di task list.

## AI Contract
- Semantic validation (bukan exact wording) — E2E-PRINCIPLE-004.
- TIDAK mengarang fakta (Constitution 14).
- Structured output saat menghasilkan entity (person/date/action).

## Acceptance Criteria
- Semua E2E-NOTE-* & E2E-AI-* note-related lulus.
- Flow-003 lulus.
