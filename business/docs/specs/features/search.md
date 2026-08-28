# Feature Spec — Search

**Feature:** Search
**Status:** Authoritative

## Requirement IDs
FR-SEARCH-001 .. FR-SEARCH-00X

## E2E Contract
E2E-SEARCH-001 (task), -002 (note), -003 (no results), -004 (natural language search).

## Source of Truth
SRS 7.12, 7.13.

## Goal
User mencari task/note/reminder/conversation/document/people. Keyword + filter.
Versi future semantic search.

## Behavior Contract
- Search keyword cari task → muncul di hasil.
- Search keyword cari note → muncul.
- Tak ada hasil → empty state sesuai (tindakan disarankan).
- Natural language query (SRS 7.13):
  "notes about project X from last month" → { query=project X, dateRange=prev month, type=note }.
  Hasil sesuai capability yang didukung.

## Scope
MVP keyword search + filter tanggal/kategori/status. Semantic search = future (SRS 7.12).

## Acceptance Criteria
- Semua E2E-SEARCH-* lulus.
- Empty state tepat.
