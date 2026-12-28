# bmacs

An Emacs-like editor written in Blood: authentic Emacs
keybindings, multiple buffers, window splits, a minibuffer,
kill ring, and Emacs-style undo grouping — on Blood's native
UI stacks. Spec: qjcg/arcadia#39.

This package (`exp/bmacs`) is the pure editor core plus the
terminal frontend body (`run_main`). The binary entries are
leaf packages nobody depends on (`exp/bmacs/term` for the
terminal, `exp/bmacs/desktop` for the GUI): on Blood 0.0.26
a package listed in another member's `deps` cannot provide
`std.sys.Host` in a workspace check. Two sibling packages
render the same core through the other Blood UI stacks:

- `exp/bmacs/gui` — desktop GUI via `pkg/ui`.
- `exp/bmacs/web` — browser/Wasm via `pkg/ui.web`.

The core never touches the file system or a screen: frontends
send it key chords and drain effects (`LoadFile`, `SaveFile`)
to execute. That keeps the Wasm build (zero host imports)
honest and makes the whole editor testable headlessly.

## Usage

```sh
task build          # blood build bmacsterm.main -o bin/bmacs
./bin/bmacs file1 file2
./bin/bmacs --print file1   # print first buffer, no UI
```

Each file argument opens as a buffer; missing files start
empty. With no arguments, `*scratch*` opens. Text is
normalized: CRLF/CR become LF on load, and saves write LF
with a trailing newline.

## Keys (first cut)

- Motion: `C-f`/`C-b` char, `C-n`/`C-p` line, `C-a`/`C-e`
  line edges, `M-f`/`M-b` word, arrows/Home/End, `C-v`/`M-v`
  page, `M-<`/`M->` buffer ends, `C-l` recenter.
- Editing: typing, Enter, Backspace, Delete/`C-d`, `C-k`
  kill line, `C-w` kill region, `M-w` copy region, `C-y`
  yank, `C-SPC` set mark, `M-d` kill word, `C-_` undo.
- Files/buffers: `C-x C-f` find file, `C-x C-s` save (asks
  for a path when the buffer has none), `C-x b` switch
  buffer, `C-x k` kill buffer, `C-x C-b` buffer list.
- Windows: `C-x 2` split below, `C-x 3` split right,
  `C-x 0` delete window, `C-x 1` only window, `C-x o`
  other window, `C-x ^` grow focused window.
- Search: `C-s` forward, `C-r` backward; repeat with
  `C-s`/`C-r` + Enter. `C-h ?` opens help. `C-x C-c` quits
  (asks first when buffers are modified). `C-g` cancels.

## Development

```sh
task test     # blood test (root workspace)
task check    # blood check
task lint     # blood lint
task smoke    # PTY end-to-end smoke test
```

The terminal frontend paints `pkg/terminal` grids directly
(the pattern proven by `exp/fractalis-blood`) rather than
using retained-frame `pkg/tui`: an editor needs per-cell
cursor/selection control, and `tui.run` also constrains
state to `Storable`. Revisit if that changes.

## Non-goals (for now)

Elisp/scripting, syntax highlighting, pixel-perfect wide
character widths, mouse support in the terminal, prefix
arguments (`C-u`).
