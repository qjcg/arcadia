# Bloodgates (external gate)

[bloodgates] is a craftsmanship gate written in [Blood]:
it auto-detects the project type, runs the language checks
and tests, and adds built-in CRAP, DRY, mutation, and git
diff gates. It is an external tool: Arcadia does not vendor
its source. The Taskfile builds it from source at a pinned
upstream tag and installs the binary outside the repo.

## Install

```sh
go tool task install:bloodgates
```

Needs `blood` and network access. The install clones the
tag named by `V_BLOODGATES` in the root Taskfile, verifies
the tag still points at `V_BLOODGATES_COMMIT`, then runs
`blood check`, `blood test`, and `blood build` upstream.
The binary lands in `~/.local/bin` (override with
`BLOODGATES_INSTALL_DIR`). Currently pinned to
[`v0.1.0`][tag]. Upstream publishes no release tarballs
yet; when it does, switch the install to the verified
tarball instead of building from source.

## Run the gate

```sh
go tool task gate:bloodgates            # changed files only
go tool task gate:bloodgates -- --all   # full-tree audit
go tool task gate:bloodgates -- --json  # machine output
```

Args after `--` pass through to the binary. The task
pre-seeds `--no-mutate`: live mutation testing rewrites
source files in place (restoring them afterwards), which
is a poor default inside the monorepo. Run the installed
`bloodgates` binary directly if you want live mutation.
On a dirty tree the default scope is the changed files;
on a clean tree it audits every tracked file.

## Relation to existing gates

Lefthook, golangci-lint, and `task lint:crap` stay the
authoritative gates. bloodgates is an additional lens:
its CRAP/DRY/diff checks cover languages and diffs the Go
tooling does not, and `--json` suits agents and CI. It
may duplicate `go vet`/`go test` runs; that is accepted
for an opt-in gate.

## CI

The `Bloodgates` workflow runs `gate:bloodgates -- --all`
on pull requests and pushes to `main`. It is advisory
(`continue-on-error`): a full-tree audit flags legacy
CRAP/DRY debt that predates this integration. Drop
`continue-on-error` once a full run is green; local
dirty-tree runs are the enforced path until then.

## Updating the pin

Bump `V_BLOODGATES` and `V_BLOODGATES_COMMIT` in the root
Taskfile to the new upstream tag and its commit, then
re-run `install:bloodgates` and dogfood the new binary
with `gate:bloodgates -- --all --json` before committing.

## Removing bloodgates

Delete the two Taskfile tasks and their vars, the
`Bloodgates` workflow, and this doc. Nothing in the repo
depends on the installed binary.

## Link references

[blood]: https://github.com/anomalyco/blood
[bloodgates]: https://github.com/johnsonav1992/bloodgates
[tag]: https://github.com/johnsonav1992/bloodgates/releases/tag/v0.1.0
