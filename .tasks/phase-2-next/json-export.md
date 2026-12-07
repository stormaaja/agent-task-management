---
id: json-export
title: Decide the tasks.json export
status: done
priority: 2
tags: [design]
deps: []
created: 2026-12-07T08:10:32Z
updated: 2026-12-07T09:27:25Z
---

## Context

`docs/design.md` §12 asks whether `atm` should ship a generated `tasks.json` so tools without an
MCP client can read the backlog. `--json` already prints one task or one list; what is missing is
a whole-store export that a script can consume in one read.

## Acceptance

- [x] `docs/design.md` §12 records the decision: ship it, or drop it with the reason.
- [x] If it ships: an export command writes every task (and group?) as one JSON document,
      deterministic order, stable field names, tested through `cli.Run` in a temp dir. *(It does
      not ship.)*
- [x] `docs/usage.md` documents the command and the document shape. *(Documents the absence and
      the two calls that replace it.)*
- [x] If it does not ship: the design says what to use instead, and no half-built flag stays
      behind.

## Notes

Dropped. A generated copy inside the repository is stale state with a freshness check of its
own, which is the problem the managed blocks already solve for indexes; the files are the
system. `atm list --json --full` plus `atm group list --json` read the same data in two calls,
and a tool that wants nothing from the binary can read the Markdown. Recorded in
`docs/design.md` §12 and `docs/usage.md` §7.

Committed in c5a3a96.
