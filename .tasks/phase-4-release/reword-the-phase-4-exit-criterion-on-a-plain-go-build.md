---
id: reword-the-phase-4-exit-criterion-on-a-plain-go-build
title: Reword the phase 4 exit criterion on a plain go build
status: done
priority: 2
tags: [docs, release]
deps: []
created: 2026-12-08T08:50:49Z
updated: 2026-12-08T10:14:06Z
---

## Context

The group's first exit criterion says "an unadorned `go build` prints the dev version and no
commit". It was written before the build-identity work landed, and Go 1.24+ stamps the module
version from VCS: on the tagged, clean commit `v0.1.0`, a plain `go build` reports `0.1.0`, and
`docs/design.md` §13 now documents exactly that. Left as written, the exit review would fail a
criterion the tool deliberately satisfies.

## Acceptance

- [x] criterion 1 in `.tasks/phase-4-release/index.md` says "an unadorned `go build` of an
      untagged tree prints the dev version and no commit", or words that stay true on the tagged
      commit
- [x] the other criteria are unchanged
- [x] `atm check` reports no findings

## Notes

- The review also caught the group's scope bullet, which promised a dev build for every plain
  `go build`; it now says a build that is not a release says so.
- Committed in 4ae64ba.
