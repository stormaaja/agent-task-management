---
id: store-layout
title: Store resolution, group indexes and loading
status: done
priority: 1
tags: [store]
deps: [task-format]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T16:21:19Z
---

## Context

The store loads `.tasks/` into groups and tasks, resolves the directory from a working directory
and an environment, and parses group indexes without disturbing their prose.

## Acceptance

- [x] Resolution order: `--dir`, `ATM_DIR`, nearest `.tasks` upwards to the git root, `.tasks` at
      the git root, `.tasks` in the current directory; tested from nested directories and
      outside a repository.
- [x] `Init` creates `.tasks/index.md` with `kind: project` and a project H1; a second `Init`
      is an error, not a silent overwrite.
- [x] Loading walks `.tasks/` recursively: every directory with `index.md` is a group, every
      other `*.md` is a task; the group of a task is its directory path.
- [x] A group index parses `kind`, `status`, `order`, `created`, `updated`; its title is the
      single H1, falling back to the directory name.
- [x] Index prose and managed blocks are preserved byte-for-byte on load.
- [x] A malformed task or index produces a finding with its path, not a panic, and the rest of
      the store still loads.

## Notes

Commit: `12dae58` (implementation), reviewed green before the commit.

- The group index body is everything after the closing `---`, byte for byte; `Render` emits the
  known fields in documented order, then unknown ones, so prose and managed blocks survive a
  load-edit-render round trip. A hand-written `order: 0` disappears on rewrite, because the
  canonical form omits a default.
- Group ties sort by directory name, then by path, per usage §4.2; tasks sort by id.
- Nothing under `.tasks/` is filtered: hidden directories load like any other. A directory
  without `index.md` is not a group here; that is a `check` finding. Only regular `*.md` files
  are read, so a symlinked task is ignored (tested).
- The project root is a `Group` with empty `Name` and `Dir`.
- Forward risk: `splitFrontmatter` requires a leading `"---\n"`, so a CRLF task or index fails
  to parse and lands as a finding. `index-refresh` needs an index with CRLF line endings to
  load before it can refresh it.
- `Resolve` walks up to the filesystem root when there is no git root, so the two "outside a
  repository" tests skip when the temp directory happens to live inside a checkout.
- Writes go through a temp file in the same directory, `Sync` and `Rename`, keeping an existing
  file's permissions (design §9).
