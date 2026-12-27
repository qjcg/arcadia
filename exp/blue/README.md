# blue

`blue` is a [Blood](https://github.com/anomalyco/blood) port
of the `cue` configuration-language tool
([cuelang.org](https://cuelang.org)). It parses CUE files,
evaluates them by unification, and exports finalized data —
the core loop of `cue eval` / `cue export` / `cue fmt` /
`cue vet`, in a single Blood binary with no dependencies
beyond the Blood standard library.

```console
$ printf 'name: "app"\nreplicas: *1 | int\nport: 8080\n' \
    | blue export
{
  "name": "app",
  "replicas": 1,
  "port": 8080
}
```

## Commands

| Command   | Behaviour                                  |
| --------- | ------------------------------------------ |
| `eval`    | Evaluate and print the configuration.      |
| `export`  | Print finalized data (`--out json` default, |
|           | `yaml`, or `cue`).                         |
| `def`     | Print definitions (same output as `eval`). |
| `fmt`     | Format files in place; `--check` lists     |
|           | files that would change.                   |
| `vet`     | Succeed when inputs unify without errors.  |
| `version` | Print the version.                         |

Inputs are `.cue` files, directories of `.cue` files
(sorted), or `-` for stdin. With no inputs, stdin is read.
Multiple files are evaluated as one unified document (their
declarations are concatenated), mirroring CUE packages
loosely. `eval -e <expr>` evaluates an expression against
the document and can be repeated.

## Language subset

- Structs (explicit and implicit `a: b: 1`), lists (open
  lists with `...`), scalars, string interpolation
  (`"\(expr)"`), triple-quoted dedented strings.
- Unification (`&`) with types (`string`, `int`, `uint`,
  `float`, `bool`, `bytes`, `null`, `number`), bounds
  (`>0`, `<=10`, `=~"pattern"`), disjunctions with `*`
  defaults, closed definitions (`#Name`), hidden fields
  (`_name`), optional/required fields (`name?`, `name!`),
  pattern fields (`[string]: int`), `let` declarations,
  and struct embedding.
- Arithmetic `+ - * /` (string concatenation included;
  list addition is an error, as in current CUE),
  comparisons, field access, indexing, and `len()`.
- `package` and `import` clauses parse and are preserved
  by `fmt`.

Exported JSON/YAML matches `cue export` semantically on
the subset (verified against cue v0.18.1); concrete errors
(unification conflicts, closed-field violations, division
by zero, undefined fields) exit 1 with the field path.

## Limitations

`blue` is a subset port, not a CUE implementation:

- No comprehensions (`for`/`if`), user functions, dynamic
  labels, or attribute preservation (`@attr` is parsed and
  dropped by `fmt`; comments are dropped by `fmt`).
- Imports are not resolved: `list.Min` and friends are
  undefined fields. No modules or `cue.mod`.
- Regexes behind `=~` are regex-lite: literals, `[...]`
  classes, `.`, `*`, `+`, `\d\w\s`, `^`/`$` anchors. No
  groups, alternation, or backreferences.
- Numbers are `i64`/`f64` (no arbitrary precision):
  overflow is an error value, not a trap.
- Cyclic references settle as incomplete (`_`) instead of
  a dedicated cycle error.
- Formatting differs cosmetically from `cue fmt`:
  nested structs use braces, floats use shortest form
  (`1000.0` prints as such, not `1e+3`).
- Hidden fields are omitted by `eval` (the `-a`/`--all`
  flag is accepted but has no effect).

## Building

Requires the Blood toolchain (this repo pins it in
`workspace.blood`).

```console
$ task build     # blood build -o bin/blue .
$ task test      # blood test suites
$ task gate      # check + lint + test + build
```

## Conformance corpus

`testdata/conformance/` holds a differential corpus
(296 cases: hand-written seeds for the supported subset,
error-shape goldens, repo examples, and cases harvested
from upstream cue's testscript suite — see `NOTICE`).
`task conformance` runs every case under both `blue` and
the `cue` oracle binary and reports divergences; cases
that track a known parity gap are flagged with the plan
phase that owns them (`docs/parity-plan.md`, Phase 0).
`task conformance:strict` fails on *unexpected*
divergences only. `task harvest` regenerates the corpus
from the upstream module cache (`CUE_MOD` overrides it).
