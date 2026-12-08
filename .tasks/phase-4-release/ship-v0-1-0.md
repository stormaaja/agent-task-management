---
id: ship-v0-1-0
title: Ship v0.1.0
status: doing
priority: 2
tags: [release]
deps: [write-the-release-runbook]
created: 2026-12-08T07:36:00Z
updated: 2026-12-08T17:48:49Z
---

## Context

Everything is in place and nothing is published. This phase's exit criteria are the release
itself, so the last task is not a summary: it cuts `v0.1.0`, watches the workflow and executes the
install lines the docs now promise, on a machine that does not have a Go toolchain in the way.
Only this task can prove the phase, and only with the real artifacts.

## Acceptance

- [ ] `make check` is green on `main`, the worktree is clean, and the tag is cut from that commit.
- [ ] `v0.1.0` is on GitHub Releases with the four tarballs, `checksums.txt` and the source
      archives, and the workflow run for it is green.
- [ ] `sha256sum -c checksums.txt` passes for a downloaded tarball, and a tampered one fails.
- [ ] The unpacked binary prints `0.1.0`, the tag's short commit and a build date from
      `atm version`, and `atm init`, `atm new`, `atm next` and `atm mcp` work in a scratch
      directory with a `PATH` of the unpacked binary and coreutils only.
- [ ] `go install github.com/stormaaja/agent-task-management/cmd/atm@v0.1.0` from a clean module
      cache prints `0.1.0` — and no commit line, because that path sets no flags; the runbook says
      exactly that rather than promising the tarball's identity from both paths.
- [ ] The body records the release URL, the tagged commit and anything the install lines had to
      correct in the docs.
- [ ] `make check` is green and `atm check` reports no findings.

## Notes
