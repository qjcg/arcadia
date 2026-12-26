# bfetch

A clone of [fastfetch](https://github.com/fastfetch-cli/fastfetch)
written in [Blood](https://github.com/anomalyco/blood): the
neofetch-style tool that prints an ASCII logo beside labelled
system-information lines, or JSON with `--format json`.

## Quick start

```sh
task build        # blood build -o bin/bfetch .
./bin/bfetch      # logo + default modules
./bin/bfetch -s os:kernel:memory --format json
./bin/bfetch --help
```

Requires Blood 0.0.23 and a Linux host. Probes read `/proc`,
`/sys`, `/etc/os-release` and a few child commands (`df`,
`ip`, `who`, `getconf`, `gsettings`, version probes).

## What is implemented

- Default structure and text layout: title, separator, keyed
  lines, `break`, and the 16-color `colors` module.
- Modules: title, separator, os, host, kernel, uptime,
  loadavg, processes, packages (pacman/dpkg/apk/flatpak),
  shell, editor, display, de, wm, wmtheme, theme, icons,
  font, cursor, terminal, terminalsize (from `$COLUMNS` /
  `$LINES`), cpu, gpu, memory, swap, disk, localip, battery,
  poweradapter, locale, datetime, users, dns, initsystem,
  version, break, colors, custom, command.
- JSON output (`--format json` / `-j`) with fastfetch's
 module/type/result shapes for the modules above.
- Structure strings (`-s a:b:c`), `--structure-disabled`,
  per-module `format` and `key` (config objects and the
  `--<module>-format` / `--<module>-key` flags).
- Logos: 36 builtin ASCII logos (Arch, Ubuntu, Debian,
  Fedora, NixOS, Alpine, ...), auto-selected from the OS
  id, overridable with `-l` / `--logo-type`
  (builtin/file/file-raw/data/data-raw/none),
  `--logo-padding*`, and `--logo-color-[1-9]`.
  The art and colors are generated from upstream's MIT
  tables by `scripts/gen_logos.blood` (a standalone Blood script;
  `task logos:sync`).
- Config files: `-c <path-or-preset>` loads JSONC with a
  `modules` array (strings or `{type,key,format,text}`
  objects) plus `logo` and `display.pipe` settings.
  Presets `all`, `ci`, and `neofetch` are built in; without
  `-c`, `~/.config/fastfetch/config.jsonc` is picked up.
- `--gen-config [path]` writes a starter config (or prints
  it for `-`), honoring `-s`.
- Queries: `--list-modules`, `--list-logos`,
  `--list-presets`, `--list-config-paths`,
  `--list-data-paths`, `--list-features`,
  `--print-structure`, `--print-logos`, `--version`,
  `--version-raw`, and `-h <topic>` help.
- Colors when stdout is a TTY (and `--pipe false`),
  disabled by `--pipe`, a piped stdout, or `$NO_COLOR`;
  `--color`, `--color-keys`, `--color-title` overrides.
- `--watch` / `--dynamic-interval` refresh loops.

## Not implemented (upstream divergences)

- Non-Linux platforms, image logos (sixel/kitty/iterm/
  chafa/spin), and the remaining ~60 upstream modules
  (bios, board, bluetooth, vulkan, weather, ...). Asking
  for one in a structure prints nothing in text mode and
  an `Unknown module type` error entry in JSON mode.
- GPU names come from `pci.ids`, so phrasing differs from
  fastfetch's driver-based names (e.g. no "Laptop GPU").
- Display rows carry the mode (`2880x1800`) without
  refresh rate, DPI, or physical size.
- DE/WM detection is environment-based (`$XDG_CURRENT_DESKTOP`
  et al.) plus `gnome-shell --version`; terminal size
  comes from `$COLUMNS`/`$LINES` instead of the tty.
- Timestamps in JSON are UTC (`Z`), truncated to
  milliseconds; fastfetch prints the local offset.
- Battery time remaining is estimated from
  `charge_now`/`current_now` when the kernel exposes no
  `time_to_empty_now`.
- Local IP defaults to the IPv4 default-route interface
  (global IPv6 included); MAC/MTU/speed are not shown.
- The JSONC reader is a subset: unknown keys are ignored,
  `condition` and module-specific options are not honored.

## Development

```sh
task gate   # blood check + lint + test + build
task run -- -s os:cpu:memory
```

Tests live beside the sources (`*_tests.blood`): pure
parsers (os-release, cpuinfo, meminfo, df, ip, battery,
pci.ids), config parsing, rendering/JSON, and CLI parsing.
`logos.blood` is generated — do not edit it by hand;
regenerate with `task logos:sync` (a standalone
Blood script, `scripts/gen_logos.blood`) against a
fastfetch
checkout (`FASTFETCH_SRC=<path> task logos:sync`).

## License

MIT (same as fastfetch; the embedded logos are upstream
fastfetch ASCII art, also MIT).
