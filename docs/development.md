# Development

How to work in this repository. For the file formats, the CLI reference and the MCP tools, see
[usage](usage.md); for the reasoning behind them, see [design](design.md).

## 1. Setup

Go 1.27 or newer, and `git`.

```sh
git clone https://github.com/stormaaja/agent-task-management
cd agent-task-management
make install-hooks   # git config core.hooksPath .githooks
make check           # the same gate the pre-commit hook runs
```

No CI on pushes or pull requests. The gate is local and has two halves: the mechanical
`make check` and the reviewer sub-agent that reads the diff before the commit. A release is the
one exception: `.github/workflows/release.yml` runs `make check` on the tagged commit before
GoReleaser publishes.

## 2. Layout and dependency direction

```text
cmd/atm/            main: flags, os.Exit, wiring
internal/cli/       commands, flags, output; calls the store
internal/store/     resolution, parsing, writing, index blocks, validation
internal/mcpserver/ MCP tools over the store
internal/version/   version reporting
```

Imports point downwards only: `cmd` → `cli`/`mcpserver` → `store`. `store` imports neither CLI
nor MCP. A package that needs a shared JSON shape defines it where the shape lives.

## 3. Commands

| Command | What it does |
| ------- | ------------ |
| `make build` | build `./atm` with the version, commit and build date |
| `make install` | `go install ./cmd/atm` with the same identity |
| `make test` | `go test ./...` |
| `make test-race` | `go test -race ./...` |
| `make lint` | `gofmt -l .` (must print nothing) and `go vet ./...` |
| `make fmt` | format the tree |
| `make check` | lint + test-race + `atm check`; the commit gate |
| `make tasks-check` | `atm check` against this repository's own `.tasks` |
| `make install-hooks` | point git at `.githooks` |
| `make release-check` | validate `.goreleaser.yaml` offline |
| `make release-snapshot` | build the four tarballs and `checksums.txt` into `dist/` |

The two release targets need GoReleaser v2.20 or newer and are not part of `make check`: most
contributors never run them, and the gate stays free of build tooling. `make release-snapshot`
runs the same config a tag runs, without a network and without pushing anything.
`.github/workflows/release.yml` is the one workflow and sits beside them: a gate job runs
`make check`, then GoReleaser publishes; `workflow_dispatch` runs the same build with
`--skip=publish` (a snapshot when the ref is not exactly a tag), so the workflow can be exercised
before the first tag exists.

`make check` is the only gate. It lints, runs the tests under the race detector and validates
this repository's own `.tasks` with `atm check`, so a stale index blocks the commit. If it is
red, the commit is blocked — fix the tree, or split the work until it is green.

## 4. Working a task

The backlog is worked through the `atm` MCP tools (`tasks_*`); the files under `.tasks/` are not
edited by hand. The tools are listed in [usage](usage.md#8-mcp-server).

1. **Pick.** `tasks_next`. Ask if two look equally good.
2. **Read.** The group's `index.md` for the spec, then the task body with `tasks_get`. Read
   `docs/usage.md` when the change touches formats or commands.
3. **Claim.** `tasks_update` with `status: doing`, in the same commit that starts the work.
   Never claim two tasks.
4. **Stay on `main`.** `git pull --rebase`, then commit small green steps straight to `main`.
   No branches, no merges, no force-push. If the work cannot be split into green commits, the
   task is too big — split it with `tasks_add` and point each part at its predecessor with
   `tasks_update` and `add_deps`.
5. **Implement TDD (R2).** Failing test → minimal implementation → refactor. Keep the diff
   scoped; an unrelated cleanup is its own task.
6. **Verify.** `make check`, plus the task's own acceptance commands.
7. **Review (R5).** Launch a read-only reviewer sub-agent with the diff base, the acceptance
   criteria from the task and the checklist in §6. `make check` is green *before* the review
   starts; fix or argue every blocking finding and review again.
8. **Commit.** Conventional Commits, task id in the body, for example
   `feat(store): parse task frontmatter` with `Refs: task-format`.
9. **Close.** `tasks_update` with `status: done`; `tasks_index` refreshes the table. If that was
   the group's last open task, the group's exit review verifies the index's criteria before the
   group itself is closed.
10. **Leave the trail.** Durable, non-obvious findings go into the task body under `## Notes` —
    not into a new task and not into a separate notes store. The next agent reads them there.

## 5. Tests

- Table-driven, through public APIs: the CLI is tested by calling `cli.Run` with `t.TempDir()`
  and an injected environment (clock, `ATM_DIR`, working directory).
- No network, no real home directory, no sleeps.
- Deterministic output: sorted lists, RFC 3339 UTC timestamps from the injected clock.
- A bug fix starts with a regression test that reproduces the bug.
- Coverage is not a target; a behaviour without a test is.

## 6. Review checklist

The standard a change is judged by before it is committed. `make check` runs the mechanics; the
reviewer reads for the rest.

1. **Scope**: does the diff do only what the task says? Unrelated changes need their own task.
2. **Tests**: is there a test for every behaviour change, and would it fail without the change?
3. **Determinism**: any map-order output, any `time.Now()` outside the injected clock, any
   unsorted listing?
4. **Safety**: are writes atomic (temp file + rename)? Does a partial failure leave the store
   consistent? Are errors loud and specific?
5. **Filesystem**: does anything touch a path outside the resolved store or a temp dir?
6. **Docs**: formats, commands or flags changed → `docs/usage.md` changed in the same commit.
7. **Secrets**: no tokens, no personal paths, no large binaries.
8. **Task hygiene**: the task's acceptance criteria are met and marked, its status updated.
9. **Trail**: did the task teach something durable? It belongs in the task's `## Notes`.
10. **Visibility**: every new source file is tracked by git or untracked and not ignored.

The reviewer reports findings with `file:line` evidence, marks each **blocking** or not, and
ends with one line:

```text
VERDICT: GREEN
VERDICT: BLOCKED
```

Blocked means fix or argue in writing, then review again. An item that never finds anything is
a candidate for deletion with the reason recorded — not for silent ignoring.

## 7. Definition of done

- [ ] The task's acceptance criteria are met, one by one, and marked in its body.
- [ ] New or changed behaviour has tests; `make check` is green.
- [ ] `docs/usage.md` updated when a format, command or flag changed.
- [ ] No secrets, no personal paths, no large binaries committed.
- [ ] Reviewed before the commit: `VERDICT: GREEN`.
- [ ] The task is `done` and the index refreshed, both through the tools; the commit SHA noted
      in the task body.
- [ ] A group is `done` only after its exit review is `done` and its exit criteria are checked.

## 8. Commits

Conventional Commits: `type(scope): description`, imperative, lowercase, no trailing period.

- Types: `feat`, `fix`, `perf`, `refactor`, `test`, `docs`, `build`, `ci`, `style`, `chore`,
  `revert`.
- Scopes: the package or area the change touches — `store`, `cli`, `mcp`, `docs`, `build`,
  `tasks` are the usual ones; a page (`readme`, `usage`) or a package name is fine when it says
  more than the short list does.
- One logical change per commit; the body carries `Refs: <task-id>` and, when a dependency,
  option or behaviour needed explaining, the reason.
- A breaking change is `feat(cli)!: ...` or a `BREAKING CHANGE:` footer.

## 9. Repository hygiene

- `.tasks/` is committed, including the index tables. The managed blocks are generated; hand
  edits inside them are overwritten and `tasks_check` reports them as stale.
- Generated binaries (`/atm`) stay untracked.
- Vendored code and large fixtures are not committed.

## 10. Release

A release is a tag, and the tag is the version: no `VERSION` file, no constant to bump.
`.github/workflows/release.yml` runs `make check` on the tagged commit and then GoReleaser, which
builds the four tarballs and `checksums.txt` from `.goreleaser.yaml` and publishes them on GitHub
Releases. Tags are cut by hand — a tag is a judgement about what changed.

### Before the tag

1. `make check` is green on `main`, and the tree is clean.
2. `make release-check` validates `.goreleaser.yaml` (needs GoReleaser v2.20+).
3. `make release-snapshot`, unpack one tarball and run `atm version` on the binary. The version
   line is a placeholder (`0.0.0-SNAPSHOT-<sha>` or similar) — the tag supplies the real one —
   so check that `commit:` matches `git rev-parse --short HEAD` and `built:` is today.
4. Read the changelog once: `git log --oneline` since the last tag, or all of history for the
   first release. The snapshot does not generate one; on the tag, GoReleaser turns those subjects
   into the release body, so a misleading subject is worth rewording now or explaining in the
   release body.

### Choosing the version

| Change since the last tag | Bump |
| ------------------------- | ---- |
| `feat` | minor |
| `fix`, or anything that only repairs behaviour | patch |
| a breaking change while the major is `0`, marked `!` or `BREAKING CHANGE:` | minor |
| a breaking change after `1.0.0` | major |

`1.0.0` is not promised in advance: it is tagged when the CLI, the formats and the MCP tool set
have stopped moving. The tag carries a `v`, the binary reports the version without it.

### The tag

```console
$ make check
$ git tag -a v0.1.0 -m v0.1.0
$ git push origin v0.1.0
```

The push starts the workflow: the gate job runs `make check` again on the tagged commit, then the
release job builds with `fetch-depth: 0` so the changelog can see the tags, and publishes. Both
jobs set `init.defaultObjectFormat=sha256` before checkout: this repository uses the SHA-256
object format, and `actions/checkout` would otherwise initialise a SHA-1 workspace that cannot
fetch from it. A
`workflow_dispatch` run never publishes — it runs the same build with `--skip=publish`, and a
snapshot when the ref is not a tag — so the workflow can be exercised before the first release.

A published release is immutable. A broken artifact is fixed by a new patch tag, never by moving
or deleting the tag: the checksum in a bug report must keep meaning one build.
