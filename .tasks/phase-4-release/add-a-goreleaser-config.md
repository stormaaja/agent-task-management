---
id: add-a-goreleaser-config
title: Add a GoReleaser config and a local snapshot build
status: doing
priority: 2
tags: [build, release]
deps: [report-the-build-identity]
created: 2026-12-08T07:35:37Z
updated: 2026-12-08T10:29:02Z
---

## Context

`docs/design.md` §13 ships four tarballs and a `checksums.txt` from GoReleaser. Nothing in the
tree builds them yet, and the one thing that must not happen is discovering a broken config on
the day of a tag: `goreleaser release --snapshot` has to produce the same artifacts locally, so
the config is testable without a tag and without a network.

## Acceptance

- [ ] `.goreleaser.yaml` builds `linux` and `darwin` on `amd64` and `arm64`, `CGO_ENABLED=0`,
      `-trimpath`, and sets `Version`, `Commit` and `Date` through `-ldflags -X` so the binary
      inside an archive reports where it came from.
- [ ] Artifacts are `atm_<version>_<os>_<arch>.tar.gz` (no `v` in the version part) each holding
      `atm`, `README.md` and `LICENSE`, plus a `checksums.txt` over every archive and a changelog
      grouped from the git log (`feat`, `fix`, the rest).
- [ ] `make release-snapshot` runs `goreleaser release --snapshot --clean` into `dist/`, and
      `dist/` is git-ignored.
- [ ] `make release-check` validates the config offline, and the GoReleaser version both targets
      expect is written down in `docs/development.md` §3 with the two targets.
- [ ] `make check` and the contributor's gate do not need GoReleaser: the release targets stay
      outside it.
- [ ] Unpacking a snapshot tarball and running `atm version` prints the snapshot version, the
      commit and a build date.
- [ ] `make check` is green and `atm check` reports no findings.

## Notes
