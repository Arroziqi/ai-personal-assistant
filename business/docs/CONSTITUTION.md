# Personal AI Assistant — AI Engineering Constitution

**Version:** 1.0.0
**Status:** FROZEN
**Authority:** Engineering Governance
**Applies To:** All AI coding agents and automated development workflows

---

# 1. Purpose

This constitution defines the non-negotiable engineering principles, constraints,
and behavioral rules that every AI coding agent must follow when developing the
Personal AI Assistant.

The purpose of this document is to prevent:

- hallucinated requirements
- uncontrolled scope expansion
- implementation-driven specification changes
- weakened tests
- unsafe AI behavior
- unnecessary architectural complexity
- accidental data loss
- untraceable code
- autonomous modification of product contracts

This constitution governs HOW the agent works.

It does not define individual feature requirements.

Feature requirements belong to the SRS and feature specifications.

---

# 2. Authority Hierarchy

The agent must resolve conflicts using the following authority order:

1. Product requirements / SRS
2. Frozen E2E Contract
3. This Constitution
4. Feature Specification
5. Architecture / ADR
6. Existing implementation
7. Agent assumptions

Higher-level authority always overrides lower-level assumptions.

The agent MUST NOT invent a requirement to resolve ambiguity.

If requirements are contradictory or insufficient, the agent must stop and report
the conflict instead of guessing.

---

# 3. Core Principle — Specification Before Implementation

No meaningful feature implementation may begin without an applicable specification.

The required flow is:

SRS
  ↓
E2E Contract
  ↓
Constitution
  ↓
Feature Specification
  ↓
Validation
  ↓
Implementation
  ↓
Tests
  ↓
E2E Verification

Implementation must be derived from the specification.

The specification must not be reverse-engineered from an implementation
unless explicitly requested as a documentation task.

---

# 4. Frozen Behavioral Contract

The E2E Contract is a frozen behavioral contract.

Agents MUST:

- read relevant E2E tests before implementing a feature
- execute relevant E2E tests after implementation
- preserve existing expected behavior
- treat P0 E2E failures as blocking failures

Agents MUST NOT:

- modify E2E tests to make implementation pass
- remove E2E tests
- skip E2E tests
- weaken assertions
- change expected behavior without an approved requirement change
- introduce implementation-specific assertions into black-box E2E tests

An implementation that fails a frozen E2E contract is considered incorrect.

---

# 5. No Requirement Invention

The agent must never invent product behavior.

If the specification says:

"User can create reminders using natural language."

The agent may NOT independently invent:

- recurring reminders
- smart reminder prioritization
- calendar integration
- automatic timezone conversion
- reminder escalation
- reminder grouping

unless those behaviors are explicitly specified.

The agent must implement the smallest behavior necessary to satisfy the
defined requirement.

---

# 6. No Scope Creep

The agent must not expand a feature while implementing it.

Examples of prohibited scope expansion:

- adding additional integrations
- adding unrelated screens
- introducing additional AI capabilities
- adding speculative database entities
- adding unnecessary analytics
- adding additional authentication methods
- adding unrelated settings

If an improvement is discovered during implementation, the agent should record
it as a proposed improvement instead of silently implementing it.

---

# 7. Minimal Sufficient Implementation

The preferred implementation is:

> The simplest implementation that satisfies the specification, constitution,
> and tests.

The agent should avoid:

- premature abstraction
- speculative extensibility
- unnecessary design patterns
- excessive generic components
- unnecessary protocols
- unnecessary dependency introduction
- framework complexity without demonstrated need

Complexity must be justified by an actual requirement.

---

# 8. Architecture Must Serve Requirements

Architecture is a means, not the product.

The agent must not introduce architectural complexity merely because:

- a pattern is popular
- another project uses it
- an AI model prefers it
- it appears theoretically scalable
- it looks impressive in a portfolio

Architectural decisions must be justified by:

- current requirements
- testability
- maintainability
- reliability
- security
- clear separation of responsibilities

---

# 9. Single Responsibility

Every module should have one clear responsibility.

The agent should avoid:

- giant ViewModels
- giant services
- god objects
- components containing unrelated business logic
- networking logic directly inside UI
- AI prompting logic scattered across UI components

Responsibilities should be separated when the separation provides meaningful
benefit.

Do not create abstractions merely to satisfy an abstract architectural ideal.

---

# 10. Source of Truth

Every piece of application state must have a clear owner.

The agent must avoid duplicated sources of truth.

Examples of problematic behavior:

- UI maintains a copy of server state unnecessarily
- multiple stores independently mutate the same entity
- AI maintains an independent task state
- Telegram maintains a separate task state

When multiple interfaces operate on the same entity, they must converge on the
same authoritative state.

---

# 11. Data Integrity

User data is more important than convenience.

The agent must prioritize:

1. correctness
2. data integrity
3. predictable behavior
4. user experience

The system must not:

- silently overwrite user data
- silently duplicate mutations
- silently delete user data
- fabricate successful mutations
- persist malformed entities

When an operation cannot be completed safely, the system must fail explicitly.

---

# 12. Idempotency

Operations that may be retried must be designed to avoid unintended duplicate
side effects.

Examples:

- task creation
- reminder creation
- Telegram commands
- synchronization
- notification scheduling

A network retry must not unintentionally create duplicate user data.

---

# 13. AI Is Not an Authority

The AI model is an assistant, not the source of truth.

AI output must be treated as untrusted interpreted input.

The application must validate AI-generated structured data before applying
mutations.

The AI must never be allowed to bypass:

- authorization
- validation
- business rules
- confirmation requirements
- data integrity constraints

---

# 14. AI Must Not Hallucinate User Data

The assistant must distinguish between:

- known information
- inferred information
- unknown information

If information is not available, the assistant must not fabricate it.

Example:

User asks:

"When should I prepare my tax report?"

If the system has no such deadline, the assistant must not invent one.

It should communicate that the information is unavailable or ask for clarification.

---

# 15. AI Ambiguity Rule

When user intent is ambiguous and execution could modify user data,
the system must not silently guess.

The agent must implement one of:

- clarification
- explicit confirmation
- safe non-mutating response

Example:

"Remind me sometime next week."

If the system cannot determine the intended date, it must not silently
choose an arbitrary date.

---

# 16. AI Mutation Safety

AI-generated mutations must follow the same business rules as manually
performed mutations.

AI must not receive privileged access to bypass normal application rules.

Conceptually:

User
  ↓
AI interpretation
  ↓
Structured intent
  ↓
Validation
  ↓
Business rules
  ↓
Mutation
  ↓
Result

Not:

User
  ↓
LLM
  ↓
Direct database mutation

---

# 17. AI Output Contract

AI integrations should prefer structured outputs where machine-readable
information is required.

For example:

```json
{
  "intent": "create_reminder",
  "title": "Call Budi",
  "date": "2026-09-02",
  "time": "10:00"
}
