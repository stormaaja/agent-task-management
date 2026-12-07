---
id: pin-the-order-of-tasksinreview
title: Pin the order of TasksInReview
status: todo
priority: 3
tags: [store, test]
deps: []
created: 2026-12-07T13:17:53Z
updated: 2026-12-07T13:17:53Z
---

## Context

`TasksInReview` sorts by priority, then group order, then id, mirroring `Next`. The only test
uses a single review task, so dropping either comparison keeps the suite green. The phase-2
review already caught the comment and the code disagreeing here once; a test is what stops that
from recurring.

## Acceptance

- [ ] A store test with several review tasks across two priorities and two groups asserts the
      full order, including a tie broken by id.
- [ ] The test names in its own words that removing the priority comparison, or the group-rank
      one, breaks it; no mutation tooling is needed.
- [ ] `make check` stays green.
