#!/usr/bin/env python3
"""Bake extra Alpine packages into a copy of unkernel's stock Alpine image.

  python3 scripts/build-image.py --base STOCK.erofs --out OUT.erofs \
      --package emacs-nox [--package ...] [--prune GLOB ...]

scripts/stage.mjs runs this for katas whose kata.json lists guestPackages.
It extracts the stock image, resolves the packages' dependency closure from
the matching Alpine release's aarch64 APKINDEX, unpacks every .apk on top
(files already in the image win), drops paths matching --prune, and packs
the tree again with the KWDISTRO header unkernel reads.

Needs erofs-utils with zstd (mkfs.erofs, fsck.erofs); override the binaries
with MKFS_EROFS and FSCK_EROFS.
"""

import argparse
import fnmatch
import gzip
import io
import os
import shutil
import struct
import subprocess
import tarfile
import tempfile
import urllib.request
from pathlib import Path

MIRROR = os.environ.get("ALPINE_MIRROR", "https://dl-cdn.alpinelinux.org/alpine")
MKFS = os.environ.get("MKFS_EROFS", "mkfs.erofs")
FSCK = os.environ.get("FSCK_EROFS", "fsck.erofs")
PREFETCH = 8 * 1024 * 1024
HEADER = 128


def fsck_extract_cmd(tree: Path, image: Path):
    """The fsck.erofs command line that unpacks image into tree.

    erofs-utils 1.9.0-1.9.1 (Ubuntu 26.04) has a bug: when the image uses
    fragments, a bare --extract also extracts the packed inode, and it does
    so onto the extract path itself, leaving a regular file where the root
    directory belongs ("path is not a directory"). Naming the root with
    --path=/ skips that step. --path only exists from 1.9, so older tools
    (1.8.x) get the plain form, which works there.
    """
    help_text = subprocess.run([FSCK, "--help"], capture_output=True, text=True)
    cmd = [FSCK, f"--extract={tree}", "--overwrite"]
    if "--path" in help_text.stdout + help_text.stderr:
        cmd.append("--path=/")
    return cmd + [str(image)]


def load_indexes(work: Path, release: str):
    pkgs, provides = {}, {}
    for repo in ("main", "community"):
        url = f"{MIRROR}/{release}/{repo}/aarch64/APKINDEX.tar.gz"
        raw = gzip.decompress(urllib.request.urlopen(url).read())
        text = tarfile.open(fileobj=io.BytesIO(raw)).extractfile("APKINDEX").read().decode()
        for block in text.split("\n\n"):
            fields = {}
            for line in block.splitlines():
                if len(line) > 2 and line[1] == ":":
                    fields.setdefault(line[0], []).append(line[2:])
            if "P" not in fields:
                continue
            name = fields["P"][0]
            pkgs[name] = {
                "name": name,
                "ver": fields.get("V", [""])[0],
                "repo": repo,
                "deps": fields["D"][0].split() if fields.get("D") else [],
            }
            for prov in fields.get("p", []):
                for item in prov.split():
                    provides.setdefault(item.split("=")[0], []).append(name)
    return pkgs, provides


def closure(roots, pkgs, provides):
    def resolve(token):
        token = token.split("=")[0].split(">")[0].split("<")[0].split("~")[0]
        if token.startswith("!") or token == "musl":
            return None
        if token in pkgs:
            return token
        cands = sorted(set(provides.get(token, [])), key=len)
        return cands[0] if cands else None

    order, seen, queue = [], set(), list(roots)
    while queue:
        name = queue.pop(0)
        if name in seen:
            continue
        if name not in pkgs:
            raise SystemExit(f"unknown Alpine package {name}")
        seen.add(name)
        order.append(name)
        for dep in pkgs[name]["deps"]:
            nxt = resolve(dep)
            if nxt and nxt not in seen:
                queue.append(nxt)
    return order


def pruned(rel: str, patterns):
    base = rel.rsplit("/", 1)[-1]
    return any(fnmatch.fnmatch(rel, p) or ("/" not in p and fnmatch.fnmatch(base, p)) for p in patterns)


def overlay(pkg_tree: Path, dest: Path, patterns):
    """Copy pkg_tree onto dest without replacing anything dest already has."""
    added = 0
    for dirpath, dirnames, filenames in os.walk(pkg_tree):
        rel_dir = Path(dirpath).relative_to(pkg_tree)
        keep = []
        for d in dirnames:
            rel = (rel_dir / d).as_posix()
            src = Path(dirpath) / d
            if pruned(rel, patterns):
                continue
            if src.is_symlink():
                filenames.append(d)
                continue
            keep.append(d)
            (dest / rel).mkdir(parents=True, exist_ok=True)
        dirnames[:] = keep
        for f in filenames:
            rel = (rel_dir / f).as_posix()
            if rel_dir == Path(".") and f.startswith("."):
                continue  # .PKGINFO, .SIGN.*, install scripts
            if pruned(rel, patterns):
                continue
            src, target = Path(dirpath) / f, dest / rel
            if target.exists() or target.is_symlink():
                continue
            target.parent.mkdir(parents=True, exist_ok=True)
            if src.is_symlink():
                target.symlink_to(os.readlink(src))
            else:
                shutil.copy2(src, target)
            added += 1
    return added


def write_header(path: Path, base_header: bytes, suffix: str):
    data = bytearray(path.read_bytes())
    if data[1024:1028] != bytes.fromhex("e2e1f5e0"):
        raise SystemExit("not an erofs superblock")
    header = bytearray(HEADER)
    header[0:8] = b"KWDISTRO"
    struct.pack_into("<IIQQ", header, 8, 1, HEADER, len(data), min(len(data), PREFETCH))
    header[32:64] = base_header[32:64]  # distro id, e.g. "alpine"
    name = base_header[64:96].rstrip(b"\0").decode() or "alpine"
    image = f"{name}+{suffix}".encode()[:63]
    header[64:64 + len(image)] = image
    data[:HEADER] = header
    path.write_bytes(data)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--package", action="append", required=True)
    ap.add_argument("--prune", action="append", default=[])
    args = ap.parse_args()

    with tempfile.TemporaryDirectory(prefix="dojo-image-") as tmp:
        work = Path(tmp)
        tree = work / "tree"
        print("extract", args.base)
        subprocess.check_call(fsck_extract_cmd(tree, args.base))
        version = (tree / "etc" / "alpine-release").read_text().strip()
        release = "v" + ".".join(version.split(".")[:2])
        print("alpine", version, "->", release)

        pkgs, provides = load_indexes(work, release)
        names = closure(args.package, pkgs, provides)
        added = 0
        for name in names:
            pkg = pkgs[name]
            fn = f"{name}-{pkg['ver']}.apk"
            print("get", fn)
            blob = urllib.request.urlopen(f"{MIRROR}/{release}/{pkg['repo']}/aarch64/{fn}").read()
            unpack = work / "pkg" / name
            unpack.mkdir(parents=True)
            # An .apk is concatenated gzip streams: signature, control, data.
            raw = gzip.decompress(blob)
            tarfile.open(fileobj=io.BytesIO(raw)).extractall(unpack, filter="data")
            added += overlay(unpack, tree, args.prune)
        listing = "".join(f"{n} {pkgs[n]['ver']}\n" for n in names)
        (tree / "etc" / "unkernel-dojo-packages").write_text(listing)
        print(f"added {added} files from {len(names)} packages")

        image = work / "image.erofs"
        subprocess.check_call([
            MKFS, "-L", "kwroot", "-z", "zstd,15", "-C131072", "-Efragments",
            "-T", "1762334364", str(image), str(tree),
        ])
        write_header(image, args.base.read_bytes()[:HEADER], "+".join(args.package))
        args.out.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(image, args.out)
        print("wrote", args.out, args.out.stat().st_size)


if __name__ == "__main__":
    main()
