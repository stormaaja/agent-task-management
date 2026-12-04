---
id: repo-bootstrap
title: Docs routing and Go skeleton
status: done
priority: 1
tags: [docs, build]
deps: []
created: 2026-12-04T12:00:00Z
updated: 2026-12-04T13:20:00Z
---

## Context

The first task: give agents a short routing page and split the docs by audience, so a developer
reads only the development guide and a user reads only the usage reference. Adopt the local dev
cycle proven in `py-stock-trading-system`: `make check` as the gate, a pre-commit hook, a
reviewer sub-agent before the commit, trunk-based work.

## Acceptance

- [x] `AGENTS.md` routes to `docs/development.md` (developing) and `docs/usage.md` (using), and
      carries the short rule list.
- [x] `docs/development.md` covers setup, layout and dependency direction, commands, the task
      cycle, tests, the review checklist, the definition of done and commit conventions.
- [x] `docs/usage.md` is the reference for the store location, the file formats, the CLI, JSON,
      the MCP tools and hand editing.
- [x] `docs/design.md` records why the formats look this way and links to the living reference
      instead of duplicating it.
- [x] Go module, `Makefile` (`build`, `test`, `test-race`, `lint`, `fmt`, `check`,
      `install-hooks`), `.githooks/pre-commit`, `internal/version` and a `cmd/atm` entry point.
- [x] `make check` is green on an otherwise empty tree.

## Notes

- Commits: `bade07d` (Go skeleton, make targets, pre-commit gate) and `b45e231` (docs routing,
  the two guides, the design trim, the phase backlog).
- The docs directory is the split the user asked for: one guide per audience. `usage.md` is the
  contract the CLI is tested against; when a command lands, the doc is already written.
- Duplication was the risk. `design.md` keeps only the reasoning and the invariants; formats and
  commands live in `usage.md` alone.
- Group titles live in the H1, task titles in frontmatter. A frontmatter `title` plus an H1
  trips MD025 in this setup (front matter counts as a top-level heading).
- `make check` is `gofmt -l` + `go vet` + `go test -race`, matching the sibling project's
  `lint + type + test` with the Go toolchain instead of ruff/mypy.
