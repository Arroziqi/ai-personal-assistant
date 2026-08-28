# Personal AI Assistant — Docs

Concrete documents (bukan brainstorming) untuk eksekusi proyek.

## Fondasi Suci (frozen, jangan diubah agent)
- `SRS.md` — WHAT & WHY
- `e2e/E2E-CONTRACT-v1.0.frozen.md` — OBSERVABLE BEHAVIOR (P0=100% gate)
- `CONSTITUTION.md` — HOW NOT TO MESS UP (rule agent)

## Eksekusi (docs concrete)
- `architecture/` — system.md, ios.md, backend.md
- `adr/` — ADR-001..005 (keputusan teknis)
- `specs/features/` — auth, home, task, reminder, note, inbox, ai-assistant, integration, search, settings
- `specs/api/` — auth, tasks, notes, ai, integrations, messages
- `specs/data/` — entities, persistence
- `e2e/` — test suite + frozen contract
- `implementation-plan.md` — urutan build 01..15
- `traceability.md` — FR → E2E → SPEC → impl
- `ci-cd.md` — pipeline + release gate

## Repo Layout Target (method section 16)
```text
personal-ai-assistant/
├── docs/          (mirror business/docs)
├── ios/
├── backend/
├── scripts/
├── .github/workflows/
└── README.md
```
