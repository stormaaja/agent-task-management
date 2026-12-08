# atm — agent task management

`atm` keeps a project's backlog as Markdown files in `.tasks/`, grouped in folders that each
carry their own spec. A small Go binary and an MCP server read and write those files; git is the
database. That is the point: a task is a diffable file that a human can read and an agent can
edit through the same tools, with no daemon, no account and no lock-in.

## Quick start

Install a release build, either from the tarball (no toolchain; `linux`/`darwin`, `amd64`/`arm64`)
or with Go 1.27+:

```sh
# Tarball: swap linux_amd64 for the asset that matches your machine.
base=https://github.com/stormaaja/agent-task-management/releases/download/v0.1.0
curl -LO "$base/atm_0.1.0_linux_amd64.tar.gz" -LO "$base/checksums.txt"
sha256sum -c checksums.txt --ignore-missing
tar -xzf atm_0.1.0_linux_amd64.tar.gz atm
install -m 755 atm /usr/local/bin/atm   # sudo, or ~/.local/bin on PATH, if needed

# Or install the module at the tag.
go install github.com/stormaaja/agent-task-management/cmd/atm@v0.1.0
```

The tarball build reports its version, commit and build date; `go install` reports the version
alone. [Usage §1](docs/usage.md#1-getting-started) has the details, including how the two paths
differ.

Working on `atm` itself: clone the repository, then `make install` (or `make build` and run
`./atm`) with Go 1.27+.

Then, in a project:

```sh
cd ~/my-project
atm init
atm group new phase-1 --kind phase --title "Phase 1 — Foundation"
atm new "First task" --group phase-1 --tag store
atm next
```

Agents read and write the same backlog through the MCP server, `atm mcp` on stdin/stdout.

## Docs

- [Usage](docs/usage.md) — folder layout, file formats, CLI reference, MCP tools.
- [Development](docs/development.md) — setup, the task cycle, the commands, the definition of
  done.
- [Design](docs/design.md) — why the formats and folders look like this.

## Status

Phases 1 (MVP), 2 and 3 are done: the store, the CLI (`init`, `new`, `show`, `list`, `search`,
`update`, `move`, `rm`, `next`, `group`, `index`, `check`, `mcp`, `version`), the MCP server and
the backlogs under [`.tasks/`](.tasks/index.md) work today, `review` is a task status of its own,
and the next-step hints have their own channel. Phase 4 turns that into a release: `atm version`
names the version, commit and build date, and `v0.1.0` is the first tag — it publishes four
tarballs plus `checksums.txt` to
[GitHub Releases](https://github.com/stormaaja/agent-task-management/releases), and the install
lines above are what it publishes. The build is `.goreleaser.yaml`, the publish is
`.github/workflows/release.yml`, and the publish runs only on a tag. The gate stays local —
`make check` plus a reviewer reading the diff.
