---
id: write-the-release-runbook
title: Write the install page and the release runbook
status: doing
priority: 2
tags: [docs, release]
deps: [publish-on-a-tag]
created: 2026-12-08T07:35:51Z
updated: 2026-12-08T16:04:47Z
---

## Context

Once the workflow exists, the knowledge of *when* to tag and what a tag means lives nowhere.
`docs/design.md` §13 fixes the rules — pre-1.0 semver, the tag is the version, a published
release is immutable — and `docs/usage.md` §1 still opens with `atm init` on the assumption that
the reader already cloned. The runbook and the install line are the reader's entry point, so they
are written in the same phase that makes them true.

## Acceptance

- [ ] `docs/usage.md` §1 opens with the two supported install paths in the order a stranger needs
      them: the release tarball for their OS/arch (download, `sha256sum -c checksums.txt`,
      `tar -xzf`, move onto `PATH`) and `go install
      github.com/stormaaja/agent-task-management/cmd/atm@<tag>` with "Go 1.27+"; `make install`
      stays documented as the path for someone working on `atm` itself.
- [ ] The two paths are honest about the difference in what they report: the tarball prints the
      version, the commit and the build date, `go install` prints the version alone, and the page
      says so instead of implying one build.
- [ ] `docs/usage.md` §5's `version` row matches what `atm version` prints.
- [ ] `docs/development.md` gains a Release section: the pre-tag checklist (`make check` green on
      `main`, `make release-check`, a snapshot artifact run by hand, the changelog read once), the
      bump rules as a table (`feat` → minor, `fix` → patch, breaking → minor before `1.0.0` and
      said out loud), the `git tag -a v0.1.0 -m v0.1.0` command, what the workflow does after the
      push, and the rollback rule (a new patch tag; a published tag is never moved or deleted).
- [ ] `README.md`'s Quick start and Status stop saying "No release yet" and name both install
      paths; the Status paragraph says what has shipped since.
- [ ] The `AGENTS.md` "Where things are" table gains the rows this phase introduces —
      `.goreleaser.yaml`, `.github/workflows/release.yml`, `dist/` — and its "Which guide to read"
      row points at the active phase's `index.md` instead of phase 1's, so the next agent finds
      them without searching, and every page names the config and the workflow by path.
- [ ] `make check` is green and `atm check` reports no findings.

## Notes
