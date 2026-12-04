---
id: store-layout
title: Store resolution, group indexes and loading
status: todo
priority: 1
tags: [store]
deps: [task-format]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---

## Context

The store loads `.tasks/` into groups and tasks, resolves the directory from a working directory
and an environment, and parses group indexes without disturbing their prose.

## Acceptance

- [ ] Resolution order: `--dir`, `ATM_DIR`, nearest `.tasks` upwards to the git root, `.tasks` at
      the git root, `.tasks` in the current directory; tested from nested directories and
      outside a repository.
- [ ] `Init` creates `.tasks/index.md` with `kind: project` and a project H1; a second `Init`
      is an error, not a silent overwrite.
- [ ] Loading walks `.tasks/` recursively: every directory with `index.md` is a group, every
      other `*.md` is a task; the group of a task is its directory path.
- [ ] A group index parses `kind`, `status`, `order`, `created`, `updated`; its title is the
      single H1, falling back to the directory name.
- [ ] Index prose and managed blocks are preserved byte-for-byte on load.
- [ ] A malformed task or index produces a finding with its path, not a panic, and the rest of
      the store still loads.
