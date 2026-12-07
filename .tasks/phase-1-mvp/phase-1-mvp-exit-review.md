---
id: phase-1-mvp-exit-review
title: Exit review — phase-1-mvp
status: todo
priority: 1
tags: [review]
deps: [check-command, cli-index, cli-init, cli-reads, cli-writes, dogfood, group-commands, group-exit, index-refresh, line-endings, mcp-docs, mcp-filters, mcp-group-close, mcp-group-get, mcp-group-review, mcp-group-status, mcp-group-update, mcp-rm, mcp-server, one-rule-for-tags, phase-1-exit-review, readme, refusal-wording-names-a-flag-the-tools-do-not-have, repo-bootstrap, stale-status-lines-in-usage-and-the-project-index, store-layout, task-format, test-the-atm-mcp-command-through-cli-run, title-quoting]
created: 2026-12-07T08:19:33Z
updated: 2026-12-07T08:19:33Z
---

## Context

The exit review for phase-1-mvp, created by `tasks_group_review` (or `atm group review phase-1-mvp`). Judge the group against the exit criteria in [index.md](./index.md), not against the task list: the tasks are how we got here, the criteria are what the group promised.

Do not fix code in this task. Fixes are tasks: create one for each gap with `tasks_add` (or `atm new`), then queue the next review with `tasks_group_review` (or `atm group review phase-1-mvp`).

## Criteria

As copied when this review was created; [index.md](./index.md) is authoritative.

- `go test -race ./...`, `go vet ./...` and `gofmt -l .` are clean
- every CLI command is tested through `cli.Run` with a temporary directory and injected
- `atm check` reports no findings on this repository's `.tasks`
- this phase's tasks exist and their status is maintained with `atm`; the table below is
- the MCP server connects from pi and its tools work against this repository
- README and `docs/` describe behaviour that exists, with no aspirational commands
- a fresh clone can run `atm list` and `atm next` without setup beyond `go build`

## Findings

| criterion | evidence | verdict |
| --- | --- | --- |

## Verdict

Write `GREEN` or `BLOCKED` here and in the findings table.

Every criterion PASS: mark this task `done` and run `tasks_group_close` (or `atm group close phase-1-mvp`).

Any FAIL: create the fix tasks, queue the next review, record the gaps here, then mark this task `done`. The fix tasks keep the group open, and the next review depends on them, so nothing slips through.
