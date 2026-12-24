# sv

**One repo, many versions, zero friction.**

`sv` is a semantic versioning tool built for monorepos. It extends the
core philosophy of `svu` by introducing path-based tagging, allowing
you to manage independent versions for multiple modules within a
single repository.

## Key Features

- **Path-Scoped Discovery**: Automatically detects module boundaries and filters tags by path (e.g., `x/slidesdeck/v2.3.1`).
- **Conventional Commits**: Uses your commit history to determine the next major, minor, or patch version.
- **Monorepo Ready**: Designed to work from the root of a large repository or deep within a module subdirectory.
- **`svu` Compatible**: Familiar CLI patterns for a seamless transition.

## Multi-Module Repositories

In a Go monorepo (a repository containing multiple `go.mod` files), each module must be tagged and versioned independently. To associate a tag with a specific module, Go uses path-based tagging (e.g., `x/slidesdeck/v1.2.3`). `sv` automates this process by detecting module boundaries and applying the correct path prefix to tags.

For more information, see the [official Go Wiki on Multi-Module Repositories](https://go.dev/wiki/Modules#faqs--multi-module-repositories).

## Quickstart

### View current version for a module
```bash
# Inside a module directory
sv current
```

### Calculate next version
```bash
sv next
```

### Calculate and tag
```bash
# Print next version and create an annotated git tag
sv next --tag

# Custom tag message via Go template
sv next --tag --tag-format 'release {{ .Version }}'

# Available template fields: {{ .Version }}, {{ .Module }},
# {{ .Major }}, {{ .Minor }}, {{ .Patch }}, {{ .Prefix }}
```

### Dry-run tagging
```bash
# Print the git command that would be executed
sv next --tag --dry-run
```

### Recursive discovery
```bash
# From the repository root
sv next --all
```

### Excluding modules
```bash
# Skip one or more modules when operating on all of them
sv next --all --exclude exp/roubaix

# Exclude is repeatable and accepts comma-separated values
sv next --all --exclude exp/roubaix --exclude cmd/sv
sv current --all --exclude exp/roubaix,cmd/sv
```
The `--exclude` flag is available on `next`, `current`, `bump`, and `changelog`. It
matches the module's repo-relative path (e.g. `.` or `exp/roubaix`) — either as an
exact module path or as a directory subtree prefix that prunes every module beneath
it (e.g. `--exclude skills` excludes all modules under `skills/`). It takes
precedence over `--path` and `--all`.

A repo-root `.svignore` file provides the same exclusion without any
flag, so ignored trees are skipped however `sv` is invoked — a bare
`sv next --all`, an explicit `--path`, or from inside the module
itself. One repo-relative path per line; blank lines and `#` comments
are ignored, and a trailing or leading `/` is optional:

```text
# imported examples: fixtures, not release modules
agents/
```

`--exclude` flags and `.svignore` entries combine. Ignored modules
never produce versions, tags, or changelogs.

## Documentation

Full documentation is available in the [docs](./docs) directory:
- [Elevator Pitch](./docs/PITCH.md)
- [PRD](./docs/PRD.md)
- [SRS](./docs/SRS.md)
- [PR-FAQ](./docs/PR-FAQ.md)
- [Sequence diagram](./docs/sequence.d2) — `sv next` flow (D2
  source; `task docs:sequence` in this directory builds the
  SVG and PNG renders in `docs/`)

## Automation

### GitHub Actions
Automate tagging on merge to `main` with `sv next --all --tag`:

```yaml
- name: Auto Tag Modules
  run: |
    sv next --all --tag
    git push --tags
```

For custom tag messages:

```yaml
- name: Auto Tag Modules
  run: |
    sv next --all --tag --tag-format 'release {{ .Version }}'
    git push --tags
```

### Lefthook
You can use `sv` with `lefthook` to alert developers of pending version bumps before pushing:

```yaml
# lefthook.yml
pre-push:
  commands:
    sv-check:
      run: sv next --all
```
