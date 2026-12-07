---
id: review-status
title: Decide whether review is a sixth status
status: done
priority: 2
tags: [design]
deps: []
created: 2026-12-07T08:10:32Z
updated: 2026-12-07T09:27:34Z
---

## Context

`docs/design.md` §12 defers a sixth status, `review`, until the dogfood showed a need. The
dogfood produced review tasks with `status: todo` and tags `review`, which worked; the gap is
that "waiting for a verdict" is invisible to `tasks_next` order and to filters.

## Acceptance

- [x] `docs/design.md` §12 records the decision.
- [x] If `review` becomes a status: the store's status set, `Claim`/readiness rules, the CLI
      status flag, the MCP status parser and the filters all gain it, test-first; `atm check`
      keeps a review task from closing with unchecked criteria.
- [x] `docs/usage.md`'s status table and every status list mention it.
- [x] If it does not: the design says why `todo` plus the `review` tag is enough. *(It became a
      status.)*

## Notes

Yes. `review` sits before `done`, against a verdict: it is open (a dependency on it stays unmet,
its group is not ready for an exit review, `group close` refuses it), but never ready, so `next`
does not offer it. Two additions came out of the review of the change itself: `next` now prints
`<id>: in review — run atm show <id>` for tasks waiting for a verdict, because a review task is
open and the group hint therefore disappeared; and `check` reports a `done` task with unchecked
`## Acceptance` boxes, which is the task-level twin of a group closing over unchecked exit
criteria. `group review` creates the exit review in `review` and without the `review` tag that
stood in for the status. `boxesSection` is the old `criteriaSection` with a heading parameter, so
the acceptance rule and the exit-criteria rule are one scanner, and the dead `uncheckedCriteria`
helper is gone.

Tested through the store, `cli.Run` and the MCP client; `make check` green. Committed in 249ccca.
