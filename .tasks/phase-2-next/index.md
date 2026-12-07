---
kind: phase
status: done
order: 2
created: 2026-12-07T08:10:17Z
updated: 2026-12-07T09:35:08Z
---

# Phase 2 — the open questions

## Goal

Decide and settle the three questions `docs/design.md` §12 deferred at v0, one task each. A
question is settled when the design says which way it went and, if it went "yes", the behaviour
exists with tests and the docs describe it.

## Scope

- `tasks.json` export for tools without MCP
- the sixth status question: is `review` its own status?
- group `owner` and `starts`/`ends` fields

## Out of scope

- a sync server, a database or an HTTP MCP transport (still v0 non-goals)
- release tooling and packaging

## Exit criteria

- [x] each deferred question is decided in `docs/design.md` §12 with the reason recorded
- [x] anything answered "yes" exists in the store, the CLI and the MCP tools, or is captured as
      a task rather than half-built
- [x] `make check` is green and `atm check` reports no findings on this repository

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| group-owner-dates | Decide group owner and dates | done |
| json-export | Decide the tasks.json export | done |
| phase-2-next-exit-review | Exit review — phase-2-next | done |
| review-status | Decide whether review is a sixth status | done |
<!-- /atm:tasks -->

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
