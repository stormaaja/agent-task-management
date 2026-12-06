---
id: stale-status-lines-in-usage-and-the-project-index
title: Stale status lines in usage and the project index
status: doing
priority: 2
tags: [docs]
deps: []
created: 2026-12-06T17:59:15Z
updated: 2026-12-06T17:59:37Z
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

- [ ] `docs/usage.md` opens with what works today, not with what is still to come.
- [ ] `.tasks/index.md`'s status line names the current state truthfully.
- [ ] No other status line in `docs/` or the indexes claims a command is missing.
