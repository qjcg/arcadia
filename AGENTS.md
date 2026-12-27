# Agents

## Foundations

### System Architecture
- Prefer a "modular monolith" architecture over microservices.

### Code Organization
- Write clean, modular code.
- Organize Go packages under an `internal` subdirectory unless the
  library code is intended for export.

### Agent Artifacts
- Store agent-facing artifacts under `agents/`:
  - `agents/skills/`: first-party Agent Skills, one per
    `agents/skills/<name>/SKILL.md` directory.
  - `agents/plugins/`: generated Agent Plugin packages (Agent Plugins
    spec). Never edit these trees by hand; regenerate them via
    `task plugins:sync`.
- `.agents/` is gitignored, machine-local harness state. Never commit it
  or treat it as a source of truth.

### Git
- Commit work incrementally in feature branches off `main`.
- Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).

### Documentation
- Write documentation in Markdown format.
- Store documentation in a `docs/` directory, except for `README.md`.
- Maintain a concise, clear, and useful `README.md`.
- Format agent-generated Markdown at a maximum line width of 80
  characters: wrap prose at 80, keep table rows within 80 with aligned,
  padded columns (move long cell detail into notes below the table), and
  hold citations as reference-style links in a trailing "Link
  references" section so prose lines stay short. Treat "zero lines over
  80 characters, all link references resolved" as the completion check.
  This applies to Markdown committed to the repo (docs, README, ADRs,
  glossaries). Content posted to the GitHub issue tracker (issue and
  PR bodies, comments) is not wrapped — write natural paragraphs
  there.

## Workflow

### Build & Development
- Use `task` via `github.com/go-task/task/v3/cmd/task`.
  - Create a `Taskfile.yaml` when needed.
  - Replace `make` and `Makefiles` entirely with `task`.
- No Python tooling: do not add Python scripts. Use Blood,
  Go, or shell/`task` instead.
- Use `air` via `github.com/air-verse/air` for hot reloading.
  - Apply hot reload to Web UIs, Games, and Backend servers.
  - Trigger `air` via `task` (e.g., `task dev` calling `go tool air`).

### Concurrent Work
- When more than one agent session works on this repo at once, give
  each session its own git worktree via `task worktree:new`. See
  `docs/agents/worktrees.md` for the convention and rules.

### CI/CD
- Use `github.com/evilmartians/lefthook` for git hooks.
  - Store multi-line shell commands for hooks in a separate directory.
- Lint using `github.com/golangci-lint/golangci-lint` via `go run`.
- The `Taskfile.yaml` is the single authoritative source for tasks.
  - Lefthook and GitHub Actions are thin clients: they only invoke
    `task <name>` and never duplicate commands or tool versions inline.

## Tech Stacks

### Backend
- Build backends exclusively with Go.
- Database:
  - Use `github.com/ncruces/go-sqlite3` for SQLite.
  - Use `github.com/sqlc-dev/sqlc/cmd/sqlc` for type-safe SQL.
  - Use `github.com/golang-migrate/migrate/v4/cmd/migrate` for migrations.
  - Embed migrations into the Go binary.
- Authentication:
  - Use `github.com/go-webauthn/webauthn` for passkeys.
- Authorization:
  - Use `github.com/casbin/casbin/v3` for RBAC/ABAC.
- Scripting:
  - Use `github.com/bitfield/script` for rapid shell-like scripting.

### Frontend
- Use `github.com/a-h/templ` for server-side templates.
- Use `HTMX` via `htmx.org` for dynamic interactions.
- Use `Alpine.js` via `alpinejs.dev` for client-side state.
- Use `tailwindcss` for styling.
- Use `daisyui` for components.

## Project Types

### CLI Tools
- Use `github.com/spf13/cobra` for command structure.
- Use `github.com/spf13/viper` for configuration.
- Test CLI tools with `github.com/rogpeppe/go-internal/testscript`.
- Follow this `main_test.go` pattern for `testscript`:

```go
package main

import (
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"sv": main,
	})
}

func TestCLI(t *testing.T) {
	testscript.Run(t, testscript.Params{
		Dir: "testdata",
	})
}
```

### TUI (Text User Interface)
- Use `github.com/charmbracelet/bubbletea` as the TUI framework.

### AI Agent Software
- Use `github.com/charmbracelet/fantasy` for building AI Agent services.

### Games
- Use `github.com/hajimehoshi/ebiten/v2` for game development.
- Target WebAssembly (WasmServe option).
- Serve for browsers via
  `go run github.com/hajimehoshi/wasmserve@latest ./path/to/game`.

## Quality

### Testing
Refer to the `tester` skill for comprehensive guidance on writing
high-quality tests.

## Agent skills

Do engineering work through the mattpocock engineering skills. Start
builds with `grill-with-docs`, split multi-session work with `to-spec`
and `to-tickets`, drive code with `tdd`, and close with `code-review`
and `pr`. Unsure which skill fits? Read the `ask-matt` router first.
The tracker, labels, and domain-doc layout those skills assume are
configured in the subsections below.

### Issue tracker

Issues and specs live as GitHub issues in `qjcg/arcadia`, operated via
the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary: `needs-triage`, `needs-info`,
`ready-for-agent`, `ready-for-human`, `wontfix`. See
`docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the repo root and ADRs under
`docs/adrs/`. See `docs/agents/domain.md`.

### Command lifecycle

New Go commands start as independent modules under `exp/` and enter
`cmd/` only by promotion to v1.0.0. See
`docs/agents/command-lifecycle.md` and
[ADR 0002](docs/adrs/0002-command-lifecycle-exp-to-cmd.md).
