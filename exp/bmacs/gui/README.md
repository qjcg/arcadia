# bmacs-gui

The desktop GUI frontend for `exp/bmacs`, rendering the
shared core through Blood's native `pkg/ui` toolkit
(GPU windows on Linux/Wayland/X11, macOS, Windows).

Keys use the same Emacs bindings as the terminal frontend;
`Cmd` counts as Ctrl (ui maps Ctrl to Cmd on Linux/Windows).
Clicking a window focuses it (click-to-place-point is not
implemented yet). The body is clipped rather than scrolled:
mouse-wheel scrolling and horizontal scrolling are not
implemented (long lines clip; up/down follow the cursor).

## Tests

`task test` runs the root workspace suites (this
package is a root workspace member; bare
`blood test` at the repo root or here covers it).
The tests link `pkg/ui` C, but its desktop-library
probes are header-gated, so headless runs link
the stub shell without the dev libraries.
Tests drive the draw/on pair through a headless
`ui.Scene` (`FakeShell`): pointer focus, key insertion,
splits, and the minibuffer draw.

## Build

Linux prerequisites: Clang 19+, a Vulkan driver,
wgpu-native v29 with headers and library in system paths
(the AUR `wgpu-native` package on Arch, or an install
under `/usr/local`), and the Wayland/XCB/xkbcommon/
FreeType/HarfBuzz/Fontconfig development packages (see
the `pkg/ui` README). Without wgpu-native the build
succeeds but the binary exits 2 at startup (stub renderer).

```sh
task build   # blood build bmacsdesktop.main -o bin/bmacs-gui
```

The binary entry (`bmacsdesktop.main`: effect draining
and `ui.app.run`) lives in the leaf package
`exp/bmacs/desktop`; this package is the frontend library
the web build also uses, with no `ui.app` dependency and
no Host-providing `main` (0.0.26 refuses both here).

On Blood 0.0.24 a bare `blood build bmacsdesktop.main`
works: `pkg/ui` emits `.blood.deplibs` data-section
records instead of the `__asm__` form that
`-fno-gnu-inline-asm` rejected. The real wgpu
renderer is selected automatically when the wgpu
headers are present (`UI_LINUX_HAS_WGPU`); without
them the build falls back to the exit-2 stub.
