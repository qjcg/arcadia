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

## Duel baseline (whole-process vs BusyBox)

First duel, 2026-12-27 on this machine (zen4), input =
1M lines (`line0`…`line999999`):

```sh
blood profile --bin bin/bloodbox \
  --against "/usr/lib/initcpio/busybox cat /tmp/bloodbox-bench-input.txt" \
  --runs 6 --warmup 1 -- cat /tmp/bloodbox-bench-input.txt
```

| Side    | Wall    | Insns  | Cycles | IPC  | RSS     | Binary  |
| ------- | ------- | ------ | ------ | ---- | ------- | ------- |
| blood   | 8.40 ms | 469.5K | 1.03M  | 0.46 | 13.6MiB | 1.9MiB  |
| busybox | 6.53 ms | 303.7K | 720.0K | 0.42 | 1.9MiB  | 524KiB  |

Ratio (rival/blood): wall 0.83x [0.72..0.95] (noisy —
inconclusive at 6 runs), insns 0.65x, cycles 0.70x,
rss 0.14x, bin 0.27x. Stdout checksums verified equal.

Per-applet duel pattern (same input file both sides):

```sh
blood profile --bin bin/bloodbox \
  --against "/usr/lib/initcpio/busybox grep line999983 /tmp/bloodbox-bench-input.txt" \
  --runs 6 --warmup 1 -- grep line999983 /tmp/bloodbox-bench-input.txt
```

## Coverage

| Benchmark     | Helper(s)                                |
| ------------- | ---------------------------------------- |
| byte_ranges_join | `byte_line_ranges` + `join_ranges_bytes` |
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

Inputs are deterministic (LCG-generated where random-looking
data is needed) and built before the timed loop, so runs
are comparable across machines by size parameters alone.

## Baseline

Pending a post-refactor run on this machine — paste the
`blood bench .` table here and commit it as the baseline
(`--save baseline` after that; `--compare baseline` then
exits 2 if instructions, allocations or copies rise). The
first run (pre-refactor) showed the expected hot spots:
byte-line materialization dominating grep/tac/sort-class
helpers and bitwise CRCs — both addressed by the
zero-copy line ranges and table-driven CRCs.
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
- Known structural caveat: these are in-process
  pure-helper numbers (no process startup, no file IO),
  tracking algorithm and allocation behavior rather than
  end-to-end applet latency.
- Spawning BusyBox from inside a bench function was
  tried and is refused by the harness: bench functions
  cannot declare `needs`, and layers can only be provided
  by a function that already holds the service (program
  roots and tests). Whole-process rival comparisons use
  `blood profile --bin bin/bloodbox --against CMD`
  instead: paired interleaved (ABBA) runs with stdout
  checksum equality, PMU counters, RSS and binary size
  per side — see Duel baseline above. No shell timing
  harness needed (issue #51).
