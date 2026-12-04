---
id: index-refresh
title: Managed block rendering and refresh
status: doing
priority: 2
tags: [store]
deps: [store-layout]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T16:52:31Z
---

## Context

The index tables are derived data. Rendering them is pure; refreshing them is the only place
that rewrites an index file, and it must leave the prose untouched.

[Managed blocks](../../docs/usage.md#6-managed-blocks).

## Acceptance

- [ ] `atm:tasks` renders the group's tasks as `| id | title | status |`, sorted by file name.
- [ ] `atm:groups` renders subdirectories as `| group | kind | status | tasks | done |`, sorted
      by `order` then name.
- [ ] Refresh replaces the block body in place and preserves everything outside the markers.
- [ ] A missing block is appended at the end of the file, with a `## Tasks` or `## Groups`
      heading when the file has none.
- [ ] Rendering is idempotent: a second refresh produces an identical file.
- [ ] No write happens when the rendered file equals the current one.
- [ ] Writes are atomic (temp file + rename) and keep the file mode.
- [ ] Tests cover a hand-written index with prose before and after the block, and an index with
      CRLF line endings.
