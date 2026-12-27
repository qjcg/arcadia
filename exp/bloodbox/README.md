# bloodbox

A [BusyBox][busybox]-style multicall binary written in
[Blood][blood]: one small binary, seventy applets.

```sh
bloodbox echo hello world
bloodbox --list
printf "b\na\n" | bloodbox sort
bloodbox --install ./links   # symlink per applet (see below)
```

Call it as `bloodbox APPLET [ARGS...]`, or symlink it under
an applet name and call that (`./links/rev`, `./links/ls`):
dispatch uses argv[0] when it names an applet, exactly like
BusyBox. Top-level forms: `--help`, `--version`, `--list`,
`--install DIR`, and `help APPLET`. Every applet also
answers `--help` (except `test`/`[`/`sh`, where `-h` is data
or a script flag, and `du`, where `-h` means human sizes).

## Applets

Text and filters:

| Applet    | Does                                  |
| --------- | ------------------------------------- |
| `base32`  | Encode/decode base32 (`-d`, `-w COLS`)|
| `base64`  | Encode/decode base64 (`-d`, `-w COLS`)|
| `cat`     | Concatenate files (`-n`/`-b` numbers) |
| `cut`     | Fields/chars by list (`-d`, `-f`, `-c`)|
| `echo`    | Print arguments (`-n`, `-e` escapes)  |
| `expr`    | Evaluate expressions, BRE `:` match   |
| `grep`    | BRE search, `-E` ERE, `-F` fixed      |
| `head`    | First N lines/bytes (`-n`, `-c`)      |
| `hexdump` | Offset/hex/ASCII dump (like `xxd`)    |
| `printf`  | C-style formatted printing            |
| `rev`     | Reverse each line                     |
| `sed`     | BRE `s/old/new/[gp]`, `-E` ERE        |
| `seq`     | Integer sequences (`-w` zero-pad)     |
| `sort`    | Line sort (`-r`, `-n`, `-u`, `-f`)    |
| `split`   | Split into prefixed LINE/BYTE chunks  |
| `strings` | Printable runs of at least N bytes    |
| `tac`     | Print lines in reverse order          |
| `tail`    | Last N lines/bytes, `-f` follows      |
| `tr`      | Translate/delete/squeeze (`-d`, `-s`) |
| `uniq`    | Collapse adjacent duplicates          |
| `wc`      | Count lines/words/bytes/chars         |
| `xxd`     | Offset/hex/ASCII dump (`-p` plain)    |
| `yes`     | Repeat a line until the pipe closes   |

Hashes and checksums:

| Applet     | Does                          |
| ---------- | ----------------------------- |
| `cksum`    | POSIX CRC-32 + size + name    |
| `crc32`    | IEEE CRC-32 hex + name        |
| `md5sum`   | MD5 digest + name             |
| `sha1sum`  | SHA-1 digest + name           |
| `sha256sum`| SHA-256 digest + name         |
| `sha512sum`| SHA-512 digest + name         |

Files:

| Applet     | Does                                 |
| ---------- | ------------------------------------ |
| `basename` | Trailing path component            |
| `chmod`    | Octal/symbolic permission bits     |
| `cmp`      | Byte compare (exit 1 on difference)|
| `cp`       | Copy files/trees (`-r`)            |
| `dd`       | Block copy (`if`/`of`/`bs`/`count`)|
| `dirname`  | Parent directory per operand       |
| `du`       | Tree size in bytes (`-h` human)    |
| `find`     | Walk paths (`-name`, `-type`)      |
| `install`  | Copy with mode (755), `-d/-D`      |
| `link`     | Hard link FILE to LINK             |
| `ln`       | Hard links, or symbolic with `-s`  |
| `ls`       | List entries (`-a`, `-l`, `-R`)    |
| `mkdir`    | Create directories (`-p`, `-m`)    |
| `mktemp`   | Create temp file/dir (`-d`, `-t`)  |
| `mv`       | Rename (copy+delete fallback)      |
| `readlink` | Print symlink target (`-f` canon.) |
| `realpath` | Print canonical absolute path      |
| `rm`       | Remove files/trees (`-r`), refuses `/`|
| `rmdir`    | Remove empty directories (`-p`)    |
| `stat`     | Metadata, or `-c FORMAT` subset    |
| `tee`      | Stdin to stdout and files (`-a`)   |
| `touch`    | Create files / update timestamps   |
| `truncate` | Resize files to `-s SIZE`          |
| `unlink`   | Delete one file                    |

System and shell:

| Applet     | Does                                       |
| ---------- | ------------------------------------------ |
| `[`        | `test` with a closing `]`                  |
| `clear`    | Clear screen (ANSI escape)               |
| `date`     | UTC date/time (`+%s`, `-R`, `-I`, `-d @EPOCH`)|
| `env`      | Print env, or run an applet under `K=V`    |
| `false`    | Exit 1, silently                           |
| `getopt`   | Normalize options for shell eval         |
| `hostname` | Machine hostname (nodename, else `$HOSTNAME`)|
| `printenv` | Print environment values                   |
| `pwd`      | Canonical working directory                |
| `sh`       | Tiny shell: vars, glob, if/while/for       |
| `sleep`    | Wait (`s`/`m`/`h`/`d` suffixes, fractions) |
| `test`     | File/string/integer tests (exit 0/1/2)     |
| `true`     | Exit 0, silently                           |
| `uname`    | `-s` `-n` `-m` `-p` `-i` `-o` `-a`          |
| `which`    | Locate commands on PATH (`-a` all)       |
| `whoami`   | `$USER`, else `$LOGNAME`                   |
| `xargs`    | Feed stdin words to an applet (`-n`, `-0`) |

## How it works

Each applet is a Blood function returning an `Outcome`
(exit code, stdout text, stderr text) over a pending-stdin
byte string. Pure transforms (`head_lines`, `grep_text`,
`printf_format`, …) are separate from the thin
file/stdin wrappers, so `blood test` (MemFs, captured
stdio, fixed clock, test env) pins behaviour without
touching a disk; those tests also assert that *every*
registered applet dispatches, which is how a missing `ln`
wiring was caught during development.

`sh` runs pipelines by feeding one applet's output buffer
into the next; `xargs` and `env APPLET` dispatch through
the same table. `env` applies its assignments to an
`EnvMap` snapshot and re-provides it with `Env.Fixed`
(Blood test layers reject `Overlay` provides nested in
`if` branches). Top-level `yes` is the one streaming
applet (write loop ending quietly on broken pipe); inside
pipelines it is capped at 10,000 lines.

## Scope and differences

Deliberate v1 limits, vs. upstream BusyBox:

- 70 of BusyBox's ~400 applets (no networking, archives,
  init, `awk`, `vi`, …). The registry table in
  `registry.blood` makes adding one a small change.
- Stdout is byte-oriented (`Outcome.out` is `Vec<u8>`), so
  `cat`, `head`/`tail`, `tac`, `wc`, `grep`, `sort`, `uniq`,
  `cut -f`, `strings`, `tee`, `dd` and `base64 -d` round-trip
  binary data (including through `sh` pipelines). The
  char-semantic filters `rev`, `tr`, `cut -c` and `sed` still
  decode lossily.
- `grep` and `sed` default to POSIX BRE via the `regex`
  package (POSIX leftmost-longest; `\d` is a literal `d`,
  backreferences in patterns are refused). `-E` switches
  both to ERE; `grep -F` keeps fixed-string search. `sed`
  replacement expands `&`/`\0`–`\9` in both modes.
- `date` is UTC-only; `uname -r/-v` print empty (std
  exposes no kernel release); `ls -l` has no owner/group
  columns; `cp` does not preserve modes; `chmod` symbolic
  `s`/`t` letters are accepted but not applied, and mode
  setting fails on `MemFs` (host fs only).
- `sh` expands variables and globs and runs `if`/`while`/
  `for`, but has no functions, command substitution, field
  splitting, job control or `cd` (std exposes no chdir);
  `whoami` comes from the environment (std exposes no uid
  lookup).
- Digests come from `std.crypto`, which the Blood skill
  flags as unaudited: fine for fingerprints, not secrets.

## Setup

Install Blood, then put it on your PATH (see the
[Blood releases][releases]):

```sh
blood --version   # blood 0.0.24
```

Needs Clang 16+; see the [Blood guide][guide] for
platform details.

## Build, test, run

```sh
cd exp/bloodbox
task build          # binary at bin/bloodbox
task build-static   # static musl binary (needs musl sysroot)
task test           # blood test
task check          # blood check
task lint           # blood lint
task run -- --list
task clean
```

Without `task`, the same goes through `blood` directly:
`blood build -o bin/bloodbox .`. To use it BusyBox-style:

```sh
bloodbox --install ~/bin   # one symlink per applet
~/bin/ls ~/bin/echo        # argv[0] dispatch
```

## License

Part of the Arcadia project; see the repository LICENSE.

## Link references

[busybox]: https://busybox.net/
[blood]: https://github.com/anomalyco/blood
[guide]: https://github.com/anomalyco/blood/blob/main/docs/guide/README.md
[releases]: https://github.com/anomalyco/blood/releases
