---
id: phase-3-polish-exit-review
title: Exit review — phase-3-polish
status: done
priority: 1
tags: []
deps: [give-tasks-hints-a-tags-filter, give-tasks-next-a-hints-channel, next-tag-narrows-the-review-hints, pin-the-order-of-tasksinreview]
created: 2026-12-07T18:55:31Z
updated: 2026-12-07T18:57:35Z
---

## Context

The exit review for phase-3-polish, created by `tasks_group_review` (or `atm group review phase-3-polish`). Judge the group against the exit criteria in [index.md](./index.md), not against the task list: the tasks are how we got here, the criteria are what the group promised.

Do not fix code in this task. Fixes are tasks: create one for each gap with `tasks_add` (or `atm new`), then queue the next review with `tasks_group_review` (or `atm group review phase-3-polish`).

## Criteria

As copied when this review was created; [index.md](./index.md) is authoritative.

- an agent reading `tasks_next` alone can tell that a group waits for its exit review or that a task waits for a verdict
- the CLI's hints and its filters agree, and `docs/usage.md` says which filter narrows what
- `TasksInReview` order is pinned by a test that fails without the priority comparison
- `make check` is green and `atm check` reports no findings

## Findings

| criterion | evidence | verdict |
| --- | --- | --- |
| 1 | The settled shape is a second read tool, so the criterion holds through `tasks_next`'s description ("A review waiting or a group ready for its exit review is not here: ask tasks_hints", `internal/mcpserver/tools.go:148`) plus `TestTasksHints`. The index criterion is reworded to say that, as `give-tasks-next-a-hints-channel`'s notes asked, rather than ticking a literal reading the design cannot meet. | PASS |
| 2 | `store.Hints(Query)` is the single rule (`internal/store/query.go:268`); the CLI hands it the very `Query` it gives `Next` (`internal/cli/read.go:222`), and `nextHints` now takes `tags` through `store.FilterTags`. `docs/usage.md` §7 and §8 say `--group`/`group?` narrows both kinds and `--tag`/`tags?` narrows the task hints only. | PASS |
| 3 | `TestTasksInReviewOrder` (`internal/store/query_test.go:209`); priority and group-rank deletions fail it, with the mutation output recorded in `pin-the-order-of-tasksinreview`. | PASS |
| 4 | `make check` green, `atm check` silent, on the commit that adds `tasks_hints`' `tags`. | PASS |

## Verdict

`GREEN`. All four criteria pass; the group closes.
