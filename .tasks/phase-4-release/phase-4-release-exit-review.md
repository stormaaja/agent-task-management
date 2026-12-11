---
id: phase-4-release-exit-review
title: Exit review — phase-4-release
status: review
priority: 1
tags: []
deps: [add-a-goreleaser-config, decide-packaging, decide-release-tooling, publish-on-a-tag, report-the-build-identity, reword-the-phase-4-exit-criterion-on-a-plain-go-build, ship-v0-1-0, write-the-release-runbook]
created: 2026-12-11T08:13:25Z
updated: 2026-12-11T08:13:25Z
---

## Context

The exit review for phase-4-release, created by `tasks_group_review` (or `atm group review phase-4-release`). Judge the group against the exit criteria in [index.md](./index.md), not against the task list: the tasks are how we got here, the criteria are what the group promised.

Do not fix code in this task. Fixes are tasks: create one for each gap with `tasks_add` (or `atm new`), then queue the next review with `tasks_group_review` (or `atm group review phase-4-release`).

## Criteria

As copied when this review was created; [index.md](./index.md) is authoritative.

- a released `atm version` prints its version, commit and build date; an unadorned `go build` of an untagged tree prints the dev version and no commit
- `make release-snapshot` produces the four tarballs and `checksums.txt` locally, and the binary inside a tarball reports the same identity
- pushing a `v*` tag runs `make check` and then publishes to GitHub Releases
- `v0.1.0` is published with four tarballs, `checksums.txt` and the source archives, and the install lines in `README` and `docs/usage.md` §1 are the ones that worked
- `docs/design.md` §13 and `docs/development.md` describe what actually shipped
- `make check` is green and `atm check` reports no findings

## Findings

| criterion | evidence | verdict |
| --- | --- | --- |

## Verdict

Write `GREEN` or `BLOCKED` here and in the findings table.

Every criterion PASS: mark this task `done` and run `tasks_group_close` (or `atm group close phase-4-release`).

Any FAIL: create the fix tasks, queue the next review, record the gaps here, then mark this task `done`. The fix tasks keep the group open, and the next review depends on them, so nothing slips through.
