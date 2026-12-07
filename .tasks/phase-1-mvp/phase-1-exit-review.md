---
id: phase-1-exit-review
title: Exit review — phase 1 against its spec
status: done
priority: 1
tags: [dogfood, review]
deps: [check-command, cli-reads, cli-writes, dogfood, group-commands, group-exit, index-refresh, mcp-docs, mcp-server, readme, repo-bootstrap, store-layout, task-format, cli-init, cli-index]
created: 2026-12-04T13:40:00Z
updated: 2026-12-07T08:25:22Z
---

## Context

The exit review for this group, created by hand because `atm group review` does not exist yet.
Verify the MVP against the exit criteria in [the phase index](./index.md), not against the task
list: the tasks are how we got here, the criteria are what the phase promised.

Do not fix code in this task. Fixes are tasks.

## Procedure

1. Read [index.md](./index.md) and every task in this group.
2. For each exit criterion, find the evidence — code, test, doc, command output — and record it
   under `## Findings` as `PASS` or `FAIL` with a `file:line` or a command.
3. For each `FAIL`, create a fix task in this group (`atm new`) and queue the next review
   (`atm group review phase-1-mvp`).
4. When every criterion passes, mark this task `done` and run `atm group close phase-1-mvp`.

## Findings

1. **gofmt, vet, race tests clean — PASS.** `make check`: `gofmt -l .` prints nothing, `go vet
   ./...` and `go test -race ./...` pass for all five packages (cmd/atm has no tests).
2. **Every CLI command tested through `cli.Run` — FAIL.** `init`, `show`, `list`, `search`,
   `next`, `new`, `update`, `move`, `rm`, `group new|list|show|review|close`, `index`, `check`,
   `version` and `help` are covered in `internal/cli/*_test.go` through the harness (temp dir,
   injected env and clock). The `mcp` command is not: `internal/cli/mcp.go:11` (`func (c
   *command) mcp`) has no test, and `internal/mcpserver/server_test.go` exercises the server, not
   the CLI wiring that resolves the store and hands stdin/stdout over.
3. **`atm check` reports no findings — PASS.** `make tasks-check` runs `atm check --dir .tasks`
   and exits 0; a stale block exits 4, observed while building the gate.
4. **Tasks created and maintained with the tools — PASS.** Every task since the tools landed was
   added, claimed, closed and indexed through `tasks_*` (`36a9887`, `2afe70e`, `ecf0358`,
   `413043e`, `5545931`, `76c7d1c`, `1f7ff18`); the tables are generated, and `atm index` reports
   both indexes current.
5. **MCP server connects from pi and works here — PASS.** This session's `tasks_*` tools served
   this repository end to end: `tasks_next`, `tasks_get`, `tasks_add`, `tasks_update`,
   `tasks_group_add`, `tasks_group_update`, `tasks_group_status`, `tasks_index`, `tasks_check`.
6. **README and docs describe behaviour that exists — PASS.** The README front page and the
   guides were checked line by line against the dispatch table during their reviews; the stale
   "commands land in phase 1" lines were removed in `413043e`.
7. **A fresh clone runs `atm list` and `atm next` — PASS.** `git clone . /tmp/clone && cd
   /tmp/clone && go build ./cmd/atm && ./atm list && ./atm next && ./atm check` lists the
   backlog, prints ready tasks and exits 0.

## Verdict

BLOCKED on criterion 2. The fix task `test-the-atm-mcp-command-through-cli-run` is created in
this group, and the next review is queued and depends on it.
