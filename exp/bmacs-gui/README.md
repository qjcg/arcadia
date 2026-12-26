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

`task test` runs the workspace suites through the
`BLOOD_CC` filter wrapper from `exp/bmacs/scripts/` (the
tests link `pkg/ui` C sources; headless tests need no
wgpu/window-system packages). A bare `blood test` needs
`BLOOD_CC=exp/bmacs/scripts/clang-filter` in the
environment for the same reason. Tests drive the draw/on
pair through a headless `ui.Scene` (`FakeShell`): pointer
focus, key insertion, splits, and the minibuffer draw.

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

The Taskfile builds through `../bmacs/scripts/clang-filter`,
a `BLOOD_CC` wrapper needed on Blood 0.0.23: Blood compiles
external C with `-fno-gnu-inline-asm`, but `pkg/ui` at
0.0.23 emits ELF `.deplibs` via `__asm__` in
`linux/ui_linux.h`, which that flag rejects. The wrapper
strips the flag; the build task also sets `BMACS_WGPU=1`
so the wrapper defines `UI_LINUX_HAS_WGPU=1`. A bare
`blood build bmacsui.main` without the wrapper fails at
that C compile step; use `task build`.

TODO (toolchain upgrade): upstream dev already fixed
`ui_linux.h` to emit a `.blood.deplibs` data section
instead of asm. When a Blood release containing the fix
ships: bump the workspace toolchain pin, re-run
`blood pkg lock`, retest all members, then delete
`scripts/clang-filter` and the Taskfile `BLOOD_CC`.
