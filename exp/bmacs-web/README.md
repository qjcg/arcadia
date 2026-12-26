# bmacs-web

The browser/Wasm frontend for `exp/bmacs`: one pocket of
the shared core and `pkg/ui` draw code, compiled to a
zero-import WebAssembly cdylib and driven by Blood's own
`pkg/ui.web` browser host.

## Run

```sh
task serve:web   # builds surface.wasm, serves on :8791
```

Open http://127.0.0.1:8791, click the editor, and type.
Emacs keys work as in the terminal frontend. `C-x C-f`
opens files (file picker or drag-and-drop also work);
`C-x C-s` saves by downloading the file and remembering it
in `localStorage` for the next visit.

## How it fits together

- `frame.blood` — Wasm exports: the `ui.web` surface
  (`open_surface`, `step_surface`, ...) following upstream
  `tools/ui-preview`, plus a small bridge for the host
  page: `bmacs_effect_count`, `bmacs_take_effect`
  (save effects serialized as kind+name+text), and
  `bmacs_open_file` (inject opened text).
- `main.blood` — the Surface `on` adapter over the shared
  `bmacsui.handle_msg`, and the welcome buffer text.
- `web/js/` — vendored `pkg/ui.web` browser host JS at
  the pinned toolchain version (Blood is MIT-licensed;
  see the upstream LICENSE). Two minimal marked patches:
  `window.js` exposes raw exports/handle, and `host.js`
  calls `globalThis.__bmacsAfterStep` after each step so
  `web/glue.js` can drain effects and inject files.
  Re-copy from the locked package on toolchain bumps and
  re-apply the patches (search "bmacs patch"): exposing
  raw exports/handle, the after-step hook, and forwarding
  Ctrl/Meta/Alt and named keys through the host's own
  send() path (upstream drops those, which Emacs keys
  need).

Desktop browsers are the v1 target; mobile IME is not
supported yet.

## Tests

`task test` runs the nested `exp/` workspace suites
(this package is not in the root workspace, so a bare
`blood test` at the repo root never links `pkg/ui` C).
From this directory, a bare `blood test` needs
`BLOOD_CC=../bmacs/scripts/clang-filter`: native test
binaries link `pkg/ui`'s Linux shell C, which Blood
0.0.23's `-fno-gnu-inline-asm` rejects (see
`exp/bmacs-gui/README.md`). The shipped Wasm artifact
itself has zero native dependencies. The web tests
drive the `ui.web`
Surface headlessly (down/key steps) and exercise the
frame exports the glue uses: open/close, file injection,
and the effect-bridge save round-trip.
