---
id: cli-init
title: CLI init — create the store skeleton
status: done
priority: 2
tags: [cli]
deps: []
created: 2026-12-05T07:44:50Z
updated: 2026-12-05T15:16:28Z
---

## Context

`docs/usage.md` §5 lists `init`, and every missing-store error says "run atm init", but the
command does not exist yet: `internal/cli` has no `init` case and `validate`/`dispatch` do not
reach `store.Init`. `store.Init` itself is written and tested; only the CLI half is missing.

Found while dogfooding `group-exit`: a scratch directory could not be initialized.

## Acceptance

- [x] `atm init [TITLE] [--title T]` creates `.tasks/index.md` with `kind: project`,
      `status: active` and the H1 from the title, or from the working directory's name.
- [x] An existing index is an error (exit 4) and is never overwritten; nothing is written on
      refusal.
- [x] `--json` prints the new group, and the command appears in `atm help` and `docs/usage.md`.
- [x] Tests drive `cli.Run` with `t.TempDir()` and the injected clock: a fresh directory, an
      existing index, the title fallbacks and `--json`.

## Notes

- `store.Init` falls back to the name of the directory *holding* the store, which is the
  project name for a `.tasks` store but the grandparent for `--dir /path/scratch`. The CLI
  therefore derives the fallback itself (`storeTitle`): the store directory's name, or the
  project directory's when that directory is `.tasks`.
- A title carrying a line break would split the index body's H1 and make the reloaded title
  differ from the one written, so `init` refuses it as a usage error before any write.
- `--json` prints the project group in the `group show` shape, not the `{"dir": ...}` shape
  the usage reference used to promise; §7 was corrected in the same commit.
- Commit: ec30b25
