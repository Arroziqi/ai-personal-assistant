# API Spec — AI

**Version:** 1.0
**Base:** `/api/v1`
**Auth:** Bearer token
**Provider:** Google Gemini (ADR-006)
**Key Rule (SRS 26, ADR-003):** AI API key `GEMINI_API_KEY` HANYA di backend. Client iOS/Web tidak pernah memegang key.

## Endpoints (SRS 14)

| Method | Path | Purpose |
| ------ | ---- | ------- |
| POST | `/ai/organize` | NL → structured data |
| POST | `/ai/summarize` | Ringkas note/dokumen |
| POST | `/ai/extract` | Extract entity/action |
| POST | `/ai/chat` | Contextual assistant |

## Mutation Safety (SRS 19, 20; Constitution 16)
AI endpoints return structured intent. Mutasi DB TIDAK dari LLM langsung —
backend validasi → use case → persist.

## POST /ai/organize
Request:
```json
{ "text": "Call Budi tomorrow at 10 AM" }
```
Respons 200:
```json
{
  "intent": "create_reminder",
  "confidence": 0.94,
  "items": [
    {
      "type": "reminder",
      "title": "Call Budi",
      "date": "2026-09-02",
      "time": "10:00"
    }
  ],
  "requiresConfirmation": false
}
```
`requiresConfirmation=true` saat low confidence / ambiguous → client minta konfirmasi (E2E-CAPTURE-004/005, AI-DATA-001).

## POST /ai/summarize
Request: `{ "sourceType": "note", "sourceId": "5", "content": "..." }`
Respons: `{ "summary": "...", "keyPoints": ["..."] }` (semantic, bukan exact wording).

## POST /ai/extract
Request: `{ "content": "...", "extract": ["tasks", "people", "dates", "actionItems"] }`
Respons:
```json
{
  "actionItems": ["Send proposal", "Update portfolio page"],
  "people": ["Budi"],
  "dates": ["2026-08-28"]
}
```

## POST /ai/chat
Request:
```json
{ "message": "What should I focus on today?", "conversationId": "10" }
```
Respons:
```json
{ "reply": "...", "referencedEntities": ["task:3", "note:5"] }
```
AI wajib berdasar data user nyata, tidak mengarang (Constitution 14, E2E-ASSISTANT-007).

## Errors
- 402/502 AI unavailable → error, data user utuh, tanpa output karangan (E2E-AI-ERROR-001).
- 422 invalid structured output.
- 401/403.
