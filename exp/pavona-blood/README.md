# pavona-blood

A template engine for Go projects written in
[Blood][blood], ported from the Go original in
[`exp/pavona`](../pavona): point it at a template
directory (or use a built-in), answer a few questions,
and get a fully hydrated project in seconds.

```sh
pavona-blood new tool my-cli
pavona-blood new lib my-lib -q
pavona-blood new pavona my-template -q
pavona-blood new /path/to/my-template project
pavona-blood list
```

## Commands

| Command                 | Description |
| ----------------------- | ----------- |
| `new <template> [name]` | Create a project from a template |
| `list` (`ls`)           | List built-in templates |

The optional positional `name` sets the project name
and output directory, so `pavona-blood new app
fooapp` creates `fooapp/`. The `new` command also
accepts `--output` (`-o`), `--name` (`-n`), and
`--quiet` (`-q`). Resolution order matches the Go
original: built-in, exact path with `config.cue`,
then `$XDG_DATA_HOME/pavona/templates/<name>/`.

## How it works

- `config.cue` is read by a small CUE-subset parser
  (`config.blood`) covering exactly the shape Pavona
  templates use: freeform `string` variables, choice
  disjunctions of quoted literals, `*` defaults, `?`
  optionality, and `//` doc comments as prompts.
  Variables are prompted in name order, as in Go.
- `.tmpl` files and path names are rendered by a
  `text/template` subset (`render.blood`):
  `{{.field}}`, `{{.field | sanitize}}`,
  `{{sanitize .field}}`, `{{ printf "%q" .field }}`,
  and `{{-`/`-}}` trim markers, with Go's
  `missingkey=error` behavior. Other files are copied
  byte-for-byte; the root `config.cue` is never
  written out.
- Blood has no embed facility, so the eight built-in
  templates are compiled into generated Blood source
  (`templates.blood`) from `exp/pavona/templates` —
  the single source of truth stays with the Go
  trees. Regenerate after changing them with
  `task templates:sync` (runs the Blood generator in
  `scripts/gen_templates.blood`). Registry metadata
  mirrors `templates_embed.go` (descriptions, synthetic
  `.gitignore.tmpl` files, empty directories, and
  the `all:`-prefix dotfile rule for `monorepo-go`).

## Scope

Differences from the Go original are deliberate and
small:

- Interactive prompting is line-wise on stderr
  (choices are numbered; blank takes the default) in
  place of the Huh form widgets. It also works with
  piped stdin, where the Go form cannot run. `-q`
  behaves identically.
- `config.cue` supports the documented subset above,
  not arbitrary CUE evaluation.
- The `completion` script command is not ported (the
  hidden `__complete` protocol is answered, so shell
  completion wiring still works). Its help text is.
- Output paths are canonicalized (`resolve`), so the
  `Created project at …` line names the absolute,
  link-resolved directory.

Hydrated output for every built-in template in
quiet mode is byte-identical to the Go binary's at
the same project name.

## Setup

Install Blood, then put it on your PATH (see the
[Blood releases][releases]):

```sh
blood --version   # blood 0.0.23
```

Needs Clang 16+; see the [Blood guide][guide] for
platform details.

## Build, test, run

```sh
cd exp/pavona-blood
task build          # binary at bin/pavona-blood
task build-static   # static musl binary (needs musl sysroot)
task test           # blood test
task check          # blood check
task lint           # blood lint
task templates:sync # regenerate templates.blood
task new -- tool my-cli -q
```

Without `task`, the same goes through `blood`
directly: `blood build -o bin/pavona-blood .`.

## License

Part of the Arcadia project; see the repository LICENSE.

## Link references

[blood]: https://github.com/anomalyco/blood
[guide]: https://github.com/anomalyco/blood/blob/main/docs/guide/README.md
[releases]: https://github.com/anomalyco/blood/releases
