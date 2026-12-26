# pkg/terminal — Terminal host (`host.blood`), Kitty/DEC input decoder, cell rasteriser, diff encoder.

## The first check
Branch in Git (`git checkout -b <topic>`, using a separate `--db` per worktree) and run the tests that reach the change:
```sh
blood test pkg/terminal/tty_tests.blood pkg/terminal/encode_tests.blood
```

## Landing and traps
- **One host:** `terminal.Host` owns entry, input, resize and teardown. Callers supply `terminal.HostSys`, `std.os.Libc` and `std.os.ExitCleanup`. `terminal.run_options()` reads the step clock switch through `std.sys.Env`.
- **Modes:** Pair each VT write with its inverse in `host_step` calls (`host_enter_modes` at entry, `Host.apply` after probes). POSIX publishes inverses before writing for signal/crash cleanup; Windows replays its undo stack on close.
- **Ratchet:** Edit files on disk and run `blood check pkg/terminal/` (zero new refusals). For signature or trait changes, inspect `blood show --callers SYM` and run the affected tests.
- **Drive in memory first:** prove input, focus, timer, and diff changes through `terminal.Screen.new` (`pkg/terminal/host_modes_tests.blood`, `pkg/terminal/inline_tests.blood`) before running a PTY.
- **Host close and C support:** close with `terminal.Host.close(move h)` to consume the linear `HostGuard`, POSIX raw entry, wake pipe, and SIGWINCH wait live in `std/rt/term_exit/host.blood`, and POSIX abnormal-exit snapshot and cleanup live in `std/rt/term_exit/` (zero C files). Windows uses `win_console.blood` (calling `kernel32`) plus `std/rt/term_exit/win_exit.blood` for abnormal-exit console and VT restoration (zero Windows C).
- **Keys, modes, parse:** match character keys via `ev.types('q')` (layout-aware for Dvorak), filter `kind != terminal.KEY_RELEASE` under Kitty keyboard protocol, call `h.show(mut u, f.bytes)` every turn even when `f.bytes == 0` so mode probes flush, and attach every `///` doc directly to `namespace` or a declaration.

## Pointers
- `pkg/terminal` does not depend on `pkg/ui` (shared cell-bit and token constants live in `pkg/ui/tokens`); tests inspect grids directly with `cell_text`, `cell_width`, and `cell_style`.
