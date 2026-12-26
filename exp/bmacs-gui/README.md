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

`task test` runs the workspace suites. Tests drive the
draw/on pair through a headless `ui.Scene` (`FakeShell`):
pointer focus, key insertion, splits, and the minibuffer
draw. (They link `pkg/ui` C sources, so the Linux dev
packages below are needed to link them.)

## Build

Linux prerequisites: Clang 19+, a Vulkan driver,
wgpu-native v29 with headers and library in system paths
(the AUR `wgpu-native` package on Arch, or an install
under `/usr/local`), and the Wayland/XCB/xkbcommon/
FreeType/HarfBuzz/Fontconfig development packages (see
the `pkg/ui` README). Without wgpu-native the build
succeeds but the binary exits 2 at startup (stub renderer).

```sh
task build   # BMACS_WGPU=1 + BLOOD_CC=../bmacs/scripts/clang-filter
```

`pkg/ui` is vendored under `exp/vendor-ui/` (see its
README): the 0.0.23 copy with `linux/ui_linux.h` patched
to emit asm-free `.blood.deplibs` records, because Blood
0.0.23 compiles external C with `-fno-gnu-inline-asm`,
which rejects the stock header's `__asm__`. The Taskfile
build also sets `BMACS_WGPU=1` so the
`../bmacs/scripts/clang-filter` wrapper defines
`UI_LINUX_HAS_WGPU=1` (real renderer instead of the
stub). A bare `blood build bmacsui.main` works without
the wrapper but produces the stub-renderer binary.

TODO (toolchain upgrade): upstream dev already carries
the asm-free header fix. When a Blood release containing
it ships: bump the workspace toolchain pin, re-run
`blood pkg lock`, retest all members, then delete
`exp/vendor-ui/` (restore `.Blood` deps) and the
`clang-filter` wrapper.
