// Command stage fills staging/ with everything the katas serve:
//
//	vendor/    unkernel's browser runtime, xterm.js, ghostty-web
//	licenses/  their notices
//	bin/       the Go tools, cross-compiled for linux/arm64 from this checkout
//	distros/   the stock Alpine image, plus one per kata with extra packages
//	           (baked by scripts/build-image)
//
// usage: go run ./scripts/stage [-force] [kata ...]
//
// With no kata, it stages all of them. -force rebuilds the guest images. The
// browser files come out of their pinned npm registry tarballs, downloaded
// over HTTPS and checked against their sha512 integrity; nothing runs Node or
// npm. Downloads are cached in ~/.cache/unkernel (see dojo.CacheDir).
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
)

func main() {
	log.SetFlags(0)
	force := flag.Bool("force", false, "rebuild the guest images")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: stage [-force] [kata ...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	// Accept --force after the kata names too, as the old script did.
	var names []string
	for _, arg := range flag.Args() {
		if arg == "--force" || arg == "-force" {
			*force = true
			continue
		}
		names = append(names, arg)
	}
	if err := run(context.Background(), names, *force); err != nil {
		log.Fatal(err)
	}
}

type stager struct {
	paths dojo.Paths
}

func (s stager) rel(p string) string {
	if r, err := filepath.Rel(s.paths.Dojo, p); err == nil {
		return r
	}
	return p
}

// extract copies files out of a package: want maps a path inside the package
// to a destination under staging/.
func (s stager) extract(ctx context.Context, pkg dojo.Package, want map[string]string) error {
	written, err := pkg.Extract(ctx, func(name string) string {
		if dest, ok := want[name]; ok {
			return filepath.Join(s.paths.Staging, dest)
		}
		return ""
	})
	if err != nil {
		return err
	}
	for _, w := range written {
		fmt.Printf("staged %s (%s@%s)\n", s.rel(w), pkg.Name, pkg.Version)
	}
	if len(written) != len(want) {
		var missing []string
		for name := range want {
			if !slices.Contains(written, filepath.Join(s.paths.Staging, want[name])) {
				missing = append(missing, name)
			}
		}
		slices.Sort(missing)
		return fmt.Errorf("%s@%s has no %s", pkg.Name, pkg.Version, strings.Join(missing, ", "))
	}
	return nil
}

func command(dir string, env []string, name string, args ...string) error {
	fmt.Printf("$ %s %s\n", name, strings.Join(args, " "))
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func run(ctx context.Context, names []string, force bool) error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	s := stager{paths: paths}
	katas, err := paths.LoadKatas(names)
	if err != nil {
		return err
	}

	// Vendored browser assets and their licenses.
	if err := s.extract(ctx, dojo.Unkernel, map[string]string{
		"dist/web.mjs":          "vendor/unkernel/web.mjs",
		"dist/_chunks/core.mjs": "vendor/unkernel/_chunks/core.mjs",
		"dist/unkernel.wasm":    "vendor/unkernel/unkernel.wasm",
		"LICENSE":               "licenses/unkernel-GPL-2.0.txt",
		"LICENSE-MIT":           "licenses/unkernel-MIT.txt",
		"THIRD-PARTY.md":        "licenses/THIRD-PARTY.md",
	}); err != nil {
		return err
	}
	terminals := map[string]bool{}
	for _, k := range katas {
		terminals[k.Terminal] = true
	}
	if terminals["xterm"] {
		if err := s.extract(ctx, dojo.Xterm, map[string]string{
			"lib/xterm.mjs": "vendor/xterm/xterm.mjs",
			"css/xterm.css": "vendor/xterm/xterm.css",
			"LICENSE":       "licenses/xterm.txt",
		}); err != nil {
			return err
		}
		if err := s.extract(ctx, dojo.XtermFit, map[string]string{
			"lib/addon-fit.mjs": "vendor/xterm/addon-fit.mjs",
		}); err != nil {
			return err
		}
	}
	if terminals["ghostty"] {
		// ghostty-web.js plus the small chunk it imports lazily, and its
		// WASM terminal core.
		written, err := dojo.GhosttyWeb.Extract(ctx, func(name string) string {
			dir, file := path.Split(name)
			switch {
			case dir == "dist/" && (strings.HasSuffix(file, ".js") || file == "ghostty-vt.wasm"):
				return filepath.Join(paths.Staging, "vendor", "ghostty", file)
			case name == "LICENSE":
				return filepath.Join(paths.Staging, "licenses", "ghostty-web.txt")
			}
			return ""
		})
		if err != nil {
			return err
		}
		if !slices.Contains(written, filepath.Join(paths.Staging, "vendor", "ghostty", "ghostty-vt.wasm")) {
			return fmt.Errorf("ghostty-web@%s has no dist/ghostty-vt.wasm", dojo.GhosttyWeb.Version)
		}
		for _, w := range written {
			fmt.Printf("staged %s (%s@%s)\n", s.rel(w), dojo.GhosttyWeb.Name, dojo.GhosttyWeb.Version)
		}
	}

	// Go tools, built from this repository's own source.
	var tools []string
	for _, k := range katas {
		for _, t := range k.Tools {
			if !slices.Contains(tools, t) {
				tools = append(tools, t)
			}
		}
	}
	for _, tool := range tools {
		out := filepath.Join(paths.Staging, "bin", tool)
		pkg := dojo.Tools[tool].Pkg
		if err := command(paths.Repo, []string{"CGO_ENABLED=0", "GOOS=linux", "GOARCH=arm64"},
			"go", "build", "-trimpath", "-ldflags=-s -w", "-o", out, pkg); err != nil {
			return err
		}
		data, err := os.ReadFile(out)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		fmt.Printf("built %s (%s) sha256 %s\n", tool, pkg, hex.EncodeToString(sum[:]))
	}

	// Guest images.
	stock, err := dojo.FetchDistro(ctx, "alpine")
	if err != nil {
		return err
	}
	stockOut := filepath.Join(paths.Staging, "distros", "alpine.erofs")
	if err := copyFile(stock, stockOut); err != nil {
		return err
	}
	fmt.Printf("staged %s\n", s.rel(stockOut))
	for _, kata := range katas {
		if len(kata.GuestPackages) == 0 {
			continue
		}
		out := filepath.Join(paths.Staging, "distros", kata.Image())
		stamp := out + ".json"
		prune := kata.GuestPrune
		if prune == nil {
			prune = []string{}
		}
		want, err := dojo.Marshal(map[string]any{
			"base":     filepath.Base(filepath.Dir(stock)),
			"packages": kata.GuestPackages,
			"prune":    prune,
		})
		if err != nil {
			return err
		}
		have, _ := os.ReadFile(stamp)
		if _, err := os.Stat(out); err == nil && !force && string(have) == string(want) {
			fmt.Printf("keeping %s (%s)\n", s.rel(out), strings.Join(kata.GuestPackages, " "))
			continue
		}
		args := []string{"run", "./exp/unkernel-dojo/scripts/build-image", "-base", stock, "-out", out}
		for _, p := range kata.GuestPackages {
			args = append(args, "-package", p)
		}
		for _, p := range kata.GuestPrune {
			args = append(args, "-prune", p)
		}
		if err := command(paths.Repo, nil, "go", args...); err != nil {
			return err
		}
		if err := os.WriteFile(stamp, want, 0o644); err != nil {
			return err
		}
	}
	fmt.Println("stage done")
	return nil
}
