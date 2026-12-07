---
id: review-status
title: Decide whether review is a sixth status
status: todo
priority: 2
tags: [design]
deps: []
created: 2026-12-07T08:10:32Z
updated: 2026-12-07T08:10:32Z
---

## Context

`docs/design.md` §12 defers a sixth status, `review`, until the dogfood showed a need. The
dogfood produced review tasks with `status: todo` and tags `review`, which worked; the gap is
that "waiting for a verdict" is invisible to `tasks_next` order and to filters.

## Acceptance

- [ ] `docs/design.md` §12 records the decision.
- [ ] If `review` becomes a status: the store's status set, `Claim`/readiness rules, the CLI
      status flag, the MCP status parser and the filters all gain it, test-first; `atm check`
      keeps a review task from closing with unchecked criteria.
- [ ] `docs/usage.md`'s status table and every status list mention it.
- [ ] If it does not: the design says why `todo` plus the `review` tag is enough.
