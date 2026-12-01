# Implementation roadmap

The project is deliberately being built in vertical slices. Each milestone should leave the repository in a runnable, testable state.

## Phase 1 — Reliable Notion ingestion

**Goal:** fetch the selected Notion hierarchy without losing nested content.

- [ ] Add a Notion source adapter that can fetch a page's child blocks.
- [ ] Traverse blocks recursively whenever `has_children` is true.
- [ ] Traverse child-page blocks and preserve each page's title and ID.
- [ ] Handle pagination at every level.
- [ ] Add request context, timeouts, bounded retries for transient failures, and useful API error messages.
- [ ] Detect repeated block IDs / traversal cycles defensively.
- [ ] Unit-test pagination, nested blocks, empty pages, and API errors with `httptest`.

**Acceptance:** given a root page, the reader returns a complete page tree, including nested pages and blocks, with no network access required by unit tests.

## Phase 2 — Normalize and preview

**Goal:** make Notion-specific JSON independent of content-type logic.

- [ ] Map Notion blocks into the shared `content.Document` and `content.Block` model.
- [ ] Preserve useful structure: headings, paragraphs, code and language, lists, quotes, callouts, dividers, tables, and nested children.
- [ ] Keep source metadata (Notion page ID, URL, last-edited time) separate from rendered body content.
- [ ] Add a deterministic Markdown renderer for the normalized model.
- [ ] Write preview output under the configured output directory.
- [ ] Add golden-file tests for Markdown output.

**Acceptance:** a fixture containing representative Notion blocks renders to stable Markdown, and running preview twice produces identical files.

## Phase 3 — DSA coding-pattern profile

**Goal:** export coding patterns and exclude unrelated study notes.

- [ ] Add `internal/profiles/dsa` implementing the profile contract.
- [ ] Define explicit inclusion/exclusion rules using page structure, titles, and content signals.
- [ ] Preserve problem statement, pattern intuition, recognition signals, algorithm steps, Java implementation, complexity, variants, and edge cases when present.
- [ ] Exclude schedules, interview reminders, general career notes, and unrelated planning pages.
- [ ] Define predictable output paths and safe filename normalization.
- [ ] Add positive and negative fixtures for filtering.

**Acceptance:** a curated fixture set includes coding-pattern pages and rejects unrelated notes; filtering decisions are explainable in logs.

## Phase 4 — Safe GitHub publishing

**Goal:** publish only reviewed, changed Markdown files.

- [ ] Add a publisher interface implementation for GitHub.
- [ ] Compare generated content with the destination before writing.
- [ ] Skip unchanged files.
- [ ] Keep dry-run enabled by default and show a publish plan.
- [ ] Use least-privilege GitHub token permissions.
- [ ] Handle rate limits and API errors without silently dropping files.
- [ ] Never delete destination files automatically in the first release.

**Acceptance:** dry-run reports exact creates/updates; publish changes only files whose content differs.

## Phase 5 — Multiple content types

**Goal:** add new article types without modifying shared ingestion.

- [ ] Add an `engineering-article` profile and renderer conventions.
- [ ] Add a `system-design` profile for architecture notes and concept explanations.
- [ ] Add a `tutorial` profile for procedural learning material.
- [ ] Allow each profile to configure its source root, selection rules, metadata, and output directory.
- [ ] Add tests proving profiles do not accidentally include each other's content.

**Acceptance:** the same normalized Notion document tree can be processed by multiple profiles independently.

## Phase 6 — Operational polish

- [ ] Add structured logs and a concise sync summary.
- [ ] Add incremental sync using Notion `last_edited_time` or a persisted content hash manifest.
- [ ] Add GitHub Actions only after local preview and publishing are reliable.
- [ ] Document integration setup, permissions, troubleshooting, and recovery.
- [ ] Add end-to-end tests against mocked Notion and GitHub APIs.

## Engineering principles

1. Keep Notion API details inside the source adapter.
2. Keep article-type rules inside profiles.
3. Keep Markdown formatting inside renderers.
4. Keep destination-specific behavior inside publishers.
5. Prefer deterministic output and test fixtures over live API tests.
6. Make destructive operations opt-in; the initial publisher must not delete files.
7. Do not add concurrency until correctness, pagination, and idempotency are established.
