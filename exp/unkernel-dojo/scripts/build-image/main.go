// Command build-image bakes extra Alpine packages into a copy of unkernel's
// stock Alpine image.
//
// Usage (from the repository root):
//
//	go run ./exp/unkernel-dojo/scripts/build-image -base STOCK.erofs \
//	    -out OUT.erofs -package emacs-nox [-package ...] [-prune GLOB ...]
//
// scripts/stage.mjs runs this for katas whose kata.json lists guestPackages.
// It extracts the stock image, resolves the packages' dependency closure from
// the matching Alpine release's aarch64 APKINDEX, unpacks every .apk on top
// (files already in the image win), drops paths matching -prune, and packs
// the tree again with the KWDISTRO header unkernel reads.
//
// Needs erofs-utils with zstd (mkfs.erofs, fsck.erofs); override the binaries
// with MKFS_EROFS and FSCK_EROFS, and the package mirror with ALPINE_MIRROR.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultMirror = "https://dl-cdn.alpinelinux.org/alpine"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "build-image:", err)
		os.Exit(1)
	}
}

// listFlag is a flag that can be given more than once.
type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func run(args []string) error {
	fs := flag.NewFlagSet("build-image", flag.ContinueOnError)
	base := fs.String("base", "", "stock erofs image to extend (required)")
	out := fs.String("out", "", "where to write the new image (required)")
	var packages, prune listFlag
	fs.Var(&packages, "package", "Alpine package to add (repeatable, required)")
	fs.Var(&prune, "prune", "glob of paths to leave out (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *base == "" || *out == "" || len(packages) == 0 {
		fs.Usage()
		return errors.New("-base, -out and at least one -package are required")
	}
	tools := erofsTools{
		mkfs: envOr("MKFS_EROFS", "mkfs.erofs"),
		fsck: envOr("FSCK_EROFS", "fsck.erofs"),
	}
	return build(*base, *out, packages, prune, envOr("ALPINE_MIRROR", defaultMirror), tools)
}

func build(base, out string, packages, prune []string, mirror string, tools erofsTools) error {
	work, err := os.MkdirTemp("", "dojo-image-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	tree := filepath.Join(work, "tree")
	fmt.Println("extract", base)
	if err := tools.extract(base, tree); err != nil {
		return err
	}
	release, err := alpineRelease(tree)
	if err != nil {
		return err
	}

	keys, err := loadKeys(filepath.Join(tree, "etc", "apk", "keys"))
	if err != nil {
		return err
	}
	pkgs, provides, err := loadIndexes(mirror, release, keys)
	if err != nil {
		return err
	}
	names, err := closure(packages, pkgs, provides)
	if err != nil {
		return err
	}
	matcher, err := newPruner(prune)
	if err != nil {
		return err
	}

	added := 0
	for _, name := range names {
		pkg := pkgs[name]
		fn := fmt.Sprintf("%s-%s.apk", name, pkg.ver)
		fmt.Println("get", fn)
		blob, err := httpGet(fmt.Sprintf("%s/%s/%s/aarch64/%s", mirror, release, pkg.repo, fn))
		if err != nil {
			return err
		}
		if err := verifyAPK(blob, pkg.checksum); err != nil {
			return fmt.Errorf("%s: %w", fn, err)
		}
		unpacked := filepath.Join(work, "pkg", name)
		if err := os.MkdirAll(unpacked, 0o755); err != nil {
			return fmt.Errorf("%s: %w", fn, err)
		}
		if err := extractAPK(blob, unpacked); err != nil {
			return fmt.Errorf("%s: %w", fn, err)
		}
		n, err := overlay(unpacked, tree, matcher)
		if err != nil {
			return fmt.Errorf("%s: %w", fn, err)
		}
		added += n
	}

	var listing strings.Builder
	for _, name := range names {
		fmt.Fprintf(&listing, "%s %s\n", name, pkgs[name].ver)
	}
	if err := os.WriteFile(filepath.Join(tree, "etc", "unkernel-dojo-packages"), []byte(listing.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("added %d files from %d packages\n", added, len(names))

	image := filepath.Join(work, "image.erofs")
	if err := tools.pack(tree, image); err != nil {
		return err
	}
	if err := writeHeader(base, image, strings.Join(packages, "+")); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	if err := copyFile(image, out); err != nil {
		return err
	}
	info, err := os.Stat(out)
	if err != nil {
		return err
	}
	fmt.Println("wrote", out, info.Size())
	return nil
}

// alpineRelease reads the Alpine release of an extracted image, as the
// repository name ("3.24.4" is "v3.24").
func alpineRelease(tree string) (string, error) {
	text, err := os.ReadFile(filepath.Join(tree, "etc", "alpine-release"))
	if err != nil {
		return "", err
	}
	version := strings.TrimSpace(string(text))
	parts := strings.Split(version, ".")
	if len(parts) > 2 {
		parts = parts[:2]
	}
	release := "v" + strings.Join(parts, ".")
	fmt.Println("alpine", version, "->", release)
	return release, nil
}
