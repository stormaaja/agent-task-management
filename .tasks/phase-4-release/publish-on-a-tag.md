---
id: publish-on-a-tag
title: Publish a release on a tag push
status: doing
priority: 2
tags: [build, ci, release]
deps: [add-a-goreleaser-config]
created: 2026-12-08T07:35:51Z
updated: 2026-12-08T14:00:57Z
---

## Context

`docs/design.md` §13 publishes from `.github/workflows/release.yml` on a `v*` tag: `make check`
first, then GoReleaser. This is the repository's first workflow, so the file also has to keep the
rest of the gate where it is and the two places that claim "no CI server" — the `Makefile` header
and `docs/development.md` §1 — have to agree with what the file now does.

## Acceptance

- [ ] `.github/workflows/release.yml` triggers on a `push` of `v*` tags with `permissions:
      contents: write` and nothing more.
- [ ] One job runs `make check` on the tagged commit; the release job needs it, so a red tree
      publishes nothing.
- [ ] The Go version comes from `go.mod`, the GoReleaser action is pinned to a major version, and
      `fetch-depth: 0` is set so the changelog sees the tags.
- [ ] `workflow_dispatch` runs the same build without publishing (`--skip=publish`), so the
      workflow can be exercised before the first tag.
- [ ] `docs/development.md` §1 and the `Makefile` header say what is true: the gate is local, and
      the release workflow is the one place a second machine runs it.
- [ ] `docs/development.md` §3 lists the release targets and where the workflow sits beside them.
- [ ] `make check` is green and `atm check` reports no findings.

## Notes
