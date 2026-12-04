---
id: group-commands
title: Group commands — new, list, show
status: todo
priority: 2
tags: [cli, store]
deps: [store-layout]
created: 2026-12-04T13:05:00Z
updated: 2026-12-04T13:05:00Z
---

## Context

Groups are created far less often than tasks, but they carry the spec, so their creation writes a
usable index skeleton rather than an empty file.

## Acceptance

- [ ] `group new NAME --kind K` creates `NAME/index.md` with frontmatter, an H1 from `--title`
      (or the name), and both managed blocks.
- [ ] `--parent G` nests under an existing group; `--order N` sets the sort key; a taken name is
      an error.
- [ ] The new group appears in its parent's `atm:groups` block, and the parent index is
      refreshed.
- [ ] `group list` prints group, kind, status, tasks and done, sorted by `order` then name.
- [ ] `group show` prints the index file.
- [ ] `--json` prints the group object with its path.
- [ ] Tests cover creation at the root and nested, a duplicate name, and an unknown parent.
