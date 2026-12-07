---
id: json-export
title: Decide the tasks.json export
status: todo
priority: 2
tags: [design]
deps: []
created: 2026-12-07T08:10:32Z
updated: 2026-12-07T08:10:32Z
---

## Context

`docs/design.md` §12 asks whether `atm` should ship a generated `tasks.json` so tools without an
MCP client can read the backlog. `--json` already prints one task or one list; what is missing is
a whole-store export that a script can consume in one read.

## Acceptance

- [ ] `docs/design.md` §12 records the decision: ship it, or drop it with the reason.
- [ ] If it ships: an export command writes every task (and group?) as one JSON document,
      deterministic order, stable field names, tested through `cli.Run` in a temp dir.
- [ ] `docs/usage.md` documents the command and the document shape.
- [ ] If it does not ship: the design says what to use instead, and no half-built flag stays
      behind.
