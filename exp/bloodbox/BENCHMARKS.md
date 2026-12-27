# Benchmarks

Vanilla `blood bench` suite over bloodbox's pure helpers
(bench.blood). No external harness: `blood bench` drives
each public `bench_*` function — deterministic in-memory
inputs built once, then a `b.step()` loop with a kept-alive
accumulator.

## Run

```sh
task bench                       # blood bench .
blood bench --samples 20 .       # more samples
blood bench --hw .               # hardware counters (guide: perf)
blood bench --save baseline .    # save a baseline tag
blood bench --compare baseline . # exit 2 if instructions/allocs rise
```

## Coverage

| Benchmark     | Helper(s)                                |
| ------------- | ---------------------------------------- |
| byte_lines_join | `byte_lines` + `join_lines_bytes`        |
| cat_numbered  | `cat_numbered_bytes`                     |
| grep_fixed    | `grep_bytes` (1M lines, rare needle)     |
| grep_regex    | `grep_re_bytes` (compiled ERE matcher)   |
| sort_lines    | `sort_bytes` (100k shuffled lines)       |
| uniq_lines    | `uniq_bytes` (100k duplicated pairs)     |
| tac_lines     | `byte_lines` reversed + join             |
| crc32         | `crc32_ieee` (10 MB)                     |
| posix_cksum   | `posix_cksum` (10 MB)                    |
| md5 / sha256  | `digest_hex` (10 MB)                     |
| printf_format | `printf_format` (mixed conversions)      |
| expr_parse    | `expr_parse_or` (mixed expression)       |
| base64_encode | `base64_encode` (1 MB, wrap 76)          |
| base32_encode | `base32_encode` (1 MB, wrap 76)          |
| sed_line_re   | `sed_line_re` (captures + expansion)     |
| spawn_*_cat   | whole-process `cat` of 1M lines, both binaries spawned via `Process.run` (self-provided `Host`) — EXPERIMENT: pending first run verdict on provide-inside-bench |

Inputs are deterministic (LCG-generated where random-looking
data is needed) and built before the timed loop, so runs
are comparable across machines by size parameters alone.

## Baseline

Pending first run on this machine — paste the
`blood bench .` table here and commit it as the baseline
(`--save baseline` after that; `--compare baseline` then
exits 2 if instructions, allocations or copies rise).
Measure on one machine with old and new runs interleaved
(what `--compare` does); expect the harness to report
allocations and buffer copies per op alongside time — for
the allocating helpers here those are the interesting
numbers, not noise to flatten.

Guide caveats that apply to these numbers:

- Release builds keep overflow checks on; compare only
  against rivals built the same way, on the same CPU
  (`BLOOD_CPU` defaults to `x86-64-v3` here).
- `--hw` records nothing for this suite yet: counter
  sampling needs `b.step_hw(hw)` with a caller-owned
  `std.perf.HwCounters` handle, and these benches use
  plain `b.step()`. Converting is a follow-up.
- Known structural caveat: most benches are in-process
  pure-helper numbers (no process startup, no file IO),
  tracking algorithm and allocation behavior rather than
  end-to-end applet latency. The `spawn_*_cat` pair is
  the exception: both binaries are spawned on the same
  input file, so startup and capture overhead are
  included symmetrically on both sides.
