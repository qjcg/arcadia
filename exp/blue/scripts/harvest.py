#!/usr/bin/env python3
"""Harvest the blue conformance corpus (Phase 0.2/0.3).

Sources:
  * scripts/seeds.txtar — hand-written cases (subset features
    plus the error-shape goldens of Phase 0.3). Missing
    expect-stderr goldens are captured here from live `cue`.
  * Upstream cuelang.org/go testscript files
    (cmd/cue/cmd/testdata/script/{eval,export,vet,def,fmt}_*.txtar)
    — each simple `exec cue ...` segment (+ its cmp checks)
    becomes one case. Stateful scripts are truncated at the
    first segment we cannot faithfully replay as one shot.
  * A few cases from this repo's examples/cue tree.

Output: testdata/conformance/<tag>.txtar, one packed txtar
per tag. Case layout inside each archive:

    <case>/case.json          manifest (args/mode/known/...)
    <case>/input/<relpath>    sandbox input files
    <case>/stdin              optional stdin bytes
    <case>/expect-stderr      optional golden (error-shape)

Licence: upstream material is Apache-2.0; see exp/blue/NOTICE.
"""
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
BLUE_DIR = HERE.parent
ROOT = BLUE_DIR.parent.parent
OUT_DIR = BLUE_DIR / "testdata" / "conformance"
PREFIXES = ("eval_", "export_", "vet_", "def_", "fmt_")
MUTATING_CMDS = {"fmt", "trim", "fix", "import", "get"}
STOP_CMDS = {"mod", "get", "cmd", "lsp", "login", "completion",
             "help", "import", "trim", "fix"}
STDLIB_IMPORT = re.compile(
    r'import\s*(?:\(|\w+\s+)?["\'](?:list|strings|math|encoding/'
    r'|tool/|net|time|crypto/|path|regexp|strconv|struct|text/'
    r'|html|uuid)')
ANY_IMPORT = re.compile(r'\bimport\s*(?:\(|[\w.]+\s*["\'])')
COMPREHENSION = re.compile(
    r'(?m)^[ \t]*(?:for|if)\b|\bfor\s+[\w,\s]+\s+in\s')
DATA_EXTS = (".json", ".yaml", ".yml", ".toml", ".ini", ".jsonl",
             ".ndjson", ".proto", ".textproto")


def split_txtar(text):
    """Return (script_prelude, sections) for a testscript file."""
    parts = re.split(r"(?m)^-- (.+) --[ \t]*$", text)
    # parts[0] = script, then pairs (name, content)
    script = parts[0]
    sections = {}
    for i in range(1, len(parts) - 1, 2):
        sections[parts[i].strip()] = parts[i + 1]
    return script, sections


def pack_txtar(cases):
    """cases: {case_name: {relpath: content}} -> txtar text."""
    out = []
    for case in sorted(cases):
        files = cases[case]
        keys = sorted(files, key=lambda k: (k != "case.json", k))
        for key in keys:
            content = files[key]
            out.append(f"-- {case}/{key} --\n")
            out.append(content if content.endswith("\n")
                       else content + "\n")
    return "".join(out)


def normalize(text, sandbox):
    text = text.replace(str(sandbox), ".")
    return text


def find_upstream():
    env = os.environ.get("CUE_MOD")
    candidates = []
    if env:
        candidates.append(Path(env))
    gopath = os.environ.get("GOPATH", str(Path.home() / "go"))
    modcache = Path(gopath) / "pkg" / "mod" / "cuelang.org"
    if modcache.is_dir():
        candidates.extend(sorted(modcache.glob("go@*"), reverse=True))
    for cand in candidates:
        if (cand / "cmd" / "cue" / "cmd" / "testdata"
                / "script").is_dir():
            return cand
    raise SystemExit("upstream cuelang.org/go module not found; "
                     "set CUE_MOD to its module cache dir")


def cue_binary():
    return os.environ.get("CUE_BIN") or shutil.which("cue") \
        or str(Path.home() / "go" / "bin" / "cue")


def capture_golden(args, inputs, stdin_text):
    """Run live cue in a sandbox; return normalised stderr."""
    with tempfile.TemporaryDirectory() as td:
        box = Path(td)
        for rel, content in inputs.items():
            dest = box / rel
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_text(content)
        proc = subprocess.run(
            [cue_binary(), *args], cwd=box, input=stdin_text,
            capture_output=True, text=True, timeout=30)
    return normalize(proc.stderr, td)


def classify(tag, args, inputs):
    """Heuristic known-gap classification -> (known, phase)."""
    if tag == "def" or (args and args[0] == "def"):
        return True, "3.1"
    if len(args) == 1:
        # No inputs: cue loads the package in the cwd;
        # blue reads stdin instead (Phase 2.1 loader).
        return True, "2.1"
    joined = " ".join(args)
    def has(*flags):
        return any(a in args or any(a.startswith(f + "=")
                                    for f in flags) for a in flags)
    if has("--inject", "-t", "-T", "--inject-vars"):
        return True, "2.4"
    if has("--path", "-l", "--with-context"):
        return True, "2.5"
    if any(re.match(r"^[a-z][a-z0-9+]*(?::.*)?$", a)
           and ":" in a for a in args):
        # File-type qualifier such as jsonl:foo.data
        return True, "2.5"
    if has("--package", "-p"):
        return True, "2.1"
    if tag in ("eval", "export", "vet", "def") and has("--schema", "-d"):
        return True, "2.5"
    if has("--out"):
        vals = [a.split("=", 1)[1] for a in args
                if a.startswith("--out=")]
        if vals and vals[0] not in ("json", "yaml", "cue"):
            return True, "3.5"
        if not vals and args[-1] not in ("json", "yaml", "cue") \
                and "--out" in args:
            return True, "3.5"
    if tag in ("export", "def") and has("-e", "--expression"):
        return True, "3.1"
    if tag == "vet" and has("--concrete", "-c"):
        return True, "2.5"
    if has("--all", "-a", "--concrete", "-c", "--show-hidden",
           "--show-optional",
           "--show-attributes", "--simplify", "-s", "--outfile", "-o",
           "--merge", "--no-merge", "--list", "--force", "-f",
           "--escape", "--language-version", "--all-errors", "-E",
           "--ignore", "-i", "--chdir", "-C", "-H", "-O", "-A",
           "-E", "-I", "-f", "-o", "--trace",
           "--proto_enum", "--proto_path", "-I"):
        return True, "3.1"
    if tag == "vet" and has("--concrete", "-c"):
        return True, "2.5"
    if tag == "fmt" and has("--diff", "-d", "--files"):
        return True, "3.2"
    cue_paths = [p for p in inputs if p.endswith(".cue")
                 and not is_expect_path(p)]
    if any(p.startswith("cue.mod/") for p in inputs):
        return True, "2.1"
    if tag in ("eval", "export", "vet", "def"):
        data = [p for p in inputs if p.endswith(DATA_EXTS)
                and not is_expect_path(p)]
        if data:
            return True, "2.5"
    text = "\n".join(inputs[p] for p in cue_paths)
    if any(p.rsplit("/", 1)[-1].endswith("_tool.cue")
           for p in cue_paths):
        return True, "4.2"
    if tag == "fmt" and "//" in text:
        return True, "3.2"
    if "@tag(" in text or "@embed" in text or "@extern(embed)" in text:
        return True, "2.4"
    if STDLIB_IMPORT.search(text):
        return True, "2.3"
    if COMPREHENSION.search(text):
        return True, "1.4"
    if ANY_IMPORT.search(text):
        return True, "2.2"
    return False, None


def is_expect_path(p):
    return p.startswith("expect") or "/expect" in "/" + p \
        or p.split("/")[0].startswith("expect")


# Triaged after the first conformance run: cases whose
# divergence is presentational (output layout) rather than
# a missing feature, so no heuristic above catches them.
OVERRIDES = {
    "eval_toplevel_layout-1": (True, "3.1"),
    "eval_toplevel_layout-3": (True, "3.1"),
    "eval_rec-1": (True, "3.1"),
    "fmt_multi-1": (True, "3.2"),
    "fmt_multi-2": (True, "3.2"),
}


def harvest_script(path):
    """Yield (ordinal, manifest, inputs, extra_sections)."""
    text = path.read_text(errors="replace")
    script, sections = split_txtar(text)
    tag = path.stem.split("_", 1)[0]
    segments = []
    current = None
    ordinal = 0
    stop_after = False
    skip_next = False
    for raw in script.splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        neg = line.startswith("! exec cue ")
        is_exec = neg or line.startswith("exec cue ")
        if is_exec:
            if stop_after:
                break
            ordinal += 1
            rest = line[len("! exec cue "):] if neg \
                else line[len("exec cue "):]
            if skip_next or "$" in rest or ">" in rest \
                    or "|" in rest or ";" in rest:
                skip_next = False
                current = None
                continue
            try:
                args = shlex.split(rest)
            except ValueError:
                break
            if not args or args[0] in STOP_CMDS:
                break
            current = {"args": args, "neg": neg, "cmps": {},
                       "skip": False}
            segments.append((ordinal, current))
            if (args[0] in MUTATING_CMDS or "-o" in args
                    or "--outfile" in args) \
                    and "--check" not in args \
                    and "--diff" not in args:
                current["mutates"] = True
                stop_after = True
            continue
        if line.startswith("cmp ") and current is not None:
            try:
                parts = shlex.split(line)
            except ValueError:
                current["skip"] = True
                continue
            if len(parts) == 3 and parts[1] in ("stdout", "stderr"):
                current["cmps"][parts[1]] = parts[2]
            else:
                current["skip"] = True
            continue
        if (line.startswith("stdout ") or line.startswith("stderr ")) \
                and current is not None:
            current["skip"] = True
            continue
        if line.startswith("env ") or line.startswith("cd "):
            skip_next = True
            current = None
            continue
        # Any other testscript command (cp, rm, exec sh, ...)
        # makes later segments stateful: stop harvesting here.
        break
    out = []
    for ordinal, seg in segments:
        if seg.get("skip"):
            continue
        args = seg["args"]
        inputs = dict(sections)
        known, phase = classify(tag, args, inputs)
        case_name = f"{path.stem}-{ordinal}"
        if case_name in OVERRIDES:
            known, phase = OVERRIDES[case_name]
        manifest = {
            "args": args,
            "mode": "both-fail" if seg["neg"] else "equal",
            "known": known,
            "phase": phase,
            "tag": tag,
            "source": f"upstream:{path.name}#{ordinal}",
        }
        if seg.get("mutates"):
            manifest["check_files"] = True
        extra = {}
        err_file = seg["cmps"].get("stderr")
        if err_file and err_file in sections:
            extra["expect-stderr"] = sections[err_file]
        out.append((case_name, manifest, inputs, extra))
    return out


def load_seeds():
    text = (HERE / "seeds.txtar").read_text()
    _, sections = split_txtar(text)
    cases = {}
    for path, content in sections.items():
        case, _, rest = path.partition("/")
        cases.setdefault(case, {})[rest] = content
    grouped = {}
    for case, files in cases.items():
        manifest = json.loads(files["case.json"])
        tag = manifest["tag"]
        inputs = {p[len("input/"):]: c for p, c in files.items()
                  if p.startswith("input/")}
        extra = {}
        if "expect-stderr" in files:
            extra["expect-stderr"] = files["expect-stderr"]
        if manifest.get("mode") == "error-shape" \
                and "expect-stderr" not in extra:
            stdin_text = files.get("stdin")
            err = capture_golden(manifest["args"], inputs,
                                 stdin_text)
            extra["expect-stderr"] = err if err.endswith("\n") \
                or not err else err + "\n"
        grouped.setdefault(tag, []).append(
            (case, manifest, inputs, extra,
             files.get("stdin")))
    return grouped


EXAMPLE_CASES = [
    ("examples-manifest1-export", "examples",
     ["export", "main.cue"], "equal", False, None,
     [("examples/cue/03-import-yaml/manifest-1.cue", "main.cue")]),
    ("examples-manifest-eval", "examples",
     ["eval", "main.cue"], "equal", True, "3.1",
     [("examples/cue/03-import-yaml/manifest.cue", "main.cue")]),
    ("examples-vet-json", "examples",
     ["vet", "data.json", "data-schema.cue"], "equal", True, "2.5",
     [("examples/cue/01-validate-json/data.json", "data.json"),
      ("examples/cue/01-validate-json/data-schema.cue",
       "data-schema.cue")]),
    ("examples-vet-yaml-fail", "examples",
     ["vet", "data.yml", "data-schema.cue"], "both-fail", False, None,
     [("examples/cue/02-validate-yaml/data.yml", "data.yml"),
      ("examples/cue/02-validate-yaml/data-schema.cue",
       "data-schema.cue")]),
]


def load_examples():
    grouped = {}
    for case, tag, args, mode, known, phase, files in EXAMPLE_CASES:
        inputs = {}
        for src, dst in files:
            inputs[dst] = (ROOT / src).read_text()
        manifest = {"args": args, "mode": mode, "known": known,
                    "phase": phase, "tag": tag,
                    "source": f"repo:{files[0][0]}"}
        grouped.setdefault(tag, []).append(
            (case, manifest, inputs, {}, None))
    return grouped


def main():
    upstream = find_upstream()
    script_dir = upstream / "cmd" / "cue" / "cmd" / "testdata" / "script"
    grouped = {}
    stats = {"scripts": 0, "skipped_scripts": 0}

    def add(tag, case, manifest, inputs, extra, stdin_text):
        files = {"case.json": json.dumps(manifest) + "\n"}
        for rel in sorted(inputs):
            files[f"input/{rel}"] = inputs[rel]
        if stdin_text is not None:
            files["stdin"] = stdin_text
        for key, val in extra.items():
            files[key] = val
        grouped.setdefault(tag, {})[case] = files

    for tag, cases in load_seeds().items():
        for case, manifest, inputs, extra, stdin_text in cases:
            add(tag, case, manifest, inputs, extra, stdin_text)
    for tag, cases in load_examples().items():
        for case, manifest, inputs, extra, stdin_text in cases:
            add(tag, case, manifest, inputs, extra, stdin_text)

    for path in sorted(script_dir.glob("*.txtar")):
        if not path.stem.startswith(PREFIXES):
            continue
        cases = harvest_script(path)
        if cases:
            stats["scripts"] += 1
        else:
            stats["skipped_scripts"] += 1
        for case, manifest, inputs, extra in cases:
            add(manifest["tag"], case, manifest, inputs, extra, None)

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    for old in OUT_DIR.glob("*.txtar"):
        old.unlink()
    total = 0
    known_total = 0
    for tag in sorted(grouped):
        cases = grouped[tag]
        (OUT_DIR / f"{tag}.txtar").write_text(pack_txtar(cases))
        known = sum(1 for files in cases.values()
                    if json.loads(files["case.json"]).get("known"))
        total += len(cases)
        known_total += known
        print(f"{tag}: {len(cases)} cases ({known} known-gap)")
    print(f"total: {total} cases ({known_total} known-gap) "
          f"from {stats['scripts']} scripts "
          f"({stats['skipped_scripts']} with no usable segment)")
    print(f"upstream: {upstream}")


if __name__ == "__main__":
    main()
