---
id: index-refresh
title: Managed block rendering and refresh
status: done
priority: 2
tags: [store]
deps: [store-layout]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T16:58:20Z
---

## Context

The index tables are derived data. Rendering them is pure; refreshing them is the only place
that rewrites an index file, and it must leave the prose untouched.

[Managed blocks](../../docs/usage.md#6-managed-blocks).

## Acceptance

- [x] `atm:tasks` renders the group's tasks as `| id | title | status |`, sorted by file name.
- [x] `atm:groups` renders subdirectories as `| group | kind | status | tasks | done |`, sorted
      by `order` then name.
- [x] Refresh replaces the block body in place and preserves everything outside the markers.
- [x] A missing block is appended at the end of the file, with a `## Tasks` or `## Groups`
      heading when the file has none.
- [x] Rendering is idempotent: a second refresh produces an identical file.
- [x] No write happens when the rendered file equals the current one.
- [x] Writes are atomic (temp file + rename) and keep the file mode.
- [x] Tests cover a hand-written index with prose before and after the block, and an index with
      CRLF line endings.

## Notes

Commit: `71d8d40` (implementation), reviewed green before the commit.

- `RefreshIndex` splices the body into the bytes it read, so the frontmatter is never
  re-rendered: a hand-written index is not canonicalised by a refresh, and `updated` is not
  bumped. Bumping it would make "no write when nothing changed" and idempotency false, and a
  refresh changes no content the timestamp would describe.
- A block is only rendered when the group has something to list — tasks directly in it, or the
  groups below it — or the file already has that block. Otherwise `atm index` would grow an
  empty `## Tasks` table on a phase index and an empty `## Groups` table on the root. The rule is
  in usage §6.
- Marker lines are matched after `TrimSpace`, like the `## Exit criteria` heading, so a marker
  with trailing whitespace is refreshed in place instead of being treated as absent. A lone or
  duplicate marker is an error for both blocks, whether or not there is anything to render: a
  file that cannot be refreshed must be loud, not silently appended to.
- CRLF: `splitFrontmatter` and `parseFields` accept CRLF frontmatter now (the forward risk
  `store-layout` recorded), and refresh writes the block with the body's own ending. Forward
  risk: `Group.Render` still emits LF frontmatter, so a CRLF index that is re-rendered rather
  than refreshed ends up with LF frontmatter and a CRLF body. Refresh does not go through
  `Render`, so `atm index` is safe; a future in-place frontmatter edit should normalise or
  preserve the ending explicitly.
- Table cells escape `|` as `\|`, and a task is sorted by its file name, falling back to
  `<id>.md` for a task that was never written.
