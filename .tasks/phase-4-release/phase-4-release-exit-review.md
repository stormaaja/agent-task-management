---
id: phase-4-release-exit-review
title: Exit review — phase-4-release
status: done
priority: 1
tags: []
deps: [add-a-goreleaser-config, decide-packaging, decide-release-tooling, publish-on-a-tag, report-the-build-identity, reword-the-phase-4-exit-criterion-on-a-plain-go-build, ship-v0-1-0, write-the-release-runbook]
created: 2026-12-11T08:13:25Z
updated: 2026-12-11T08:13:56Z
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
| build identity | tarball `v0.1.0`: `0.1.0`, `commit: 2403c3c`, `built: 2026-12-11T08:11:13Z`; plain `go build` on the untagged `2987094`: `0.1.0-dev` and no commit line | PASS |
| snapshot | `make release-snapshot` wrote `atm_0.0.0-SNAPSHOT-2987094_{linux,darwin}_{amd64,arm64}.tar.gz` plus `checksums.txt`; the unpacked binary printed `0.1.0-SNAPSHOT-2987094`, `commit: 2987094`, and a build date | PASS |
| tag runs the gate, then publishes | run 48742491007 (`push`, `2403c3c`) is green; the release exists, so the gate job passed before GoReleaser ran | PASS |
| v0.1.0 published | https://github.com/stormaaja/agent-task-management/releases/tag/v0.1.0: four `atm_0.1.0_<os>_<arch>.tar.gz`, `checksums.txt`, source archives `v0.1.0.tar.gz`/`.zip` (HTTP 200). The documented lines worked unchanged: download, `sha256sum -c … --ignore-missing` (OK; a tampered tarball failed with exit 1), `tar -xzf … atm`, `install -m 755`, and `go install …@v0.1.0` (one line, `0.1.0`) | PASS |
| docs match | `docs/design.md` §13 describes the four tarballs, `checksums.txt`, the tag-push workflow and the snapshot; `docs/development.md` §3, §10 and `docs/usage.md` §1/§5.4 describe the two install paths, the pre-tag checklist, the bump table, the tag command, the workflow's jobs and the SHA-256 workaround | PASS |
| gate | `make check` exit 0 and `atm check` exit 0, silent | PASS |

## Verdict

GREEN

Every criterion PASS: mark this task `done` and run `tasks_group_close` (or `atm group close phase-4-release`).

Any FAIL: create the fix tasks, queue the next review, record the gaps here, then mark this task `done`. The fix tasks keep the group open, and the next review depends on them, so nothing slips through.
