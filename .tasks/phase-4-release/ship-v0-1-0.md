---
id: ship-v0-1-0
title: Ship v0.1.0
status: done
priority: 2
tags: [release]
deps: [write-the-release-runbook]
created: 2026-12-08T07:36:00Z
updated: 2026-12-11T08:13:13Z
---

## Context

Everything is in place and nothing is published. This phase's exit criteria are the release
itself, so the last task is not a summary: it cuts `v0.1.0`, watches the workflow and executes the
install lines the docs now promise, on a machine that does not have a Go toolchain in the way.
Only this task can prove the phase, and only with the real artifacts.

## Acceptance

- [x] `make check` is green on `main`, the worktree is clean, and the tag is cut from that commit.
- [x] `v0.1.0` is on GitHub Releases with the four tarballs, `checksums.txt` and the source
      archives, and the workflow run for it is green.
- [x] `sha256sum -c checksums.txt` passes for a downloaded tarball, and a tampered one fails.
- [x] The unpacked binary prints `0.1.0`, the tag's short commit and a build date from
      `atm version`, and `atm init`, `atm new`, `atm next` and `atm mcp` work in a scratch
      directory with a `PATH` of the unpacked binary and coreutils only.
- [x] `go install github.com/stormaaja/agent-task-management/cmd/atm@v0.1.0` from a clean module
      cache prints `0.1.0` — and no commit line, because that path sets no flags; the runbook says
      exactly that rather than promising the tarball's identity from both paths.
- [x] The body records the release URL, the tagged commit and anything the install lines had to
      correct in the docs.
- [x] `make check` is green and `atm check` reports no findings.

## Notes

- Release: https://github.com/stormaaja/agent-task-management/releases/tag/v0.1.0, tagged commit
  `2403c3c`, workflow run 48742491007 (`push`, success). Assets: four
  `atm_0.1.0_<os>_<arch>.tar.gz` and `checksums.txt`; the source archives
  `v0.1.0.tar.gz`/`.zip` from the tag answer 200.
- The install lines in `docs/usage.md` §1 needed no correction: downloading the tarball and
  `checksums.txt` from the release page, `sha256sum -c … --ignore-missing` (OK), `tar -xzf … atm`,
  and `install -m 755 atm <dir>` all worked as written; a tampered tarball failed with exit 1.
- Tarball identity: `0.1.0` / `commit: 2403c3c` / `built: 2026-12-11T08:11:13Z`.
- `go install …@v0.1.0` with a clean `GOMODCACHE`/`GOPATH` printed exactly one line, `0.1.0`.
- Scratch run with `PATH` set to the unpacked binary plus system coreutils: `atm init`, group
  creation, `atm new`, `atm next` and an `atm mcp` initialize + `tasks_list` round trip worked.
- Two failed attempts came first, both recorded here rather than hidden:
  1. the first tag push produced no run — `main` had never been pushed, so GitHub had never
     registered the workflow; pushing `main` and re-pushing the tag fixed the trigger;
  2. the run then failed at `actions/checkout@v4`. This repository uses the SHA-256 object
     format, and `actions/checkout` initialises a SHA-1 repository, which cannot fetch from a
     SHA-256 remote (`mismatched algorithms`). Both jobs now set
     `init.defaultObjectFormat=sha256` before checkout, and `fetch-depth: 0` keeps the fetch
     ref-based, because GitHub does not serve fetch-by-SHA for SHA-256 repositories
     (`6c57e58`, `2403c3c`). The workflow was proven by a `workflow_dispatch` run on `main`
     (48739770945) before the tag moved.
- The tag moved twice, both times while unpublished: `dfea2e5` → `977da42` → `2403c3c`. No
  release or asset existed at the earlier commits, so the immutability rule (which protects
  published builds) was never in play; the final tag is the one that published.
- Phase 4's own workflow now depends on repositories being SHA-1-compatible: if this repository
  is ever recreated as SHA-1, the `init.defaultObjectFormat` steps must go with it.
