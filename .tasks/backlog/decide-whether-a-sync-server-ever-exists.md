---
id: decide-whether-a-sync-server-ever-exists
title: Decide whether a sync server ever exists
status: todo
priority: 3
tags: [design]
deps: []
created: 2026-12-07T13:26:41Z
updated: 2026-12-07T13:26:41Z
---

## Context

`docs/design.md` §1 and §10 make it explicit: no daemon, no database, no sync; git is the
database, and a merge conflict on a managed block is resolved by running `atm index`. A sync
server would exist to fix something that has never been demonstrated — concurrent writers on
different clones, or one store across machines — and the honest alternative today is a git
remote plus `atm index` after a conflict.

## Acceptance

- [ ] The decision lands in `docs/design.md`: build, defer behind a named trigger, or reject,
      with the reason.
- [ ] The failure it would fix is named concretely (how many writers, which files conflict, what
      git cannot do today), not assumed.
- [ ] If it is built: a protocol sketch — who owns the merge, what happens to a managed block,
      what a client does while offline — and a task list for a phase.
- [ ] If it is deferred or rejected: the trigger that would reopen it (for example concurrent
      writers without a reachable git remote) and what to use until then are written down.
