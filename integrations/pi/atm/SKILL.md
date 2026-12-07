---
name: atm
description: A file-based task manager for agents and humans, whose backlog is Markdown in .tasks/ and whose state is read and written with the atm MCP tools. Use when a repository has a .tasks/ directory, when the user asks what to work on next, when picking up, claiming, updating or closing a task, or when a change needs recording as a task.
---

# atm

`atm` keeps a project's backlog as files: `.tasks/index.md` is the project, one folder per group
with its own `index.md` spec, and one Markdown file per task. Git is the database. The MCP tools
read and write those files; nothing is hidden in a service, so a CLI command and a tool call see
the same state.

Prefer the `atm` MCP tools over shell commands when they are available. Don't edit task files by
hand unless the tool is missing and the user asks for it.

## Tools

| Tool | What it does |
| ---- | ------------ |
| `tasks_list` | List tasks by group order then id; filter by `group`, `status`, `tags`, `priority`, `limit` |
| `tasks_search` | Keyword search, best match first, every keyword must match; filter like `tasks_list` |
| `tasks_get` | One task, including its body — read it before changing it |
| `tasks_add` | Create a task; the id is the slug of the title unless given |
| `tasks_update` | Change only the fields you name, including `add_tags`/`add_deps` |
| `tasks_move` | Move a task to another group, keeping its id |
| `tasks_rm` | Delete a task; refused while another task depends on it, unless `force` |
| `tasks_next` | Ready tasks: todo, every dependency done, by priority; filter by `group`, `tags` |
| `tasks_hints` | What `tasks_next` cannot offer: a group waiting for its exit review, a task waiting for a verdict |
| `tasks_groups` | Groups under a parent, with their task counts |
| `tasks_group_add` | Create a group and its index skeleton |
| `tasks_group_get` | One group's index: spec, exit criteria and task table |
| `tasks_group_update` | Change a group's title, order or body; only the fields you name |
| `tasks_group_status` | Set a group's status: planned, active or dropped; a done group reopens as active |
| `tasks_group_review` | Open a group's next exit review, once its tasks are closed |
| `tasks_group_close` | Close a group once its tasks, review and criteria allow it |
| `tasks_index` | Regenerate the managed index tables |
| `tasks_check` | Validate the store and report every finding |

A tool error is the answer to read, not a crash: it names the unknown id, the taken id or the
empty update.

## Workflow

1. **Read the group first.** `tasks_groups` lists them; `tasks_group_get` returns one group's
   `index.md` — the spec, the scope and the *exit criteria*, the contract its tasks serve.
2. **Pick one task.** `tasks_next` is the ready queue; if two look equally good, ask the user.
3. **Claim it before working.** `tasks_update` with `status: "doing"`. Never hold two tasks.
4. **Do the work.** Read the task's body first; it holds the context, the acceptance criteria
   and the notes earlier agents left.
5. **Leave the trail.** Append what you learned to the task's `## Notes` heading with
   `tasks_update`, and keep the rest of the body intact. Durable, non-obvious findings belong in
   the task, not in a separate store.
6. **Close it.** `status: "done"` only when every acceptance box is met; tick the boxes in the
   body in the same update. A finished task that waits for someone else's verdict is set to
   `review` instead: it leaves `tasks_next`, so `tasks_hints` names it again.
7. **Validate structural changes.** `tasks_check` after adding, moving or bulk-editing tasks. It
   reports duplicate ids, unknown statuses, missing dependencies, cycles, stale index tables and
   `done` tasks whose acceptance boxes are unchecked.

## Status vocabulary

- `todo` — ready to be picked.
- `doing` — someone is working on it; that someone is you.
- `review` — finished, waiting for a verdict; open, but not ready work, so `tasks_next` skips it.
- `blocked` — waiting on something else; say what, in the body.
- `done` — the acceptance criteria are met.
- `dropped` — deliberately not done; say why, in the body.

A group is not closed by flipping its status. `tasks_group_status` sets `planned`, `active` or
`dropped`, and reopens a `done` group as `active` when its scope comes back; `done` belongs to
`tasks_group_close`. Every task must be `done` or `dropped`, the newest exit-review task must be
`done`, and every checkbox under the group's `## Exit criteria` must be checked; `tasks_check`
reports a group whose status contradicts that. Open the next exit review with
`tasks_group_review` once the tasks are closed, then close the group with `tasks_group_close`,
which refuses and names every missing piece instead of writing.

## Dogfooding this repository

This repository is its own first user: `.tasks/phase-1-mvp/` holds the MVP backlog. When a change
needs something the plan did not foresee, create a task for it with `tasks_add` and mention the
task id in the commit body, instead of fixing it silently inside the current change. Regenerate
the index tables with `tasks_index` after a structural edit, never by hand inside the
`<!-- atm:... -->` markers.
