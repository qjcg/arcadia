#!/usr/bin/env python3
"""Fill the landing page with a card for every exp/ and cmd/ folder.

Playable experiments (Under the Bridge, Unkernel Dojo) stay hardcoded in
the template. Every other exp/ folder becomes a "source" or "CLI" card
linking to its tree on GitHub, and every cmd/ folder (the stable commands)
becomes a card labelled "Stable command". Titles and blurbs come from each
README, or from a package comment / main.go when there is no README.

Usage (from site/):

  python3 scripts/render-cards.py \\
      --template index.html --exp ../exp --cmd ../cmd --out ../_site/index.html
"""

from __future__ import annotations

import argparse
import html
import re
import sys
from pathlib import Path

GITHUB_TREE = "https://github.com/qjcg/arcadia/tree/main"
PLAYABLE = frozenset({"under-the-bridge", "unkernel-dojo"})
EXP_PLACEHOLDER = "<!-- exp-cards -->"
CMD_PLACEHOLDER = "<!-- cmd-cards -->"

# Headings that are sections, not project titles.
RESERVED_TITLES = frozenset(
    {
        "features",
        "useful links",
        "install",
        "usage",
        "quickstart",
        "layout",
        "run",
        "notes",
        "development",
        "develop",
        "contributing",
        "license",
        "changelog",
        "overview",
        "table of contents",
        "background",
        "requirements",
        "configuration",
        "examples",
        "docs",
        "documentation",
    }
)

SKIP_LINE = re.compile(
    r"""
    ^(?:
        \s*$
      | \s*<!--
      | \s*\[!\[          # linked badge
      | \s*!\[            # image
      | \s*\[[^\]]+\]:    # reference-style link definition
      | \s*[-*]{3,}\s*$
      | \s*={3,}\s*$
    )
    """,
    re.X,
)


def is_cli_name(folder: Path, blurb: str) -> bool:
    if re.search(r"^A library\b|\bis a library\b", blurb, re.I):
        return False
    if (folder / "main.go").is_file():
        return True
    cmd = folder / "cmd"
    if cmd.is_dir() and any(cmd.rglob("main.go")):
        return True
    return False


def strip_md(text: str) -> str:
    """Markdown to plain text, keeping only the words."""
    text = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", text)
    text = re.sub(r"\[([^\]]+)\]\[[^\]]*\]", r"\1", text)
    text = re.sub(r"\[([^\]]+)\]", r"\1", text)
    text = re.sub(r"`([^`]+)`", r"\1", text)
    text = re.sub(r"\*\*([^*]+)\*\*", r"\1", text)
    text = re.sub(r"(?<!\w)\*([^*]+)\*(?!\w)", r"\1", text)
    text = re.sub(r"(?<!\w)_([^_]+)_(?!\w)", r"\1", text)
    text = re.sub(r"^>\s?", "", text, flags=re.M)
    text = re.sub(r"\s+", " ", text).strip()
    text = text.replace("its'", "its")
    # A colon or "it provides" that introduced a list we skipped.
    text = re.sub(
        r"[,;:]?\s*((it )?(also )?(provides|includes?|features|such as)|the following)\.?$",
        "",
        text,
        flags=re.I,
    ).rstrip(" ,;:")
    return text


def sentences_of(text: str) -> list[str]:
    parts = re.split(r"(?<=[.!?])(?=\s|$)|(?<=[.!?][\"'”’])(?=\s|$)", text)
    return [s.strip() for s in parts if s.strip()]


def is_instruction(sentence: str) -> bool:
    return bool(
        re.match(
            r"^(Run|Install|Usage|Type|Execute|Add |See |From the |For scope)\b",
            sentence,
            re.I,
        )
    )


def first_sentences(text: str, max_chars: int = 240, max_sentences: int = 2) -> str:
    parts = [s for s in sentences_of(text) if not is_instruction(s)]
    if not parts:
        parts = sentences_of(text)
    out: list[str] = []
    for part in parts:
        candidate = " ".join(out + [part])
        if out and (len(out) >= max_sentences or len(candidate) > max_chars):
            break
        out.append(part)
    text = " ".join(out) if out else text
    if len(text) > max_chars:
        cut = text[: max_chars - 1].rsplit(" ", 1)[0]
        text = cut.rstrip(".,;:") + "…"
    return text


def ends_a_sentence(text: str) -> bool:
    return bool(re.search(r'[.!?]"?$|[.!?]"$', text) or re.search(r'[.!?]$', text))


def looks_like_slogan(text: str) -> bool:
    """Short tagline that should be followed by the real one-sentence blurb."""
    if len(text) > 90:
        return False
    if text[:1] in "\"“'":
        return True
    # A punchy slogan, not a full definition.
    return len(text) <= 70


def pick_blurb(paras: list[str]) -> str:
    if not paras:
        return ""
    first = paras[0].strip()
    if looks_like_slogan(first) and len(paras) > 1:
        second = paras[1].strip()
        # Only append a following definition, not leftover usage text.
        if re.match(
            r"^((A|An|The|This|It|Named)\b|[A-Za-z][\w.-]{0,24}(\s*\([^)]+\))?\s+(is|are|generates|combines|brings|transforms|defines)\b)",
            second,
        ) or not ends_a_sentence(first):
            if not ends_a_sentence(first):
                first = first.rstrip(".,;:—–- ") + "."
            return first_sentences(first + " " + second)
    if not ends_a_sentence(first):
        first = first.rstrip(".,;:—–- ") + "."
    return first_sentences(first)


def iter_blocks(lines: list[str]):
    """Yield ('heading'|'prose', text) from a markdown body."""
    i = 0
    n = len(lines)
    while i < n:
        raw = lines[i]
        line = raw.strip()
        if line.startswith("```"):
            i += 1
            while i < n and not lines[i].strip().startswith("```"):
                i += 1
            i += 1
            continue
        if SKIP_LINE.match(raw) or line.startswith("|"):
            i += 1
            continue
        # Only an H1 can be the project title; later ## sections are skipped.
        if re.match(r"^#\s+", line) and not line.startswith("##"):
            yield "heading", re.sub(r"^#\s+", "", line).strip()
            i += 1
            continue
        if re.match(r"^#{2,6}\s+", line):
            i += 1
            continue
        if re.match(r"^[-*+]\s+", line) or re.match(r"^\d+\.\s+", line):
            while i < n and (
                lines[i].strip() == ""
                or re.match(r"^[-*+]\s+", lines[i].strip())
                or re.match(r"^\d+\.\s+", lines[i].strip())
                or lines[i].startswith("  ")
            ):
                i += 1
            continue
        buf = []
        while i < n:
            s = lines[i].rstrip()
            t = s.strip()
            if not t:
                break
            if t.startswith("```") or t.startswith("#") or t.startswith("|"):
                break
            if re.match(r"^[-*+]\s+", t) or re.match(r"^\d+\.\s+", t):
                break
            if SKIP_LINE.match(s):
                break
            buf.append(re.sub(r"^>\s?", "", s))
            i += 1
        if buf:
            yield "prose", " ".join(buf)
        else:
            i += 1


def pick_title(h1: str | None, folder: str) -> str:
    if not h1:
        return folder
    short = re.split(r"\s+[—–|:]\s+", h1, maxsplit=1)[0].strip()
    folder_l, short_l = folder.lower(), short.lower()
    if folder_l == short_l or folder_l.startswith(short_l):
        return short
    if short_l.startswith(folder_l):
        return short
    # A real project title that does not repeat the folder name, e.g.
    # "RouletTEa Roubaisienne" in exp/roubaix.
    if " " in h1 or any(c.isupper() for c in h1[1:]):
        return h1
    return folder


def parse_readme(text: str, folder: str) -> tuple[str, str]:
    text = re.sub(r"^---\n.*?\n---\n", "", text, count=1, flags=re.S)
    title = None
    paras: list[str] = []
    for kind, payload in iter_blocks(text.splitlines()):
        if kind == "heading" and title is None:
            # An H1 after the intro is a section, not the project title.
            if paras or payload.strip().lower() in RESERVED_TITLES:
                continue
            title = payload
            continue
        if kind == "prose":
            plain = strip_md(payload)
            if plain:
                paras.append(plain)
    return pick_title(title, folder), pick_blurb(paras)


def package_doc(go_file: Path) -> str:
    text = go_file.read_text(encoding="utf-8", errors="replace")
    m = re.search(r"(?s)((?:^//.*\n)+)\s*package\s+\w+", text)
    if not m:
        return ""
    lines = [re.sub(r"^//\s?", "", line) for line in m.group(1).splitlines()]
    return strip_md(" ".join(lines).strip())


def fallback_from_go(folder: Path) -> str:
    mains: list[Path] = []
    if (folder / "main.go").is_file():
        mains.append(folder / "main.go")
    if (folder / "cmd").is_dir():
        mains.extend(sorted((folder / "cmd").rglob("main.go")))
    for path in mains or sorted(folder.glob("*.go")):
        doc = package_doc(path)
        if doc:
            doc = re.sub(r"^Package\s+\w+\s+", "", doc, count=1, flags=re.I)
            return first_sentences(doc)
    if (folder / "main.go").is_file():
        src = (folder / "main.go").read_text(encoding="utf-8", errors="replace")
        if re.search(r"pangrams?\s*:=", src) and "rand." in src:
            return "Prints a randomly chosen pangram."
    return ""


def describe(folder: Path) -> tuple[str, str]:
    readme = folder / "README.md"
    title, blurb = folder.name, ""
    if readme.is_file():
        title, blurb = parse_readme(
            readme.read_text(encoding="utf-8"), folder.name
        )
    if not blurb:
        blurb = fallback_from_go(folder)
    if not blurb:
        blurb = "No README yet."
    return title, blurb


def card_html(
    name: str,
    title: str,
    blurb: str,
    badge: str,
    group: str = "exp",
    kind: str = "Experiment",
) -> str:
    href = f"{GITHUB_TREE}/{group}/{name}"
    return f"""        <li>
          <article class="card card-source">
            <div class="art art-plain" aria-hidden="true">
              <span>{group}/{html.escape(name)}</span>
            </div>
            <div class="card-body">
              <p class="kicker">{kind} &middot; {html.escape(badge)}</p>
              <h3>
                <a class="stretch" href="{html.escape(href)}">{html.escape(title)}</a>
              </h3>
              <p>
                {html.escape(blurb)}
              </p>
              <p class="cta">
                <span class="btn">View source <b aria-hidden="true">&rarr;</b></span>
              </p>
            </div>
          </article>
        </li>"""


def collect(root: Path, badge, skip: frozenset = frozenset()):
    """One (name, title, blurb, badge) tuple per subfolder of root.

    badge is a label, or a function (folder, blurb) -> label.
    """
    cards = []
    if not root.is_dir():
        return cards
    for folder in sorted(p for p in root.iterdir() if p.is_dir()):
        if folder.name in skip or folder.name.startswith("."):
            continue
        title, blurb = describe(folder)
        label = badge(folder, blurb) if callable(badge) else badge
        cards.append((folder.name, title, blurb, label))
    return cards


def cli_or_source(folder: Path, blurb: str) -> str:
    return "CLI" if is_cli_name(folder, blurb) else "source"


def render(template: str, sections) -> str:
    """sections: placeholder -> list of card_html keyword groups."""
    for ph, (cards, group, kind) in sections.items():
        if ph not in template:
            raise SystemExit(f"template is missing {ph}")
        markup = "\n\n".join(
            card_html(name, title, blurb, badge, group=group, kind=kind)
            for name, title, blurb, badge in cards
        )
        template = template.replace(ph, markup)
    return template


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--template", type=Path, required=True)
    ap.add_argument("--exp", type=Path, required=True)
    ap.add_argument("--cmd", type=Path, default=Path("../cmd"))
    ap.add_argument("--out", type=Path, required=True)
    ap.add_argument(
        "--print",
        action="store_true",
        help="print the catalog to stdout (still writes --out)",
    )
    args = ap.parse_args()
    exp_cards = collect(args.exp, cli_or_source, PLAYABLE)
    cmd_cards = collect(args.cmd, cli_or_source)
    html_out = render(
        args.template.read_text(encoding="utf-8"),
        {
            EXP_PLACEHOLDER: (exp_cards, "exp", "Experiment"),
            CMD_PLACEHOLDER: (cmd_cards, "cmd", "Stable command"),
        },
    )
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(html_out, encoding="utf-8")
    if args.print:
        for group, cards in (("exp", exp_cards), ("cmd", cmd_cards)):
            for name, title, blurb, badge in cards:
                print(f"{group}/{name}\t{badge}\t{title}\t{blurb}")
        print(
            f"# {len(exp_cards)} exp cards, {len(cmd_cards)} cmd cards"
            f" -> {args.out}",
            file=sys.stderr,
        )


if __name__ == "__main__":
    main()
