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

Inputs are deterministic (LCG-generated where random-looking
data is needed) and built before the timed loop, so runs
are comparable across machines by size parameters alone.

## Baseline

Pending first run on this machine — paste the
`blood bench .` table here and commit it as the baseline
(`--save baseline` after that). Watch `heap_allocs()` and
`buffer_copies()` staying flat per the perf guide. Known
structural caveat: these are in-process pure-helper numbers
(no process startup, no file IO), so they track algorithm
and allocation behavior rather than end-to-end applet
latency; whole-process comparisons against BusyBox are a
separate follow-up (issue #51 keeps that scope).
