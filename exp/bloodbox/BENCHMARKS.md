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
  --against "/usr/lib/initcpio/busybox grep line999983 \
    /tmp/bloodbox-bench-input.txt" \
  --runs 6 --warmup 1 -- grep line999983 \
    /tmp/bloodbox-bench-input.txt
```

## Coverage

| Benchmark     | Helper(s)                                |
| ------------- | ---------------------------------------- |
| byte_ranges_join | `byte_line_ranges` + `join_ranges_bytes` |
| cat_numbered  | `cat_numbered_bytes`                     |
| grep_fixed    | `grep_fixed_hit` (1M lines, rare needle) |
| grep_regex    | `grep_re_hit` (compiled ERE matcher)     |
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

First post-refactor run, 2026-12-27 on this machine
(`task bench`, -O3). Save as baseline with
`blood bench --save baseline .`; `--compare baseline`
then exits 2 if instructions, allocations or copies rise.

| Benchmark           | Median ns/iter | p95 ns/iter | Peak RSS |
| ------------------- | -------------: | ----------: | -------: |
| bench_base32_encode |    2,009,726   |   2,014,449 |   6.7MiB |
| bench_base64_encode |    1,308,588   |   1,317,094 |   6.2MiB |
| bench_byte_ranges_join | 5,310,865   |   7,754,097 |  43.8MiB |
| bench_cat_numbered  |    2,667,640   |   2,723,405 |   6.9MiB |
| bench_crc32         |   15,544,782   |  15,567,134 |  15.2MiB |
| bench_expr_parse    |        127.5   |       161.2 |   2.8MiB |
| bench_grep_fixed    |    5,789,935   |   6,692,190 |  38.7MiB |
| bench_grep_regex    |   10,505,389   |  10,561,405 |  32.8MiB |
| bench_md5           |    9,427,232   |   9,798,470 |  15.0MiB |
| bench_posix_cksum   |   15,551,946   |  15,894,310 |  15.3MiB |
| bench_printf_format |        216.0   |       220.9 |   2.7MiB |
| bench_sed_line_re   |      1,154.8   |     1,163.2 |   3.0MiB |
| bench_sha256        |    3,906,830   |   4,264,642 |  14.2MiB |
| bench_sort_lines    |   18,041,225   |  27,893,828 |   5.8MiB |
| bench_tac_lines     |    5,797,730   |   6,607,231 |  43.6MiB |
| bench_uniq_lines    |    1,984,932   |   2,017,470 |   9.5MiB |

Versus the pre-refactor run (2026-12-27): line-oriented
helpers improved 2.2–8.4x (grep_fixed 42.0→5.8 ms,
tac 46.9→5.8 ms, byte-ranges join 44.5→5.3 ms,
cat_numbered 5.8→2.7 ms, uniq 6.6→2.0 ms) with peak RSS
roughly halved. CRCs were unchanged (15.6/17.8 ms →
15.5/15.6 ms): table lookups did not beat the bitwise
loop, consistent with the serial CRC dependency chain
being the floor — slicing-by-4/8 is the remaining lever
if CRC speed matters. `bench_sort_lines` remains the
slowest transform relative to input size (median 18 ms,
p95 27.9 ms on 100k lines) — comparator call overhead
through `sort_by` closures is the suspected cost,
unconfirmed. `bench_grep_regex` (10.5 ms) now trails
fixed grep (5.8 ms) where both scan the same 1M lines:
per-line `is_match_bytes` calls dominate; a whole-buffer
`find_all` pass is the lever there.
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
