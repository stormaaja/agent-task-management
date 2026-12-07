---
id: give-tasks-next-a-hints-channel
title: Give tasks_next a hints channel
status: done
priority: 2
tags: [cli, design, mcp]
deps: []
created: 2026-12-07T13:17:42Z
updated: 2026-12-07T16:14:05Z
---

## Context

`atm next` prints hints after the tasks: a group with no open tasks ("run atm group review X")
and a task waiting for a verdict (`X: in review — run atm show X`). `tasks_next` returns a bare
array of tasks ([usage §7](../docs/usage.md#7-json-output)), so an agent that reads only the tool
learns neither. Phase 2 sharpened the gap: a task in `review` is deliberately absent from `next`,
so the tool output is silent that the review is waiting.

## Acceptance

- [x] The MCP side can say both things: a group ready for its exit review, and a task in review.
- [x] The shape decision is deliberate and written down. The returned array cannot change under
      an existing client, so the choice is a new field, a new tool, or a documented `_meta`; say
      which in `docs/usage.md` and `docs/design.md`.
- [x] A test through the MCP client shows both hints, and `docs/usage.md` §8 documents the tool.
- [x] Hints stay advisory: they never enter the ready list, so a review task cannot be mistaken
      for work.

## Notes

The CLI's wording is the model: `<group>: no open tasks — run atm group review <group>` and
`<id>: in review — run atm show <id>`.

**The shape: a second read tool, `tasks_hints`.** A field on a task would put a group's hint
where no task is, and wrapping the array in an object breaks every client that parses it today;
`_meta` is the protocol's channel for what the client ignores, so the model would still see
nothing. The tool takes `group?`, narrows like the ready list, and returns one object per hint
(`kind`, `group`, `id?`, `message`), message naming the MCP tool rather than the CLI command.

**One list, two wordings.** `store.Hints(Query)` is the single source for which hints exist and
in what order (groups first, then reviews); the CLI's `printHints` and the MCP tool only word it,
so the surfaces can drift in phrasing but not in content. `GroupsReadyForReview` and
`TasksInReview` stay the primitives both read. A kind neither surface can word is an error on
both (`hint %q: no wording for this kind`) rather than a hint one surface drops and the other
prints with an empty message — the divergence the reviewer flagged before the commit.

`integrations/skills_test.go` pins the tool count, so the two skills gained the row in the same
commit; the server instructions now send a verdict seeker to `tasks_hints` instead of a
`tasks_list` status filter.

**For the group's exit review (R11).** Criterion 1 of `phase-3-polish/index.md` reads "an agent
reading `tasks_next` alone can tell…". The settled shape is a second read tool, so the criterion
holds only through `tasks_next`'s description pointing at `tasks_hints`; the exit review should
state that, or reword the criterion to "an agent that calls `tasks_next` is sent to
`tasks_hints` and learns both", rather than tick a criterion it cannot verify literally.

**Done.** Reviewer sub-agent: `VERDICT: GREEN` (its three non-blocking findings were taken: the
unwordable-kind error, the `tasks_next` assertion moved into the review window, and the §8
wording now names `dropped`). `make check` green. Commit `17e5140`.
