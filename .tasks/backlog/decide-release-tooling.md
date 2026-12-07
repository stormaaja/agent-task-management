---
id: decide-release-tooling
title: Decide release tooling
status: todo
priority: 3
tags: [design]
deps: []
created: 2026-12-07T13:26:21Z
updated: 2026-12-07T13:26:21Z
---

## Context

`docs/design.md` §10 defers release tooling, and phase 2 named it out of scope again. The version
is `0.1.0-dev`, overridden at build time with `-ldflags`; there are no tags, no release job and
no policy for what a version bump means. Anyone installing today gets whatever `make install`
builds.

## Acceptance

- [ ] The decision lands in `docs/design.md`: build it, defer it behind a named trigger, or
      reject it, with the reason.
- [ ] If it is built: the version scheme (what earns a bump, and how `0.1.0-dev` relates to a
      tag), the tag and release steps, and who runs them are written down, and the job is
      specced rather than half-built here.
- [ ] If it is rejected: the design says how a version is set instead (the `-ldflags` override at
      install) and why that is enough.
- [ ] `docs/usage.md` install instructions agree with whichever answer wins.
