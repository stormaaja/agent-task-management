---
id: publish-on-a-tag
title: Publish a release on a tag push
status: done
priority: 2
tags: [build, ci, release]
deps: [add-a-goreleaser-config]
created: 2026-12-08T07:35:51Z
updated: 2026-12-08T14:06:01Z
---

## Context

`docs/design.md` §13 publishes from `.github/workflows/release.yml` on a `v*` tag: `make check`
first, then GoReleaser. This is the repository's first workflow, so the file also has to keep the
rest of the gate where it is and the two places that claim "no CI server" — the `Makefile` header
and `docs/development.md` §1 — have to agree with what the file now does.

## Acceptance

- [x] `.github/workflows/release.yml` triggers on a `push` of `v*` tags with `permissions:
      contents: write` and nothing more.
- [x] One job runs `make check` on the tagged commit; the release job needs it, so a red tree
      publishes nothing.
- [x] The Go version comes from `go.mod`, the GoReleaser action is pinned to a major version, and
      `fetch-depth: 0` is set so the changelog sees the tags.
- [x] `workflow_dispatch` runs the same build without publishing (`--skip=publish`), so the
      workflow can be exercised before the first tag.
- [x] `docs/development.md` §1 and the `Makefile` header say what is true: the gate is local, and
      the release workflow is the one place a second machine runs it.
- [x] `docs/development.md` §3 lists the release targets and where the workflow sits beside them.
- [x] `make check` is green and `atm check` reports no findings.

## Notes

- Actions are pinned to a major (`checkout@v4`, `setup-go@v5`, `goreleaser-action@v6` with
  `version: '~> v2'`); the workflow's own checks report that as a mutable-tag advisory, which is
  the pinning the task asks for.
- `fetch-depth: 0` is needed by the release job only: the gate runs `make check`, which never
  reads a tag, and `scripts/version.sh` tolerates a describe failure.
- A manual run off a tag must pass `--snapshot`, not only `--skip=publish`: a non-snapshot
  `goreleaser release` aborts without a tag. The `args` step picks the flags and writes
  `args=…` to `$GITHUB_OUTPUT`; the `git describe` probe sits inside `if ! …`, so bash's `-e`
  cannot trip on it.
- `--skip=publish` also disables `announce`, because `.goreleaser.yaml` declares no `announce`
  block; no extra skip flag is needed.
- The gate job overrides the workflow-level token with `permissions: contents: read`; the
  workflow stays `contents: write` so the release job can upload.
- `persist-credentials: false` on both checkouts: the release token arrives as the
  `GITHUB_TOKEN` env for the action, not as git credentials.
- Cannot run on a runner from here; a local tagged non-snapshot dry run of the same flags
  produced the four tarballs and `CHANGELOG.md`. The first tag is the end-to-end proof.
- README's "no tags, no packages, no CI" and the `AGENTS.md` table rows are deliberately left to
  `write-the-release-runbook`.
- Committed in b0147b8.
