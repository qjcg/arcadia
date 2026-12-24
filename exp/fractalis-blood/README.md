# fractalis-blood

An interactive terminal fractal viewer written in
[Blood][blood], ported from the Go viewer in
[`exp/fractalis`](../fractalis). It draws the eleven 2D
fractal types as colored ASCII art in your terminal, with
zoom/pan exploration, pilots (manual, auto-zoom, vantage),
transition effects, bookmarks, text screenshots, and
shareable `fractal://` URLs.

## Scope

This port covers the Go viewer's terminal (Bubble Tea)
engine. The GPU `ebiten` engine (3D Mandelbulb/Mandelbox,
inpaint/outpaint modes, the WASM web server) is **not**
ported: `--engine ebiten` and `serve` say so and exit
non-zero, and `mandelbulb`/`mandelbox` URLs are rejected
like any unknown fractal type.

## Setup

Install Blood (see the [Blood releases][releases] and its
installer), then put it on your PATH:

```sh
curl -fsSLO https://github.com/anomalyco/blood/raw/HEAD/tools/install/install.sh
sh install.sh
export PATH="$HOME/.blood/bin:$PATH"
blood --version   # blood 0.0.19
```

Needs Clang 16+ on Linux x86-64, macOS 15+ on Apple
Silicon, or Linux arm64; see the [Blood guide][guide] for
platform details.

## Build, test, run

```sh
cd exp/fractalis-blood
task build            # binary at bin/fractalis-blood
task build-static     # static musl binary (needs musl sysroot)
task test             # blood test (119 tests)
task check            # blood check
task lint             # blood lint
task run              # interactive viewer
task print            # one frame: mandelbrot, 80x24
```

Static builds need a musl sysroot Blood can validate.
Debian/Ubuntu `musl-dev` works as-is; on Arch the
Taskfile auto-detects `/usr/lib/musl` (the `musl`
package's `include/` + `lib/` tree) and exports it as
`BLOOD_MUSL_SYSROOT`, unless you set that variable
yourself. Without `task`, set it explicitly:
`BLOOD_MUSL_SYSROOT=/usr/lib/musl task build-static`.

Without `task`, the same goes through `blood` directly:

```sh
blood build -o bin/fractalis-blood .
blood test
blood run -- --print -t julia -w 60 -h 15
```

`--print` (alias `--once`) renders one frame to stdout
and exits, which makes the viewer scriptable. With no
TTY, the interactive mode falls back to printing a frame.

## Usage

```sh
fractalis-blood
fractalis-blood -t julia -c rainbow -z 3
fractalis-blood -r                       # random view
fractalis-blood -a                       # auto-zoom pilot
fractalis-blood -V --vantage-duration 8  # vantage tour
fractalis-blood -x -0.7436 -y 0.1314 -z 50 -i 200
fractalis-blood 'fractal://mandelbrot/-0.5/0/1/50/?color_theme=fire'
fractalis-blood mandelbrot               # bare name works too
```

Flags mirror the Go viewer (long form, short form, or
`--flag=value`):

| Flag              | Meaning                            |
| ----------------- | ---------------------------------- |
| `-r`, `--random`  | Start at a random interesting view |
| `-a`, `--autopilot` | Start the auto-zoom pilot        |
| `-V`, `--vantage` | Start the vantage tour             |
| `--vantage-duration` | Seconds per vantage scene (5)   |
| `-e`, `--engine`  | `bubbletea` (only value here)      |
| `--print`         | Render one frame and exit          |
| `-u`, `--url`     | Load a `fractal://` URL            |
| `-x`, `-y`        | Center coordinates                 |
| `-z`, `--zoom`    | Zoom level (default 1)             |
| `-t`, `--type`    | Fractal type (see below)           |
| `-i`, `--iterations` | Max iterations (default 50)     |
| `-c`, `--color`   | Color scheme (default blue)        |
| `-w`, `--width`   | Output width, 0 = auto-detect      |
| `-h`, `--height`  | Output height, 0 = auto-detect     |
| `-jr`, `-ji`      | Julia real/imaginary parameters    |
| `-v`, `--version` | Print the version                  |

Fractal types: `mandelbrot`, `julia`, `burningship`,
`tricorn`, `multibrot3`, `multibrot4`, `multibrot5`,
`celtic`, `perpendicular`, `manhattan`, `newton`.

Color schemes: `grayscale`, `blue`, `rainbow`, `fire`,
`purple`, `green`, `gold`, `cyan`.

## Interactive controls

| Keys               | Action                                   |
| ------------------ | ---------------------------------------- |
| Arrows, `w/a/s/d`  | Pan the view                             |
| `i` / `o`, `+/-`   | Zoom in/out; in auto-zoom, `+`/`-` steer |
| `z`                | Toggle the auto-zoom pilot               |
| `r`                | Reverse auto-zoom direction              |
| `}`, `{`           | Auto-zoom speed up/down                  |
| `v`, `V`           | Toggle vantage; `V` jumps to next scene  |
| `>`, `<`           | Vantage scene duration up/down           |
| `1`-`9`, `m`, `n`  | Switch fractal type (home center)        |
| `0`                | Reset view, zoom, and iterations         |
| `c`                | Cycle color scheme (skips grayscale)     |
| `C`                | Toggle dynamic color (hue rotation)      |
| `X`                | Toggle color mode on/off                 |
| `[`, `]`           | Iteration depth down/up                  |
| `J/j`, `K/k`       | Julia real/imaginary parameters          |
| `R`                | Random interesting view                  |
| `T`                | Cycle transition presets                 |
| `b` / `l`          | Save / load bookmark (list: `d` deletes) |
| `p`                | Save screenshot (text file + metadata)   |
| `U`                | Show current view as a `fractal://` URL  |
| `?`                | Help screen                              |
| `q`, `Esc`, `Ctrl-C` | Quit                                   |

## URLs, bookmarks, screenshots

Views encode as `fractal://TYPE/CX/CY/ZOOM/ITER/?QUERY`
with the Go viewer's query keys (`color_theme`, `pilot`,
`pilot_speed`, `pilot_direction`, `pilot_scene_duration`,
`transition`, `dynamic_color`, `julia_cr`, `julia_ci`,
`engine`, plus the deprecated `autopilot` alias). The
`transition=` grammar accepts `none`, one effect
(`fade`, `zoomout`, `rotate`, `breakthrough`,
`starwipe`), a comma list, `random`, or `random:a,b`.
URLs written by the Go viewer parse here verbatim.

Bookmarks live in `~/.config/fractalis/bookmarks.yaml`
(same path and shape as the Go viewer, so the two tools
share bookmarks). Screenshots land in
`~/.config/fractalis/screenshots/` as
`<type>_<timestamp>.txt` with a metadata header.

## Fidelity notes

The iteration loops, color gradients, URL grammar,
bookmark format, pilots, and transition effects mirror
the Go originals step for step — including its quirks:
Mandelbrot/Julia/Burning Ship return plain divergence
indices (the Go smooth-coloring correction collapses to
zero), Newton's z³ expansion is preserved as written,
and grayscale `--print` frames are byte-identical to
the Go renderer's at the same size (verified for all
eleven types; `--print` adds a trailing newline).

Known deviations, all by necessity or improvement:

- No clipboard in Blood's std: `U` shows the URL in the
  status bar instead of copying it.
- Rendering is sequential (no worker pool); a
  single-entry viewport cache avoids recomputing static
  frames.
- Screenshot timestamps are UTC (no local-timezone
  loading in the port).
- URL floats print shortest-round-trip instead of
  Go's `%g`, so a copied URL reloads to the same view.
- The status bar folds the Go viewer's per-kind
  messages into one message slot with per-message
  timers.

## Files

| File              | Contents                                  |
| ----------------- | ----------------------------------------- |
| `types.blood`     | Kinds, schemes, pilots, schedules, views  |
| `fractal.blood`   | The eleven iteration loops                |
| `color.blood`     | Scheme gradients, hue shift, ANSI-256     |
| `render.blood`    | Grid mapping, ASCII ramp, text frames     |
| `search.blood`    | Interesting-region search, random views   |
| `pilot.blood`     | Auto-zoom, vantage tour, effects, crossing |
| `url.blood`       | `fractal://` parsing and formatting       |
| `bookmarks.blood` | Bookmark YAML, names, screenshots         |
| `app.blood`       | State, keys, ticks, painting, status bar  |
| `main.blood`      | Flags, entry point, interactive loop      |

Each module carries `*_tests.blood` suites next to it
(119 tests in all).

## License

Part of the Arcadia project; see the repository LICENSE.

## Link references

[blood]: https://github.com/anomalyco/blood
[guide]: https://github.com/anomalyco/blood/blob/main/docs/guide/README.md
[releases]: https://github.com/anomalyco/blood/releases
