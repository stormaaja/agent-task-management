---
id: next-tag-narrows-the-review-hints
title: next --tag narrows the review hints
status: done
priority: 3
tags: [bug, cli]
deps: []
created: 2026-12-07T13:17:47Z
updated: 2026-12-07T16:54:47Z
---

## Context

`next --tag t` narrows the ready tasks, but `printHints` ignores the tag: a review task without
`t` still gets its hint. `--group` narrows hints; `--tag` does not. Either rule is defensible,
but [usage §5.2](../docs/usage.md) documents only the `--group` half, so the command's own two
filters disagree and the reference says nothing about it.

## Acceptance

- [x] `next --tag t` hints only the review tasks carrying `t`; `--group` and `--tag` combine.
- [x] A test states it, and `docs/usage.md` says which filter narrows hints and which does not.
- [x] Group hints (a group with no open tasks) are unchanged: a group is not a tag, and its
      hint is about the group, not about any task in it.

## Notes

**The store, not the CLI, owns the rule.** `store.Hints(Query)` now narrows its task hints by
`Query.Tags` and leaves the group hints alone, so both surfaces inherit one rule. `printHints`
passes the very `Query` it hands `Next`, instead of rebuilding one from `groupDir`/`byGroup`:
a filter added to `next` cannot now reach the ready list and silently miss the hints, which is
how the bug got in.

**Why not reuse `Query.Matches`.** It also applies status and priority, and a hint is already a
review task — half a filter there would suggest the query narrows more than it does. A three-line
`matchesTags` carries exactly the tag half; only the group and tag filters are documented as
narrowing hints, and that stays true.

**The follow-up is a task, not a patch here.** `tasks_hints` still takes `group?` only; an agent
that calls `tasks_next` with `tags` and then `tasks_hints` gets hints the CLI narrowed away.
Raised as `give-tasks-hints-a-tags-filter` (R12), since it changes an MCP tool's arguments and
that is not this task's diff.

**Done.** Reviewer sub-agent: `VERDICT: GREEN`; `make check` green. Commit `1800b5d`.
