---
id: pin-the-order-of-tasksinreview
title: Pin the order of TasksInReview
status: done
priority: 3
tags: [store, test]
deps: []
created: 2026-12-07T13:17:53Z
updated: 2026-12-07T18:26:11Z
---

## Context

`TasksInReview` sorts by priority, then group order, then id, mirroring `Next`. The only test
uses a single review task, so dropping either comparison keeps the suite green. The phase-2
review already caught the comment and the code disagreeing here once; a test is what stops that
from recurring.

## Acceptance

- [x] A store test with several review tasks across two priorities and two groups asserts the
      full order, including a tie broken by id.
- [x] The test names in its own words that removing the priority comparison, or the group-rank
      one, breaks it; no mutation tooling is needed.
- [x] `make check` stays green.

## Notes

**The third key cannot fire, and the comment says so.** `Load` sorts `s.Tasks` by id
(`store.go:118`), and `Add` and `Move` re-sort the same way, so the input to `TasksInReview` is
always id-ordered. The id comparison therefore pins a tie rather than reordering anything: the
new test distinguishes the priority and group-rank keys, and no public-API test can distinguish
the id key, because there is no way to hand the store two same-group, same-priority tasks out of
id order. I checked this by hand — deleting `return a.ID < b.ID` leaves the suite green, deleting
either of the other two fails it. Do not "fix" the test by adding an id mutation case: it cannot
fail through the public API. If the redundant key ever matters, removing it is its own task (R12).

**Mutation evidence, reverted after the run.** Priority comparison deleted →
`[aa-second zz-tie aa-after mm-tie nn-tie zz-first]`; group-rank comparison deleted →
`[zz-first aa-after aa-second zz-tie mm-tie nn-tie]`; the want order is
`[zz-first aa-second zz-tie aa-after mm-tie nn-tie]`.

**Why a new fixture helper.** `queryGroupIndex(order, title)` sets `order` explicitly, so the two
groups that the test compares rank by the field the assertion is about rather than by the
name-derived fallback `checkGroupIndex` would hit with no `order` at all.

**Done.** Reviewer sub-agent: `VERDICT: GREEN`, four non-blocking findings; two (the mutation
explanations) were fixed in the test comment, the trail one is this note, and the helper one is
argued above. `make check` green. Commit `dab63b6`.
