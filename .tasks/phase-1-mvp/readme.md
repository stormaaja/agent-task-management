---
id: readme
title: README front page
status: done
priority: 3
tags: [docs]
deps: [repo-bootstrap]
created: 2026-12-04T13:05:00Z
updated: 2026-12-06T17:59:30Z
---

## Context

The README is the first thing a human reads. It should say what `atm` is, show the 30-second
version, and link the guides — not restate them.

## Acceptance

- [x] One paragraph: what `atm` is and why files instead of a database.
- [x] A short quick start: install, `atm init`, create a group and a task, `atm next`.
- [x] Links to `docs/usage.md`, `docs/development.md` and `docs/design.md`.
- [x] A status line that matches reality (phase 1, what works today).
- [x] No command that does not exist yet.

## Notes

The review caught three things, all applied: "no server" contradicted the MCP server sentence
(now "no daemon"), the quick start now names Go 1.27+ and `~/go/bin` on `PATH`, and the stale
status lines elsewhere are their own task. Done in ecf0358.
