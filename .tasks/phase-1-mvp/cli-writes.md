---
id: cli-writes
title: CLI writes — new, update, move, rm
status: todo
priority: 1
tags: [cli, store]
deps: [cli-reads, index-refresh, line-endings]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T17:05:00Z
---

## Context

The mutating commands. They share one write path: mutate the model, write the file atomically,
refresh the indexes that were touched, print the new state.

## Acceptance

- [ ] `new` derives the id from the title, accepts `--id`, and fails with a `<group>-<slug>`
      suggestion when the id is taken; `--body -` reads stdin.
- [ ] A new task defaults to `status: todo`, `priority: 2`, empty tags and deps, and the injected
      clock for both timestamps.
- [ ] `update` changes only the fields named on the command line; `updated` always moves.
- [ ] `move` renames the file with the same id and refreshes both groups.
- [ ] `rm` refuses while another task depends on it, unless `--force`.
- [ ] Every mutating command refreshes the managed blocks of the indexes it touched.
- [ ] Failures leave the store unchanged: a duplicate id, an unknown group, an unknown
      dependency and a refused `rm` write nothing.
- [ ] The new state is printed (or emitted with `--json`), matching the read commands.
- [ ] Tests cover each command, the refusal paths, and a write into a group with no index
      block yet.
