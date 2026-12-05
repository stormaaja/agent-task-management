---
id: phase-1-exit-review
title: Exit review — phase 1 against its spec
status: todo
priority: 1
tags: [dogfood, review]
deps: [check-command, cli-reads, cli-writes, dogfood, group-commands, group-exit, index-refresh, mcp-docs, mcp-server, readme, repo-bootstrap, store-layout, task-format, cli-init, cli-index]
created: 2026-12-04T13:40:00Z
updated: 2026-12-05T07:53:28Z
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

(filled during the review: criterion, evidence, PASS/FAIL)

## Verdict

(pending)
