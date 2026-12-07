---
kind: phase
status: planned
order: 3
created: 2026-12-07T13:17:24Z
updated: 2026-12-07T13:17:31Z
---

# Phase 3 — polish

## Goal

Close the gaps the phase-2 audit left: the CLI has next-step hints, the MCP tool has none; the
hints ignore a filter they sit next to; and the order behind them is only half pinned by tests.

## Scope

- `tasks_next` over MCP cannot say that a group waits for its exit review or that a task waits
  for a verdict
- `next` review hints ignore `--tag`
- coverage for `TasksInReview` ordering

## Out of scope

- release tooling, packaging, sync server, HTTP MCP transport (v0 non-goals)
- changing the review-status semantics phase 2 settled

## Exit criteria

- [ ] an agent reading `tasks_next` alone can tell that a group waits for its exit review or
      that a task waits for a verdict
- [ ] the CLI's hints and its filters agree, and `docs/usage.md` says which filter narrows what
- [ ] `TasksInReview` order is pinned by a test that fails without the priority comparison
- [ ] `make check` is green and `atm check` reports no findings

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| give-tasks-hints-a-tags-filter | Give tasks_hints a tags filter | todo |
| give-tasks-next-a-hints-channel | Give tasks_next a hints channel | done |
| next-tag-narrows-the-review-hints | next --tag narrows the review hints | done |
| pin-the-order-of-tasksinreview | Pin the order of TasksInReview | todo |
<!-- /atm:tasks -->

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
