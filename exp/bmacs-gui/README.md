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

## Build

```sh
task build   # blood build bmacsui.main -o bin/bmacs-gui
```

Linux needs Clang 19+, a Vulkan driver, wgpu-native v29,
and the Wayland/XCB/xkbcommon/FreeType/HarfBuzz/Fontconfig
development packages (see the `pkg/ui` README). Point
`BLOOD_CC` at a wrapper such as the documented `wgpu-cc`
script when wgpu-native lives outside the system paths.

Known issue in this environment: Blood 0.0.23's native-link
compile of `pkg/ui`'s Linux shell C uses strict C23, which
rejects the file-scope GNU `__asm__` in `ui_linux.h`
("GNU-style inline assembly is disabled", Clang 23). The
package typechecks (`blood check` passes); the link failure
is in that C compile step, before any bmacs code. Rebuild
once the toolchain pairing is fixed upstream.
