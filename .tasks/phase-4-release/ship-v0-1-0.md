---
id: ship-v0-1-0
title: Ship v0.1.0
status: doing
priority: 2
tags: [release]
deps: [write-the-release-runbook]
created: 2026-12-08T07:36:00Z
updated: 2026-12-11T07:16:04Z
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

- The first tag push produced no run at all: `main` had never been pushed, so GitHub had no
  workflow on the default branch and never registered `release.yml`. Pushing `main` registered it
  (`active`); the tag was then re-pushed (same annotated object, same commit `dfea2e5`) to create
  a push event. Nothing was published by the failed attempt.
- That run then failed in the gate job at `actions/checkout@v4` (run 48623036668): this repository
  uses the SHA-256 object format, and a `fetch-depth > 0` checkout of a tag fetches the commit by
  SHA, which GitHub refuses for SHA-256 repositories (`fatal: couldn't find remote ref <sha>`).
  Fixed in `6c57e58` with `fetch-depth: 0` on the gate checkout, the same mode the release job
  already used.
- A tag push runs the workflow as it exists in the tagged commit, and the workflow at `dfea2e5`
  cannot check out on this repository. The tag therefore has to move to the fix commit; no release
  or asset exists at `dfea2e5`, so the immutability rule (which protects published builds) is not
  in play.
- The local pre-tag checks all passed before either attempt: `make check`, `make release-check`,
  a release-mode dry run (`--skip=publish,announce`) with the four `atm_0.1.0_*` tarballs,
  `checksums.txt` and a grouped `CHANGELOG.md`, a checksum pass on the good tarball and a failure
  on a tampered one, and the unpacked binary printing `0.1.0` / `commit: dfea2e5`.
