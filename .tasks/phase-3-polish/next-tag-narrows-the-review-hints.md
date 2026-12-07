---
id: next-tag-narrows-the-review-hints
title: next --tag narrows the review hints
status: todo
priority: 3
tags: [bug, cli]
deps: []
created: 2026-12-07T13:17:47Z
updated: 2026-12-07T13:17:47Z
---

## Context

`next --tag t` narrows the ready tasks, but `printHints` ignores the tag: a review task without
`t` still gets its hint. `--group` narrows hints; `--tag` does not. Either rule is defensible,
but [usage §5.2](../docs/usage.md) documents only the `--group` half, so the command's own two
filters disagree and the reference says nothing about it.

## Acceptance

- [ ] `next --tag t` hints only the review tasks carrying `t`; `--group` and `--tag` combine.
- [ ] A test states it, and `docs/usage.md` says which filter narrows hints and which does not.
- [ ] Group hints (a group with no open tasks) are unchanged: a group is not a tag, and its
      hint is about the group, not about any task in it.
