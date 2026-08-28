# Feature Spec — AI Assistant

**Feature:** AI Assistant (conversational + AI processing)
**Status:** Authoritative

## Requirement IDs
FR-AI-001 .. FR-AI-00X

## E2E Contract
E2E-ASSISTANT-001 (open), -002 (basic question), -003 (about today's tasks),
-004 (about existing note), -005 (create task), -006 (create reminder),
-007 (does not invent).
E2E-AI-001..-004 (summary, action, date, person).
E2E-AI-ERROR-001 (AI unavailable), -002 (invalid interpretation).
E2E-AI-DATA-001..-003 (integrity).
E2E-FLOW-001 (capture→AI→task), -004 (assistant→task→home).
JOURNEY-002, -004, -005.

## Source of Truth
SRS 7.5, 7.6, 7.7, 7.9, 7.10, 7.11, 19, 20; Constitution 13, 14, 15, 16, 17.

## Goal
Asisten AI memahami data pribadi user, membantu capture/organize, menjawab
pertanyaan berbasis konteks, dan mengeksekusi aksi via structured intent —
tanpa mengarang data.

## Pipeline (SRS 7.5)
```text
Input → Preprocessing → AI Understanding → Intent Detection → Entity Extraction
→ Structured Data → Validation → Persistence
```
(Saat persist tidak langsung dari LLM — Constitution 16.)

## Structured Output Contract (SRS 19, Constitution 17)
Operasi yang memodifikasi state WAJIB output terstruktur:
```json
{
  "intent": "create_task",
  "confidence": 0.94,
  "task": { "title": "Send proposal", "dueDate": "2026-08-28", "dueTime": "10:00", "priority": "high" }
}
```

## Behavior Contract
- Open assistant → interface tampil.
- Basic question → jelaskan capability (semantic, bukan wording pasti).
- "What should I focus on today?" → refer ke task user nyata, TIDAK klaim task tak ada.
- Ask tentang note → info dari note user nyata.
- "Create task..." → proposisi/buat sesuai policy konfirmasi, muncul di task list.
- "Remind me..." → reminder dibuat / disajikan konfirmasi.
- "When should I prepare my tax report?" tanpa data → jawab tak punya info, TIDAK mengarang deadline.
- AI unavailable → error jelas, data user utuh, tak ada output karangan.
- Ambiguous input → clarification/confirmation, TIDAK eksekusi salah diam-diam.

## Mutation / Read (freeze section 11)
- Read (tanya tasks/notes) → tanpa konfirmasi.
- Mutation (create/delete/complete) → ikuti confirmation policy:
  - ambiguous → konfirmasi
  - clear → eksekusi

## Confidence Rule (freeze section 10)
- High confidence + clear → eksekusi.
- Low confidence / ambiguous → clarification.
- TIDAK pernah guess lalu mutate (Constitution 15).

## AI Data Integrity (E2E-AI-DATA)
- "sometime next week" -> jangan pilih tanggal tanpa konfirmasi.
- Tidak klaim task yang tidak ada.
- AI hasilkan data tidak lengkap → minta info / konfirmasi / tolak, JANGAN persist malformed.

## Context-Aware (SRS 7.11)
Retrieval dari task, note, reminder, event, project, people, recent activity.

## Acceptance Criteria
- Semua E2E-ASSISTANT-*, E2E-AI-*, E2E-AI-ERROR-*, E2E-AI-DATA-* lulus.
- Structured output valid sebelum mutasi.
