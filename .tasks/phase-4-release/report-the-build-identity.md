---
id: report-the-build-identity
title: Report the build identity from atm version
status: done
priority: 2
tags: [build, cli]
deps: []
created: 2026-12-08T07:35:37Z
updated: 2026-12-08T08:51:13Z
---

## Context

`internal/version.Version` is `0.1.0-dev`, overridden at build time with `-ldflags -X`, and
`atm version` prints that one string. `docs/design.md` §13 makes a release's identity three
facts — the version, the commit and the build date — because a bug report that names
`0.1.0-dev` names nothing. Two of the three do not exist yet, `make build` passes no `-ldflags`
at all, and the third goes wrong the moment the binary comes from `go install ...@v0.1.0`: that
path passes no flags, yet the module version is sitting in the build info.

## Acceptance

- [x] `internal/version` exposes `Version`, `Commit` and `Date`; `Version` keeps `0.1.0-dev` as its
      compiled default while `Commit` and `Date` default to empty, and a unit test pins the
      compiled default and the `(devel)` build-info path.
- [x] The version is resolved in this order: `Version` when `-ldflags` set it, else
      `debug.ReadBuildInfo().Main.Version` when that is a real module version (not `(devel)`),
      else the compiled default. A leading `v` is stripped, so `go install ...@v0.1.0` reports
      `0.1.0`; a test drives all three paths through an injectable build-info reader, with no
      `go build` spawned from a test.
- [x] `atm version` prints the version on the first line, then `commit: <sha>` and
      `built: <RFC3339 UTC>` only when they are known; tests cover the dev shape, the release
      shape and the `go install` shape (version only, no commit line, no date line).
- [x] `make build` and `make install` inject all three, and a build that is not exactly a tag does
      not claim one: the version is `git describe --tags --exact-match --dirty` with its `v`
      stripped when `HEAD` is a clean tag and `0.1.0-dev` otherwise, so a hand-patched tree cannot
      report a release identity; the commit is the short SHA of `HEAD`, the date is the build clock
      in UTC.
- [x] A local `make build` prints its version with the commit line, so the mechanism is exercised
      before any workflow exists.
- [x] The MCP `initialize` response carries the same resolved version: `cli.mcp` passes what the
      resolver returns instead of the package variable it reads today.
- [x] `docs/usage.md` §5 says what `version` prints.
- [x] `make check` is green and `atm check` reports no findings.

## Notes

- Resolution is stricter than "not `(devel)`": Go 1.27 stamps a local build with a module version
  (`v0.0.0-<ts>-<hash>[+dirty]`), so a pseudo-version and a `+dirty` tag version are not releases
  and fall back to `0.1.0-dev`. `internal/version` pins both shapes and rejects them.
- A clean tag makes a plain `go build` report the tag through the build info even with no flags;
  `docs/design.md` §13 and `docs/usage.md` §5.4 now say that instead of promising `0.1.0-dev`.
  The group's exit criterion 1 still promises the old wording: raised as
  `reword-the-phase-4-exit-criterion-on-a-plain-go-build`.
- `scripts/version.sh` resolves the local version so the Makefile carries no shell; its test
  builds tagged, untagged and dirty temporary repositories with the global/system git config and
  HOME redirected into the temp dir, for the script as well as for git.
- Evidence, on this untagged tree: `make build && ./atm version` printed `0.1.0-dev`,
  `commit: fb77c79`, `built: 2026-12-08T08:37:21Z`; with a temporary tag on a dirty tree it
  stayed `0.1.0-dev`, so a tag claims nothing uncommitted.
- `docs/usage.md` gained §5.4 instead of a renumber, so the `#51-search` and `#53-group-exit`
  links in closed tasks still resolve.
- `make check` green (`go vet`, `go test -race`, `atm check` silent) before the commit.
- Committed in 55d3b3f.
