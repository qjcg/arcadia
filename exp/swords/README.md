# swords

A 3D puzzle game written entirely in [Blood][blood]: twist
layers of a sword-bearing cube until every blade points to
the crown. The whole game — puzzle model, software 3D
renderer, input handling and HUD — is Blood code compiled
to a zero-import Wasm cdylib over `pkg/ui.web` (the
`exp/bmacs/web` pattern), drawn with `ui.canvas` triangles
by a small software renderer. No JavaScript game code and
no 3D library: the only JS is the vendored upstream
`pkg/ui.web` browser host (plus the patches below) and a
30-line `web/glue.js` that focuses the scene.

```sh
task serve     # build wasm + binary, serve on :8797
task dev       # air hot-reload loop (same port)
task gate      # check + lint + test + build all
```

Open <http://127.0.0.1:8797>. Add `?2d=1` to force the
Canvas 2D renderer (see "Renderer patches").

## Play

Drag a sword face to twist its layer: the layer follows
your pointer and snaps to the nearest quarter turn (past
35 degrees it commits, else it springs back). Drag empty
space to orbit, scroll to zoom.

Every sword must point to its face's crown direction: up
on the side faces, to the back on top, to the front below.
Bright gold blades point true; bronze blades point wrong.
The HUD counts aligned blades out of the surface total.

| Seal | Cube  | Scramble | Par |
| ---- | ----- | -------- | --- |
| I    | 2x2x2 | 6 twists | 6   |
| II   | 3x3x3 | 12       | 14  |
| III  | 3x3x3 | 20       | 22  |
| IV   | 4x4x4 | 16       | 18  |

Keys: `H` oracle (the twist that most improves the seal
within two turns — a nudge, not a solver), `U` undo, `R`
reset, `N` next seal, arrows orbit, `+`/`-` zoom, `?`
help, `Enter` next seal after a win.

## Native CLI

The same package builds a native `swords` binary (the
model is platform-identical; goldens in the tests pin it):

```sh
swords levels                 # the campaign table
swords scramble 42 3 8        # moves + solvability proof
swords daily 20261226         # daily-seal seed + scramble
swords check                  # verify every level
swords serve --port 8797      # static HTTP server (Blood)
```

`serve` is a small HTTP/1.1 static server over
`std.sys.Net` (GET only, traversal refused) — no Python,
no external server.

## How it works

- `model.blood` — exact-integer cube model: doubled grid
  coordinates and basis orientations (no floats, no drift).
  Scrambles are seeded (31-bit LCG) and reversible by
  construction; `hint` is a two-ply greedy search.
- `vec.blood` / `render.blood` — f32 math, the single
  camera frame (right = forward x up), projection,
  picking (the exact inverse), and the beveled-cubie
  geometry whose glyph frames come from the model itself.
- `scene.blood` — painter's-algorithm scene (sky, stars,
  glow, rune ground, light shaft, rings, cube, embers,
  shockwave, vignette) as one ordered item list. A
  `ui.canvas` leaf buffers at most 128 triangles, so the
  scene is sliced across stacked full-window leaves
  (`paint_part`, 120 items each); every leaf replays the
  same pure build and emits only its window. Shading is
  per-vertex lambert + specular + fresnel mixed in sRGB.
- `game.blood` — state, drag/twist gestures with live
  angle preview, orbit/wheel/keys, undo history, timers,
  HUD (stats, level chips, actions, win/help panels).
- `frame.blood` — the Wasm surface exports (`open_surface`,
  `step_surface`, `read_surface_*`), mirroring `bmacs-web`.

Frame conventions are tested, not eyeballed:
`render_tests.blood` pins project/unproject round-trips,
drag-axis signs against the model, and drives the Surface
headlessly through a real twist commit and orbit drag.

## Renderer patches

`web/js/` is the vendored `pkg/ui.web` browser host (see
`exp/bmacs/web` for its own patches). Upstream draws no
canvas triangles in either renderer, so swords adds —
marked `swords patch` in `web/js/render.js`:

- Canvas 2D: `drawTris2d` fills `TriInst` after band-0
  quads (per-triangle A-to-B gradient approximating the
  Gouraud inks). This path is verified end to end.
- WebGPU: a `tri_vs`/`tri_fs` pipeline from the vendored
  `web/js/ui.wgsl` (extracted from the locked `pkg/ui`
  `linux/shaders.wgsl.inc`), drawn once per frame in the
  first encode, guarded so a pipeline failure cannot
  blank the other planes. Best-effort: unverified under
  SwiftShader; `?2d=1` (or `localStorage swords-force-2d=1`)
  forces Canvas 2D.

Re-copy the host JS on toolchain bumps (see `bmacs-web`)
and re-apply the marked patches.

## Tests

```sh
task test    # blood test: 23 tests
```

Model goldens (scramble sequences, per-level starting
error counts), quarter-turn group laws, a hand-computed
front-twist oracle, frame/picking oracles, a cubie-offset
regression test, headless drag-twist + orbit interaction,
and a Surface open/step/paint smoke test.

## Scope

- Perf: each leaf replays the full scene build (items are
  computed once per leaf, stored once). Fine on desktop;
  a part-aware build is the obvious next optimization.
- The oracle is greedy (two plies): it improves fresh
  scrambles reliably but can stall near the seal; it is
  documented as a nudge in `model.blood`.
- `web/surface.wasm` is a build artifact (`task build:web`);
  `package.lock` is regenerated by `blood pkg lock`.

[blood]: https://github.com/anomalyco/blood
