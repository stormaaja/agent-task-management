---
id: add-a-goreleaser-config
title: Add a GoReleaser config and a local snapshot build
status: done
priority: 2
tags: [build, release]
deps: [report-the-build-identity]
created: 2026-12-08T07:35:37Z
updated: 2026-12-08T10:36:07Z
---

## Context

`docs/design.md` §13 ships four tarballs and a `checksums.txt` from GoReleaser. Nothing in the
tree builds them yet, and the one thing that must not happen is discovering a broken config on
the day of a tag: `goreleaser release --snapshot` has to produce the same artifacts locally, so
the config is testable without a tag and without a network.

## Acceptance

- [x] `.goreleaser.yaml` builds `linux` and `darwin` on `amd64` and `arm64`, `CGO_ENABLED=0`,
      `-trimpath`, and sets `Version`, `Commit` and `Date` through `-ldflags -X` so the binary
      inside an archive reports where it came from.
- [x] Artifacts are `atm_<version>_<os>_<arch>.tar.gz` (no `v` in the version part) each holding
      `atm`, `README.md` and `LICENSE`, plus a `checksums.txt` over every archive and a changelog
      grouped from the git log (`feat`, `fix`, the rest).
- [x] `make release-snapshot` runs `goreleaser release --snapshot --clean` into `dist/`, and
      `dist/` is git-ignored.
- [x] `make release-check` validates the config offline, and the GoReleaser version both targets
      expect is written down in `docs/development.md` §3 with the two targets.
- [x] `make check` and the contributor's gate do not need GoReleaser: the release targets stay
      outside it.
- [x] Unpacking a snapshot tarball and running `atm version` prints the snapshot version, the
      commit and a build date.
- [x] `make check` is green and `atm check` reports no findings.

## Notes

- GoReleaser v2.20.5; the config uses the v2 key `checksum` (singular) — `checksums` is rejected
  by `goreleaser check`.
- `{{ .Version }}` strips the tag's `v`: a scratch run on a throwaway `v0.1.0` tag produced
  `atm_0.1.0_linux_amd64.tar.gz` (not `atm_v0.1.0_…`), and the binary inside printed `0.1.0`.
- `{{ .ShortCommit }}` keeps the commit the same seven characters `make build` injects;
  `{{ .Commit }}` is the full hash and was rejected for that reason.
- `{{ .Date }}` is RFC3339 UTC, like the Makefile's `date -u`.
- Snapshot evidence: `make release-snapshot` wrote four tarballs and `checksums.txt`; each holds
  `atm`, `README.md` and `LICENSE`; the unpacked binary printed `0.0.0-SNAPSHOT-13ea027`,
  `commit: 13ea027`, `built: 2026-12-08T10:30:33Z`.
- The changelog is skipped in snapshot mode, so it was checked on a scratch clone with a
  throwaway tag and `--skip=publish,announce,validate`: `dist/CHANGELOG.md` has `### Features`,
  `### Bug fixes` and `### Others`, and a `feat` commit with a `Refs:` body lands under Features.
- `release-snapshot` needs a clean tree only in non-snapshot mode; the real release will fail
  loudly on a dirty checkout, which is the desired behaviour.
- `make clean` now also removes `dist/`.
- Committed in 9e38c84.
