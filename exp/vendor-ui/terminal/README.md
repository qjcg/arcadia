# terminal

Terminal cell model, diff frame encoder, streaming input decoder, and synchronous host layer (`namespace terminal`; depends on `ansi` and `ui.tokens`). On macOS and Linux, host wait/wake/winsize live in `std/rt/term_exit/host.blood` and abnormal-exit cleanup lives in `std/rt/term_exit/` (zero POSIX C); on Windows, `win_console.blood` calls `kernel32` directly and pairs with `std/rt/term_exit/win_exit.blood` for abnormal-exit cleanup (zero Windows C).

## Key files

- `cell.blood`, `grid.blood`, `draw.blood`, `subcell.blood` — packed two-lane 16-byte cell grid, scissor-clipped drawing, and sub-cell glyphs
- `encode.blood`, `scroll.blood`, `screen.blood` — damaged-row diff encoder, scroll-band detection, and persistent `Screen`
- `color_caps.blood`, `sanitize.blood` — capability probing/fallback, root ground and palette policy, and escape-sequence sanitizer
- `input.blood`, `input/` (`escape.blood`, `replies.blood`, `stream.blood`) — streaming input decoder for Kitty keyboard, CSI/SS3, mouse, bracketed paste, and replies
- `host.blood`, `wake.blood`, `win_console.blood` — synchronous `Host` wait/present edge, cross-thread wake pipe, and Win32 Console backend
- [`AGENTS.md`](AGENTS.md) — package working notes and host-mode invariants
- `*_tests.blood` — unit and conformance tests

## Check & test

```sh
blood check pkg/terminal/
blood test pkg/terminal/
```
