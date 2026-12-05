---
id: cli-init
title: CLI init — create the store skeleton
status: doing
priority: 2
tags: [cli]
deps: []
created: 2026-12-05T07:44:50Z
updated: 2026-12-05T15:08:33Z
---

## Context

`docs/usage.md` §5 lists `init`, and every missing-store error says "run atm init", but the
command does not exist yet: `internal/cli` has no `init` case and `validate`/`dispatch` do not
reach `store.Init`. `store.Init` itself is written and tested; only the CLI half is missing.

Found while dogfooding `group-exit`: a scratch directory could not be initialized.

## Acceptance

- [ ] `atm init [TITLE] [--title T]` creates `.tasks/index.md` with `kind: project`,
      `status: active` and the H1 from the title, or from the working directory's name.
- [ ] An existing index is an error (exit 4) and is never overwritten; nothing is written on
      refusal.
- [ ] `--json` prints the new group, and the command appears in `atm help` and `docs/usage.md`.
- [ ] Tests drive `cli.Run` with `t.TempDir()` and the injected clock: a fresh directory, an
      existing index, the title fallbacks and `--json`.
