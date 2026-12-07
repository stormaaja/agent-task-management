---
kind: phase
status: planned
order: 2
created: 2026-12-07T08:10:17Z
updated: 2026-12-07T08:10:24Z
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

- [ ] each deferred question is decided in `docs/design.md` §12 with the reason recorded
- [ ] anything answered "yes" exists in the store, the CLI and the MCP tools, or is captured as
      a task rather than half-built
- [ ] `make check` is green and `atm check` reports no findings on this repository

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| group-owner-dates | Decide group owner and dates | todo |
| json-export | Decide the tasks.json export | todo |
| review-status | Decide whether review is a sixth status | todo |
<!-- /atm:tasks -->

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
