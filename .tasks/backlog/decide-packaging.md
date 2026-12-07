---
id: decide-packaging
title: Decide packaging
status: todo
priority: 3
tags: [design]
deps: []
created: 2026-12-07T13:26:31Z
updated: 2026-12-07T13:26:31Z
---

## Context

`docs/design.md` §10 defers packaging. Today the only install path is a Go toolchain plus
`make install`; nothing is published to a registry, and no binaries are attached anywhere. The
question is what to ship, not whether to automate the build.

## Acceptance

- [ ] The decision lands in `docs/design.md`: build, defer behind a named trigger, or reject,
      with the reason.
- [ ] If something is shipped: the artifact list (source tarball, prebuilt binaries per OS/arch,
      a package-manager formula or a container), the naming and checksums, and the install
      instructions in `docs/usage.md` §1 are written down.
- [ ] If it is rejected: `docs/usage.md` says `go install` (or `make install`) is the only
      supported path, so nobody goes looking for a download.
- [ ] Reproducibility is addressed: a released binary says which commit and version it came from.
