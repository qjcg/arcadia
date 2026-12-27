#!/usr/bin/env python3
"""Differential conformance runner for blue (Phase 0.1).

Runs every case in testdata/conformance/<tag>.txtar under
both the `cue` oracle binary and `blue`, in twin sandboxes,
and compares exit status, stdout, normalised stderr (when a
golden is recorded), and — for check_files cases — the
resulting file trees.

Manifest modes:
  equal        success-ness must match, stdout must match
  both-fail    both must exit non-zero, stdout must match
  error-shape  stderr must match the recorded golden

Cases with "known": true are expected to diverge today
(they track a parity-plan phase in "phase"); they are
reported separately and never fail --strict. A known case
that starts passing is reported as "unexpected-pass".

Usage:
  conformance.py [--strict] [--filter SUBSTR] [--list]
                 [--blue PATH] [--cue PATH] [--timeout SECS]

Exit: 0 unless --strict and any unexpected failure, or 2
when the cue oracle binary cannot be found.
"""
import argparse
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
BLUE_DIR = HERE.parent
CORPUS = BLUE_DIR / "testdata" / "conformance"
TIMEOUT = 20


def split_txtar(text):
    parts = re.split(r"(?m)^-- (.+) --[ \t]*$", text)
    sections = {}
    for i in range(1, len(parts) - 1, 2):
        sections[parts[i].strip()] = parts[i + 1]
    return sections


def load_cases():
    cases = []
    for archive in sorted(CORPUS.glob("*.txtar")):
        sections = split_txtar(archive.read_text(errors="replace"))
        grouped = {}
        for path, content in sections.items():
            case, _, rest = path.partition("/")
            grouped.setdefault(case, {})[rest] = content
        for case in sorted(grouped):
            files = grouped[case]
            if "case.json" not in files:
                continue
            manifest = json.loads(files["case.json"])
            inputs = {p[len("input/"):]: c for p, c in files.items()
                      if p.startswith("input/")}
            cases.append({
                "name": case,
                "tag": manifest.get("tag", archive.stem),
                "manifest": manifest,
                "inputs": inputs,
                "stdin": files.get("stdin"),
                "expect_stderr": files.get("expect-stderr"),
            })
    return cases


def normalize(text, sandbox):
    out = text.replace(str(sandbox), ".")
    lines = [ln.rstrip() for ln in out.splitlines()]
    return "\n".join(lines) + ("\n" if out.endswith("\n") else "")


def run_one(binary, args, box, stdin_text, timeout):
    try:
        proc = subprocess.run(
            [binary, *args], cwd=box, input=stdin_text,
            capture_output=True, text=True, timeout=timeout)
        return proc.returncode, proc.stdout, proc.stderr
    except subprocess.TimeoutExpired:
        return -1, "", "TIMEOUT"
    except OSError as e:
        return -2, "", f"spawn failed: {e}"


def tree_of(box):
    tree = {}
    for p in sorted(Path(box).rglob("*")):
        if p.is_file():
            tree[str(p.relative_to(box))] = p.read_bytes()
    return tree


def run_case(case, cue_bin, blue_bin, timeout):
    results = {}
    for label, binary in (("cue", cue_bin), ("blue", blue_bin)):
        with tempfile.TemporaryDirectory() as td:
            box = Path(td)
            for rel, content in case["inputs"].items():
                dest = box / rel
                dest.parent.mkdir(parents=True, exist_ok=True)
                dest.write_text(content)
            rc, out, err = run_one(binary, case["manifest"]["args"],
                                   box, case["stdin"], timeout)
            results[label] = {
                "rc": rc,
                "out": normalize(out, td),
                "err": normalize(err, td),
                "tree": tree_of(box) if case["manifest"].get(
                    "check_files") else None,
            }
    return results


def first_diff(a, b, what):
    al, bl = a.splitlines(), b.splitlines()
    for i in range(max(len(al), len(bl))):
        x = al[i] if i < len(al) else "<missing>"
        y = bl[i] if i < len(bl) else "<missing>"
        if x != y:
            return f"{what} line {i + 1}: cue={x!r} blue={y!r}"
    return f"{what} differs (trailing newline?)"


def verdict(case, res):
    """Return (status, detail) with status in PASS/FAIL/KNOWN."""
    man = case["manifest"]
    mode = man.get("mode", "equal")
    cue, blue = res["cue"], res["blue"]
    problems = []
    if mode == "equal":
        if (cue["rc"] == 0) != (blue["rc"] == 0):
            problems.append(
                f"exit: cue={cue['rc']} blue={blue['rc']}")
        if cue["out"] != blue["out"]:
            problems.append(first_diff(cue["out"], blue["out"],
                                       "stdout"))
    elif mode == "both-fail":
        if cue["rc"] == 0:
            problems.append(f"cue unexpectedly succeeded (rc=0)")
        if blue["rc"] == 0:
            problems.append("blue unexpectedly succeeded (rc=0)")
        if cue["out"] != blue["out"]:
            problems.append(first_diff(cue["out"], blue["out"],
                                       "stdout"))
    elif mode == "error-shape":
        if cue["rc"] == 0:
            problems.append("cue unexpectedly succeeded (rc=0)")
        if blue["rc"] == 0:
            problems.append("blue unexpectedly succeeded (rc=0)")
        golden = case["expect_stderr"]
        if golden is not None:
            want = normalize(golden, ".")
            if normalize(blue["err"], ".") != want:
                problems.append(first_diff(
                    want, normalize(blue["err"], "."),
                    "stderr-vs-golden"))
    else:
        problems.append(f"unknown mode {mode!r}")
    if man.get("check_files") and cue["tree"] != blue["tree"]:
        problems.append("file trees differ after run")
    ok = not problems
    if ok:
        return ("PASS-UNEXPECTED" if man.get("known") else "PASS"), ""
    if man.get("known"):
        return "KNOWN", problems[0]
    return "FAIL", problems[0]


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--strict", action="store_true",
                    help="exit 1 if any unexpected failure")
    ap.add_argument("--filter", default="",
                    help="only run cases whose name contains this")
    ap.add_argument("--list", action="store_true",
                    help="list cases and exit")
    ap.add_argument("--blue", default=None)
    ap.add_argument("--cue", default=None)
    ap.add_argument("--timeout", type=int, default=TIMEOUT)
    opts = ap.parse_args()

    cue_bin = opts.cue or os.environ.get("CUE_BIN") \
        or shutil.which("cue") \
        or str(Path.home() / "go" / "bin" / "cue")
    blue_bin = opts.blue or os.environ.get("BLUE_BIN") \
        or str(BLUE_DIR / "bin" / "blue")
    if not Path(cue_bin).exists() and shutil.which(cue_bin) is None:
        print(f"error: cue oracle not found at {cue_bin!r}; "
              "install cue or set CUE_BIN", file=sys.stderr)
        return 2
    if not Path(blue_bin).exists():
        print(f"error: blue binary not found at {blue_bin!r}; "
              "run `task build` first", file=sys.stderr)
        return 2

    cases = [c for c in load_cases()
             if opts.filter in c["name"]]
    if opts.list:
        for c in cases:
            man = c["manifest"]
            flag = "known:" + str(man.get("phase")) \
                if man.get("known") else "-"
            print(f"{c['tag']}/{c['name']} [{man.get('mode')}] {flag}")
        print(f"{len(cases)} cases")
        return 0

    counts = {}
    failures = []
    unexpected_pass = []
    for case in cases:
        man = case["manifest"]
        res = run_case(case, cue_bin, blue_bin, opts.timeout)
        status, detail = verdict(case, res)
        key = (case["tag"], status)
        counts[key] = counts.get(key, 0) + 1
        if status == "FAIL":
            failures.append((case, detail))
        elif status == "PASS-UNEXPECTED":
            unexpected_pass.append(case)

    tags = sorted({t for t, _ in counts})
    for tag in tags:
        parts = []
        for status in ("PASS", "KNOWN", "FAIL", "PASS-UNEXPECTED"):
            n = counts.get((tag, status), 0)
            if n:
                parts.append(f"{status}={n}")
        print(f"{tag}: " + " ".join(parts))
    total = sum(counts.values())
    print(f"total: {total} cases")
    for case in unexpected_pass:
        mode = case["manifest"].get("mode", "equal")
        note = "(known flag can be removed)" if mode == "equal" \
            else "(passes; may be vacuous in both-fail mode)"
        print(f"UNEXPECTED-PASS {case['tag']}/{case['name']} {note}")
    for case, detail in failures[:40]:
        print(f"FAIL {case['tag']}/{case['name']}: {detail}")
    if len(failures) > 40:
        print(f"... and {len(failures) - 40} more failures")
    if opts.strict and failures:
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
