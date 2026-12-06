---
id: stale-status-lines-in-usage-and-the-project-index
title: Stale status lines in usage and the project index
status: done
priority: 2
tags: [docs]
deps: []
created: 2026-12-06T17:59:15Z
updated: 2026-12-06T18:04:04Z
---

## Context

Both pages still describe the time before the commands landed:

- `docs/usage.md` section 1: "Commands land in phase 1; until a command exists, edit the files
  by hand (the formats below are exactly what the tool reads)."
- `.tasks/index.md` "Status": "phase 1 specified; ... the CLI is next".

Every command the README and the phase's scope list exists and is tested, so both lines are
wrong. The README review that found this pointed at the phase index's exit criterion "AGENTS.md
and design doc kept in sync with behaviour" as the intended cover.

## Acceptance

- [x] `docs/usage.md` opens with what works today, not with what is still to come.
- [x] `.tasks/index.md`'s status line names the current state truthfully.
- [x] No other status line in `docs/` or the indexes claims a command is missing.

## Notes

The project index body was rewritten with `tasks_group_update`, never by hand. The review flagged
`docs/design.md:22-23` ("before the tool exists, the backlog is written by hand") as a tense
that now reads as a live claim; it is rationale, not a status line, and is left for the phase
exit review to judge. The phase's own status moved from `planned` to `active` in the same
commit. Done in 413043e.
