---
kind: phase
status: active
order: 4
created: 2026-12-08T07:33:41Z
updated: 2026-12-08T10:13:55Z
---

# Phase 4 — release

## Goal

Make `atm` something a stranger installs without cloning: `atm version` names the build it came
from, a tag produces artifacts on GitHub Releases, and the docs describe a real install path
instead of a repository checkout. The decisions are `docs/design.md` §13; this group is the build.

## Scope

- `atm version` reports the version, the commit and the build date; a build that is not a release
  says so
- `.goreleaser.yaml`: four tarballs, `checksums.txt`, and a snapshot build that runs locally
  before a tag exists
- `.github/workflows/release.yml`: `make check`, then publish, on a `v*` tag
- install instructions in `README` and `docs/usage.md` §1, and the release runbook in
  `docs/development.md`
- the first release, `v0.1.0`

## Out of scope

- a Homebrew tap and a container image: §13 defers both behind a named trigger
- Windows targets
- CI on pushes and pull requests: the local gate stays the gate
- automated version bumps: a tag is cut by hand

## Exit criteria

- [ ] a released `atm version` prints its version, commit and build date; an unadorned
      `go build` of an untagged tree prints the dev version and no commit
- [ ] `make release-snapshot` produces the four tarballs and `checksums.txt` locally, and the
      binary inside a tarball reports the same identity
- [ ] pushing a `v*` tag runs `make check` and then publishes to GitHub Releases
- [ ] `v0.1.0` is published with four tarballs, `checksums.txt` and the source archives, and the
      install lines in `README` and `docs/usage.md` §1 are the ones that worked
- [ ] `docs/design.md` §13 and `docs/development.md` describe what actually shipped
- [ ] `make check` is green and `atm check` reports no findings

## Tasks

<!-- atm:tasks -->
| id | title | status |
| --- | --- | --- |
| add-a-goreleaser-config | Add a GoReleaser config and a local snapshot build | done |
| decide-packaging | Decide packaging | done |
| decide-release-tooling | Decide release tooling | done |
| phase-4-release-exit-review | Exit review — phase-4-release | review |
| publish-on-a-tag | Publish a release on a tag push | done |
| report-the-build-identity | Report the build identity from atm version | done |
| reword-the-phase-4-exit-criterion-on-a-plain-go-build | Reword the phase 4 exit criterion on a plain go build | done |
| ship-v0-1-0 | Ship v0.1.0 | done |
| write-the-release-runbook | Write the install page and the release runbook | done |
<!-- /atm:tasks -->

## Groups

<!-- atm:groups -->
| group | kind | status | tasks | done |
| --- | --- | --- | --- | --- |
<!-- /atm:groups -->
