---
kind: area
status: planned
order: 5
created: 2026-12-07T13:25:51Z
updated: 2026-12-08T07:34:52Z
---

# Backlog — deferred candidates

## Goal

Keep the v0 non-goals that were named but never decided as visible candidates, one decision task
each. A candidate is decided when `docs/design.md` says whether it is built, deferred behind a
named trigger, or rejected, with the reason.

## Scope

- a sync server
- an HTTP MCP transport

Packaging and release tooling started here and left with phase 4 when they were decided
(`docs/design.md` §13): the work to build them lives in `phase-4-release`.

## Out of scope

- building any of them inside this group: the tasks decide and spec, a phase builds
- anything already settled in `docs/design.md` §12 or §13

## Exit criteria

- [ ] each remaining candidate has a decision in `docs/design.md` with the reason, or is rejected
      there
- [ ] no candidate is left in the "named but undecided" state
- [ ] `make check` is green and `atm check` reports no findings

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| decide-an-http-mcp-transport | Decide an HTTP MCP transport | todo |
| decide-whether-a-sync-server-ever-exists | Decide whether a sync server ever exists | todo |
<!-- /atm:tasks -->

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
