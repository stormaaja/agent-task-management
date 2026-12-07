---
id: phase-2-next-exit-review
title: Exit review — phase-2-next
status: done
priority: 1
tags: []
deps: [group-owner-dates, json-export, review-status]
created: 2026-12-07T09:27:55Z
updated: 2026-12-07T09:35:03Z
---

## Context

The exit review for phase-2-next, created by `tasks_group_review` (or `atm group review phase-2-next`). Judge the group against the exit criteria in [index.md](./index.md), not against the task list: the tasks are how we got here, the criteria are what the group promised.

Do not fix code in this task. Fixes are tasks: create one for each gap with `tasks_add` (or `atm new`), then queue the next review with `tasks_group_review` (or `atm group review phase-2-next`).

## Criteria

As copied when this review was created; [index.md](./index.md) is authoritative.

- each deferred question is decided in `docs/design.md` §12 with the reason recorded
- anything answered "yes" exists in the store, the CLI and the MCP tools, or is captured as a task rather than half-built
- `make check` is green and `atm check` reports no findings on this repository

## Findings

| criterion | evidence | verdict |
| --- | --- | --- |
| each deferred question is decided in `docs/design.md` §12 with the reason recorded | §12 "Settled questions": `review` is a sixth status, with the readiness reason; groups carry no `owner` or `starts`/`ends`, unknown keys already round-trip and §10 keeps assignment out of scope; no `tasks.json` export, with the stale-state reason and the two calls that replace it. Committed in c5a3a96. | PASS |
| anything answered "yes" exists in the store, the CLI and the MCP tools, or is captured as a task rather than half-built | Only `review` was a yes. Store: status set, `Ready` skips it, `CloseBlockers`/`hasOpenTask`/`ReviewGroup` treat it as open, `done` plus unchecked `## Acceptance` is a finding; exit reviews are created in `review`. CLI: `--status review` parses, filters accept it, `next` hints it. MCP: the status parser and both schemas list it. Tests in store, `cli.Run` and the MCP client; the two "no" answers left no flag or generated file behind. Committed in 249ccca. | PASS |
| `make check` is green and `atm check` reports no findings on this repository | `make check` (gofmt, `go vet`, `go test -race ./...`, `atm check`) run after the last doc edit; `tasks_check` reports zero findings over 35 tasks and 2 groups. The one finding seen before this review (`no open tasks; ready for review or close`) was the designed pending-review signal and is gone now that the review is open. | PASS |

## Verdict

GREEN. All three criteria hold; no gaps, no fix tasks. Two non-blocking notes were folded back
into the change instead of left as tasks: the docs now scope the acceptance finding to a task's
verdict (`group close` is the gate for an exit review), and the skills list the new finding too.
A third observation is operational: the running `atm mcp` process had to be rebuilt and
reconnected, because a server started before the change cannot parse `status: review`.
