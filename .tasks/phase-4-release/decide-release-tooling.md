---
id: decide-release-tooling
title: Decide release tooling
status: done
priority: 3
tags: [design]
deps: []
created: 2026-12-07T13:26:21Z
updated: 2026-12-08T07:52:21Z
---

## Context

`docs/design.md` §10 defers release tooling, and phase 2 named it out of scope again. The version
is `0.1.0-dev`, overridden at build time with `-ldflags`; there are no tags, no release job and
no policy for what a version bump means. Anyone installing today gets whatever `make install`
builds.

## Decision

Build it, with GoReleaser driven by a `v*` tag in GitHub Actions: a `make check` job gates a
release job that builds, checksums, writes the changelog and uploads. The tag is the version —
there is no `VERSION` file — and the rules until `1.0.0` are `feat` → minor, `fix` → patch,
breaking → minor with the break said out loud. `v0.1.0` is the first tag, cut by hand. A published
release is immutable. The reasoning is `docs/design.md` §13.

## Acceptance

- [x] The decision lands in `docs/design.md`: build it, with the reason (§13).
- [x] The version scheme, the tag and release steps and who runs them are written down there,
      and the job is specced rather than half-built here: `publish-on-a-tag` builds it, and
      `write-the-release-runbook` puts the checklist in `docs/development.md`.
- [x] The install instructions `docs/usage.md` needs are captured, not written: they belong to
      `write-the-release-runbook`, because R6 says a page describes behaviour that exists and
      nothing is downloadable before `ship-v0-1-0`.

## Notes

GoReleaser is a build-time tool, not a Go dependency: `go.mod` does not change and the gate
(`make check`) does not need it.

Commit: 8ec9214.
