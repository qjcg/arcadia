# blue parity plan: path to upstream `cue` parity

Status: plan only; no work started beyond the v0.1.0 subset
(commit `05632f8f`). Parity target is pinned to **cue
v0.18.1** ([cuelang.org/go]), the version in this repo's
Go tool directives.
Upstream moves: re-pin deliberately per release, and pull
graduated experiments in with the pin that stabilises them.

"Feature parity" means observable behaviour parity on a
conformance corpus — same stdout, stderr shape, exit codes,
and files written — not the same internal architecture.
CUE's evaluator, loader, and registry are simply out of
scope as designs to copy; `blue` must reach the same
results through Blood's ownership model.

Sizes below are relative (S/M/L/XL) for one focused
agent/human session-series each, not calendar estimates.

## Where blue stands today

| Area       | Today (`blue` v0.1.0)      | Gap to upstream          |
| ---------- | -------------------------- | ------------------------ |
| Commands   | eval, export, def, fmt,    | cmd, get, import, mod,   |
|            | vet, version, help         | trim, fix, lsp, login,   |
|            |                            | completion               |
| Language   | structs, lists, unify,     | comprehensions, aliases, |
|            | bounds, disjunctions,      | dynamic labels, logic    |
|            | patterns, let, embed       | ops, close()             |
| Numbers    | i64 / f64                  | arbitrary-precision      |
|            |                            | decimal                  |
| Stdlib     | `len()` only; regex-lite   | 33 stdlib packages       |
| Packages   | files concatenated;        | modules, imports, tags,  |
|            | imports parsed, unresolved | embed, qualifiers        |
| Formats    | .cue in; JSON/YAML/CUE out | JSON/YAML/TOML/INI/      |
|            |                            | textproto/PB in and out  |
| Errors     | first bottom, field path,  | positions, all-errors,   |
|            | no source positions        | upstream message texts   |

## Binding constraints (read first)

These shape every phase; several are Blood-specific.

1. **No function values.** Blood closures are second-class
   and cannot be stored in values. Upstream stdlib and
   `tool/*` functions therefore cannot be modelled as CUE
   function values. `blue` needs a native dispatch table:
   package-qualified names (`list.Sort`, `strings.Join`)
   resolve to registered Blood handlers at call time.
   The experimental CUE `functions` feature (native CUE
   function bodies) is the hard case; see Phase 4.
2. **The evaluator must be replaced, not extended.**
   Today's fixpoint rounds (previous-round sibling values)
   cannot express conditional fields, disjunction
   comprehensions, or lazy optional references, and cycles
   silently settle as `_`. Phase 1 replaces it with
   demand-driven (lazy, memoised) field evaluation with
   explicit cycle detection. Everything else depends on
   this; it is the highest-risk item in the plan.
3. **Numbers are a breaking refactor.** `Value.Int` and
   `Value.Float` permeate unify/arith/print. Arbitrary
   precision (upstream prints `10 / 3` to 28 significant
   digits, keeps `1.10 + 2.20 = 3.30`) needs one decimal
   type (sign, coefficient limbs, exponent) carrying an
   int/float kind tag, because `1 & 1.0` still conflicts.
4. **Positions are invasive.** Tokens and AST nodes carry
   no spans today, so no error can cite `file:line:col`.
   Threading spans through lexer/parser/evaluator is
   mechanical but touches every file; do it before the
   evaluator rewrite so errors survive it.
5. **Upstream is [Apache-2.0][].** Porting `.cue` declarations
   or testdata from cuelang.org/go is permitted with
   attribution: add a `NOTICE` file in `exp/blue` before
   copying any upstream material.
6. **Blood runtime budgets.** Deep recursion, quadratic
   scans, and map hash behaviour under adversarial keys
   are real constraints for comprehensions over large
   inputs and for registry/manifest parsing.

## Phase 0 — Conformance harness (do first)

Nothing below is verifiable without an oracle, and the
fixpoint evaluator must be replaced against evidence.

- **0.1 Differential runner (S).** A script under
  `exp/blue/scripts/` runs both `cue` and `blue` on corpus
  cases (files in, argv, stdin) and diffs exit code,
  stdout, normalised stderr (paths/versions masked), and
  files written. Wire it as a task; failures list, not gate.
- **0.2 Harvest corpus (M).** Convert upstream testdata
  (the Go module ships ~944 `*.txtar` files under
  `internal/` plus per-package `pkg/*/testdata`) into
  corpus cases tagged by feature (`lang/`, `fmt/`, `mod/`,
  `stdlib/list/`, …). Start from the subset `blue` claims
  today so regressions are visible from day one.
  Acceptance: ≥200 cases; the current subset mostly green.
- **0.3 Error-shape corpus (S).** Golden cases for common
  failures (conflicts, closed fields, undefined fields,
  cycles) recording upstream's `path:line:col` format.
  Acceptance: feeds 1.1 and 1.3 acceptance tests.

Phase 0 status — done: runner at `scripts/conformance.blood`,
corpus at `testdata/conformance/` (296 cases: 41 seeds,
15 error-shape goldens captured from live cue, 4 repo
example cases, and the rest harvested from 94 upstream
testscript files by `scripts/harvest.blood`). First run
found and fixed small divergences (JSON indent, eval
display layout, triple-string trailing newline, `-e`
comments, `fmt --check` stdout); every remaining mismatch
is flagged known-gap with its owning phase. The `lang`
seed tag (the claimed subset) is 22 pass / 1 unexpected
pass / 3 known-gap. `task conformance:strict` is green.

## Phase 1 — Language and evaluator foundations

- **1.1 Source positions (M).** Spans on tokens and AST
  nodes; `Bottom` carries an optional position; errors
  render as upstream (`a.b: file.cue:3:4: message`).
  Acceptance: 0.3 corpus passes on the old evaluator.
- **1.2 Arbitrary-precision decimal (XL).** Replace
  `Int`/`Float` with one decimal kind (int-tagged when
  integral-and-written-so). Covers parse (hex/octal/binary,
  exponents, underscores), arithmetic, division precision,
  comparison, and Go-style rendering (`1e+3` in JSON).
  Acceptance: corpus `lang/numbers` green; `1 & 1.0`
  still conflicts; overflow tests become value tests.
  Depends on: 0.2 (corpus first, refactor second).
- **1.3 Lazy evaluator (XL).** Per-field thunks with
  memoisation, demand propagation (a field is evaluated
  when referenced or finalised), cycle errors naming the
  cycle, and provenance tracking (which declaration
  produced which field — `trim` needs this in Phase 3).
  Acceptance: 0.2 `lang/` corpus green on the new
  evaluator with no case-count regression; Grafana-scale
  file evaluates in reasonable time (see Performance).
  Depends on: 1.1, 1.2, 0.2.
- **1.4 Remaining core language (L)** ([language-version]).
  In dependency order:
  logical operators `&&`/`||`/`!` (incl. shortcircuit
  semantics when the experiment is on); comprehensions
  (`for` over lists/structs, `if` fields, nested and
  disjunction comprehensions); postfix aliases (`~X`,
  `~(K,V)`) and `self`; dynamic labels (`[expr]:` with
  non-literal labels); `close()` builtin and postfix
  `...` explicit-open; struct/list comparisons
  (structcmp, cross-type `==` is `false`); builtins
  `len`/`close`/`and`/`or` completed. Old prefix alias
  syntax stays an error, as upstream v0.18 requires.
  Acceptance: `lang/` corpus green; `blue eval` matches
  `cue eval` on every harvested language case.
  Depends on: 1.3.

## Phase 2 — Packages, imports, and inputs

- **2.1 Package loader (L).** Directory inputs become
  package instances: all same-package files in the
  directory plus ancestors up to the module root, package
  clause mismatch errors, `:name` suffixes, `...`
  patterns, and `-p/--package`. `cue.mod/module.cue`
  (local modules only; registry is Phase 5) supplies the
  module language version. Acceptance: `inputs` corpus
  green; `blue eval <dir>` matches `cue eval <dir>` on
  multi-package fixtures. Depends on: 1.3.
- **2.2 Import resolution (L).** `import` lines become
  namespace values: a package evaluates in its own scope
  and is imported as a struct. Relative imports first,
  then same-module absolute imports, then stdlib (2.3).
  Selector calls (`strings.Join(...)`) dispatch through
  the native-function table from constraint 1 — data
  fields and functions share one namespace value.
  Acceptance: cross-package reference corpus green.
  Depends on: 2.1, 1.3.
- **2.3 Standard library (XL, split per package).** In
  order: `list`, `strings`, `math` (+`math/bits`),
  `strconv`, `path`, `regexp` (replace regex-lite with a
  real engine: character classes, `+`/`*`/`?`, groups,
  alternation, anchors — no backreferences, matching
  RE2-class semantics upstream exposes via Go `regexp`),
  `encoding/{base64,hex,json,yaml,toml,csv}`, `net`
  (pure IP/address parts), `time` (parse/duration),
  `struct`, `text/{tabwriter,template}`, `html`, `uuid`,
  `crypto/{md5,sha1,sha256,sha512,hmac,ed25519}`.
  Some packages are partly defined in CUE on top of
  natives upstream; mirror that split where it helps.
  Acceptance per package: its upstream `testdata` corpus
  passes under the differential runner. Depends on: 2.2.
- **2.4 Build-time injection and embedding (M).**
  `@tag`/`-t/--inject` (+`-T` system vars), file-level
  `@if`/`@ignore` selection, `@embed`/`@extern(embed)`
  for data files (glob, `allowEmptyGlob`). Requires
  attributes to survive parsing (3.3) — sequence after
  the attribute plumbing in 3.3, or pull 3.3 forward.
  Depends on: 2.1, 3.3.
- **2.5 Non-CUE inputs and `vet` data mode (L).**
  Decoders for JSON, YAML (multi-document), TOML, INI,
  JSONL, text, binary; qualifiers (`json:file.data`);
  `--merge`/`--no-merge`/`--list`, `-l/--path`,
  `--with-context`, `-d/--schema`. Fix `vet` semantics
  to upstream: concrete by default, `-c=false` allows
  incomplete. Acceptance: `vet` corpus (schema + data
  files from `examples/cue/01/02`) green. Depends on: 2.1.

## Phase 3 — Command and format parity (core)

- **3.1 eval/export/def flags (M).** `--all`,
  `--show-hidden/-optional/-attributes` (real semantics,
  replacing today's accepted-no-op `--all`),
  `-c/--concrete`, `--simplify`, `-e` for export/def,
  `-o/--outfile` (incl. `format:` prefixes, `-f`),
  `-p/--package`, `--escape`, `--language-version`, and
  globals `-C/--chdir`, `-i/--ignore`, `-E/--all-errors`
  (needs multi-error collection from 1.1's `Bottom`).
  `--trace` is deferred to Performance. Depends on: 1.1.
- **3.2 `fmt` fidelity (L).** Preserve comments and
  attributes: the lexer must emit comment tokens (or
  attach them) and the AST must round-trip them.
  Add `--diff`, `--files` (recursive, skipping `cue.mod`
  and `_`/`.` dirs), `--simplify`. Acceptance:
  byte-identical to `cue fmt` on the harvested corpus,
  including `examples/cue/10-config-k8s-helm/*.cue`, and
  idempotent. Depends on: 1.1 (spans help attachment).
- **3.3 Attributes end-to-end (M).** Parse, preserve,
  print, and honour `@tag`, `@embed`, `@if`, `@ignore`,
  `@experiment`, `@path` etc. This unblocks 1.4's
  conditional selection, 2.4, and 3.1's show toggles.
  Depends on: 1.1.
- **3.4 `trim` and `fix` (M).** `trim` removes
  superfluous fields using 1.3 provenance (`-n/--dry-run`,
  `-o`, `--trace` later). `fix` rewrites deprecated
  syntax to the pinned language version (postfix aliases,
  explicit open, list commas) without loading packages.
  Acceptance: upstream `trim`/`fix` corpus green.
  Depends on: 1.3 (trim), 3.2 (fix printing).
- **3.5 `import` and remaining export formats (L).**
  `blue import` generates `.cue` data files from
  JSON/YAML/TOML inputs (`--files`, `--dry-run`,
  `-R/--recursive`, `-p`, `-o`); export `--out` grows
  `toml`, `text`, `binary`. Acceptance: `import` corpus
  green; round-trip `cue import` → `blue export` matches.
  Depends on: 2.5.

## Phase 4 — Generators, workflows, experiments

- **4.1 `get` generators (XL).** `blue get go`,
  `blue get openapi`, `blue get jsonschema`,
  `blue get pb` (+`--proto_path`): convert external
  definitions into `cue.mod/gen/...` CUE trees. These are
  large, mostly mechanical generators; do them after
  the stdlib they emit references to (Phase 2) exists.
  Depends on: 2.2, 2.3.
- **4.2 Workflow commands: `blue cmd` (XL).**
  `*_tool.cue` discovery, the `command:` task graph,
  static readiness analysis with iterative re-evaluation
  as tasks complete, and the `tool/{cli,exec,file,http,
  os}` task implementations on Blood's host services
  (process spawn, fs, http client). Needs the lazy
  evaluator (1.3) to represent partly-filled tasks.
  Depends on: 1.3, 2.3 (`tool` package), 2.4 (tags).
- **4.3 Experiments (M)** ([experiments]). `@experiment(...)` per file
  and `CUE_EXPERIMENT` globally for the stable-by-pin
  set: `structcmp`, `aliasv2`, `explicitopen` (become
  defaults at the pin), `shortcircuit`, `try` (preview),
  `openlists` (preview; changes list closedness — do
  with 1.4 care), `functions` (preview; hardest under
  constraint 1 — likely native-only function values or
  defer indefinitely), `formatv2`. Acceptance: experiment
  corpus per flag. Depends on: 1.4, 3.3.

## Phase 5 — Ecosystem: modules, LSP, completion

- **5.1 Module registry client (XL)** ([modules]). `mod init`,
  `mod tidy`, `mod download`, `mod graph`/`mod verify`
  equivalents, `CUE_REGISTRY` config, OCI fetch/publish
  over https, `CUE_CACHE_DIR`/`CUE_CONFIG_DIR` layout,
  and `login` token storage. Publish/download
  round-trip against a local test registry first; the
  central registry is the same protocol. Depends on:
  2.1, 2.2, 4.1 (generated-code modules).
- **5.2 LSP (L).** `blue lsp` JSON-RPC over stdio:
  publish-diagnostics from 1.1 positions first, then
  hover, definition, completion. Daemon modes
  (`--listen`/`--remote`) are stretch goals. Depends
  on: 1.1, 2.1, 2.2.
- **5.3 `completion` and polish (S).** bash/zsh/fish/
  powershell scripts generated from the (by then
  complete) flag table; `login` command (with 5.1).
  Depends on: 3.1 (flag table final).

## Cross-cutting workstreams (run alongside phases)

- **Performance.** Benchmarks from the start: Grafana-scale
  files (~700 fields), deep reference chains (today's
  fixpoint is rounds×fields and re-evaluates nested
  structs per round), wide disjunctions, comprehension
  over 10⁴-element lists. 1.3's memoisation is the main
  lever; `--trace` (3.1) lands here once the evaluator
  has stable hooks. Watch Blood step/heap budgets in
  tests — a trap is a failed parity case, not a shrug.
- **Error fidelity.** Beyond positions (1.1), upstream
  aggregates and orders errors deterministically. The
  0.3 corpus grows per phase; `-E` (3.1) flips the
  harness from first-error to all-errors comparison.
- **Version tracking.** Each cue release: diff its
  changelog/help against the status table below, decide
  re-pin, and note graduated experiments (4.3). Parity
  is a moving target; the pin makes it a chosen one.

## Sequencing

```
0.1 corpus runner ─┐
0.2 harvest ───────┼─► 1.2 numbers ─► 1.3 lazy evaluator ─► 1.4 language ─┐
0.3 error corpus ──┘        ▲                    │                       │
1.1 positions ──────────────┘                    ▼                       ▼
3.3 attributes ─► 2.4; 2.1 loader ─► 2.2 imports ─► 2.3 stdlib ─► 4.x
                                        2.5 inputs/vet ────────────────┘     │
3.2 fmt fidelity (after 1.1) ─► 3.4 trim/fix ─► 3.5 import/export formats ─┘
5.x ecosystem last: registry needs loader+stdlib; lsp needs positions+loader
```

Rationale: foundations (positions, numbers, lazy
evaluation) precede breadth because every later feature
either emits errors, prints numbers, or needs lazy fields.
The loader precedes stdlib because stdlib packages are
packages. Ecosystem features are last because they
consume everything else and upstream changes them most.

## Risks and open questions

- **1.3 is the schedule risk.** A lazy evaluator that
  matches upstream on disjunctions, cycles, and closedness
  is a research-grade component in miniature. Mitigation:
  corpus-first (0.2), keep the fixpoint evaluator until
  the new one is green on the same corpus, swap behind
  the corpus harness rather than by flag day.
- **Constraint 1 may cap parity.** If upstream's
  `functions` experiment or user-defined CUE functions
  become load-bearing, Blood's second-class closures may
  make exact parity impossible without a defunctionalised
  encoding (functions as tagged data + a call interpreter).
  Decide in 4.3 with evidence; do not pre-build it.
- **Registry protocol drift.** OCI module publishing is
  upstream's most volatile surface. 5.1 is deliberately
  last and isolated behind the loader interface.
- **Testdata licensing.** Confirm attribution format with
  the Apache-2.0 `NOTICE` (constraint 5) before 0.2 copies
  anything beyond short snippets.

## Parity checklist (by upstream surface)

| Upstream surface                     | Owning phase |
| ------------------------------------ | ------------ |
| Language spec (eval semantics)       | 1.2–1.4      |
| eval / export / def / vet flags      | 2.5, 3.1     |
| fmt                                  | 3.2          |
| trim / fix                           | 3.4          |
| import / export formats              | 2.5, 3.5     |
| get go/openapi/jsonschema/pb         | 4.1          |
| cmd + tool/* tasks                   | 4.2          |
| packages & stdlib (33 packages)      | 2.2, 2.3     |
| modules & registry (mod, login)      | 5.1          |
| lsp                                  | 5.2          |
| completion                           | 5.3          |
| experiments (per-file + env)         | 4.3          |
| embed / injection (@tag, @if)        | 2.4, 3.3     |

Done means every row's corpus section passes under the
differential runner against the pinned `cue` binary, and
the README limitations section has shrunk to "none known".

## Link references

[Apache-2.0]: https://www.apache.org/licenses/LICENSE-2.0
[cuelang.org/go]: https://github.com/cue-lang/cue
[language-version]: https://cuelang.org/docs/reference/spec/
[modules]: https://cuelang.org/docs/reference/modules/
[experiments]: https://cuelang.org/docs/reference/experiments/
