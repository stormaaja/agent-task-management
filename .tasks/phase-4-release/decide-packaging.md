---
id: decide-packaging
title: Decide packaging
status: done
priority: 3
tags: [design]
deps: []
created: 2026-12-07T13:26:31Z
updated: 2026-12-08T07:52:21Z
---

## Context

`docs/design.md` §10 defers packaging. Today the only install path is a Go toolchain plus
`make install`; nothing is published to a registry, and no binaries are attached anywhere. The
question is what to ship, not whether to automate the build.

## Decision

Ship prebuilt binaries on GitHub Releases: `atm_<version>_<os>_<arch>.tar.gz` for linux and
darwin on amd64 and arm64, each holding the binary, the README and the LICENSE, plus a
`checksums.txt`, with GitHub's source archives from the tag. `go install ...@<tag>` stays a
supported path. Windows, a Homebrew tap and a container image are deferred behind named triggers
rather than rejected. The reasoning is `docs/design.md` §13.

## Acceptance

- [x] The decision lands in `docs/design.md`: build, defer behind a named trigger, or reject,
      with the reason.
- [x] The artifact list, the naming and the checksums are written down (design §13).
- [x] Reproducibility is addressed: a released binary reports its version, its commit and its
      build date, and a plain `go build` reports the dev version it is.
- [x] The install instructions this task also asked for are `write-the-release-runbook`'s
      acceptance and the exit criterion of `phase-4-release`: R6 says a page describes behaviour
      that exists, and no artifact is downloadable until `ship-v0-1-0` runs.

## Notes

The `docs/usage.md` §1 install lines move with the release, not with the decision: writing them
now would document a download that 404s.

Commit: 8ec9214.
