---
id: give-tasks-hints-a-tags-filter
title: Give tasks_hints a tags filter
status: done
priority: 3
tags: [bug, mcp]
deps: []
created: 2026-12-07T16:54:13Z
updated: 2026-12-07T18:55:27Z
---

## Context

`next-tag-narrows-the-review-hints` made `store.Hints` narrow the task hints by `Query.Tags` and
made `atm next` pass its `--tag` there. `tasks_hints` takes `group?` only, so an agent that calls
`tasks_next` with `tags` and then `tasks_hints` gets hints the CLI would have narrowed away. The
reference at [usage §8](../docs/usage.md) matches the code, so nothing is wrong — the tool is just
narrower than its CLI twin, which is the asymmetry this phase set out to remove.

## Acceptance

- [x] `tasks_hints` takes `tags?`, lowercased and trimmed like every other tag argument, and
      narrows the task hints the way `--tag` does; the group hints stay unfiltered by tags.
- [x] A test covers `tasks_hints` with `tags`, and the reference's `tasks_hints` row and paragraph
      name the argument.

## Findings

`nextHints` now decodes `tags` and hands `store.FilterTags`'s result to `Query.Tags`, the same
path `nextTasks` takes, so the normalisation cannot drift between the two tools.
`TestTasksHintsTags` covers an uppercased tag matching, a tag the task does not carry returning
nothing, the group hint surviving a tag filter, and an empty tag being refused.
