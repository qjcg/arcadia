// Command stage fills staging/ with the dojo's site: unkernel's desktop
// page built from the pinned source, and everything it serves.
//
//	index.html, assets/   the desktop page (internal/webui), with the Dojo
//	                      folder in its launcher (web/)
//	kernel/               the release's kernels, GL and Vulkan helpers
//	distros/              the release's images, plus one per kata with extra
//	                      Alpine packages (baked by scripts/build-image)
//	bin/                  the Go tools, cross-compiled for linux/arm64
//	licenses.md           unkernel's THIRD-PARTY.md and the page's packages
//	dojo.json             what the page reads before it starts (web/state.ts)
//
// usage: go run ./scripts/stage [-force] [kata ...]
//
// With no kata, it stages all of them. -force rebuilds the guest images.
// The release is the one in unkernel.json: its source tarball and page.json
// are checked against the SHA-256 there, every release asset against
// page.json, and every npm package against unkernel's lockfile. Nothing runs
// Node or npm. Downloads are cached in ~/.cache/unkernel (see dojo.CacheDir).
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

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

func run(ctx context.Context, names []string, force bool) error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	katas, err := paths.LoadKatas(names)
	if err != nil {
		return err
	}
	pin, err := paths.LoadPin()
	if err != nil {
		return err
	}
	page, _, err := pin.Page(ctx)
	if err != nil {
		return err
	}
	out := paths.Staging
	fmt.Printf("unkernel %s (%s), Linux %s\n", pin.Tag, pin.Commit[:12], page.Linux)

	// The desktop page. assets/ is rebuilt from scratch: its names are hashes.
	if err := os.RemoveAll(filepath.Join(out, "assets")); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	pkgs, err := paths.BuildPage(ctx, pin, page, out)
	if err != nil {
		return err
	}
	for _, p := range pkgs {
		fmt.Printf("bundled %s@%s\n", p.Name, p.Version)
	}

	// The kernel: the gzipped copy where the release has one (the SDK
	// gunzips it), as unkernel's page loads it from its mirror.
	stageAsset := func(a dojo.Asset, dir string) (string, error) {
		if a.GZ != nil {
			a = *a.GZ
		}
		file, err := pin.Fetch(ctx, a)
		if err != nil {
			return "", err
		}
		rel := dir + "/" + a.File
		if err := dojo.CopyFile(file, filepath.Join(out, filepath.FromSlash(rel))); err != nil {
			return "", err
		}
		fmt.Printf("staged %s\n", rel)
		return rel, nil
	}
	site := &dojo.Site{Repo: pin.Repo, Tag: pin.Tag, Linux: page.Linux, Default: katas[0].Name}
	if site.Kernel.Up, err = stageAsset(page.Kernel, "kernel"); err != nil {
		return err
	}
	if page.KernelSMP != nil {
		rel, err := stageAsset(*page.KernelSMP, "kernel")
		if err != nil {
			return err
		}
		site.Kernel.SMP = &rel
	}
	for _, a := range page.GL { // virgl.mjs loads virgl.wasm from next to itself
		a.GZ = nil
		rel, err := stageAsset(a, "kernel")
		if err != nil {
			return err
		}
		if strings.HasSuffix(rel, ".mjs") {
			site.Kernel.GL = &rel
		}
	}
	if page.VK != nil {
		rel, err := stageAsset(*page.VK, "kernel")
		if err != nil {
			return err
		}
		site.Kernel.VK = &rel
	}
	for _, d := range page.Distros {
		rel, err := stageAsset(d, "distros")
		if err != nil {
			return err
		}
		site.Distros = append(site.Distros, dojo.SiteImage{Name: d.Name, URL: rel, Size: d.Size, ImageID: d.Image})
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
	// Build the tools concurrently: their dependency downloads and
	// compiles are independent, and go build serialises shared
	// packages through the build cache itself.
	var wg sync.WaitGroup
	errs := make(chan error, len(tools))
	for _, tool := range tools {
		wg.Go(func() {
			bin := filepath.Join(out, "bin", tool)
			pkg := dojo.Tools[tool].Pkg
			if err := command(paths.Repo, []string{"CGO_ENABLED=0", "GOOS=linux", "GOARCH=arm64"},
				"go", "build", "-trimpath", "-ldflags=-s -w", "-o", bin, pkg); err != nil {
				errs <- err
				return
			}
			data, err := os.ReadFile(bin)
			if err != nil {
				errs <- err
				return
			}
			sum := sha256.Sum256(data)
			fmt.Printf("built %s (%s) sha256 %s\n", tool, pkg, hex.EncodeToString(sum[:]))
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		return err
	}

	// Kata images: the release's Alpine image plus the kata's packages.
	alpine, err := page.Distro("alpine")
	if err != nil {
		return err
	}
	stock, err := pin.Fetch(ctx, alpine)
	if err != nil {
		return err
	}
	for _, kata := range katas {
		sk := dojo.SiteKata{
			Name: kata.Name, Title: kata.Title, Summary: kata.Summary, Tools: kata.Tools,
			Network: kata.Network, Checks: kata.Checks, Try: kata.Try,
		}
		if sk.Checks == nil {
			sk.Checks = []dojo.Check{}
		}
		if sk.Try == nil {
			sk.Try = []string{}
		}
		if img := kata.Image(); img != "" {
			file := filepath.Join(out, "distros", img)
			if err := bakeImage(paths, stock, alpine.SHA256, file, kata, force); err != nil {
				return err
			}
			st, err := os.Stat(file)
			if err != nil {
				return err
			}
			sk.Image = &dojo.SiteImage{URL: "distros/" + img, Size: st.Size()}
		}
		site.Katas = append(site.Katas, sk)
	}
	site.Wisp = "wisp/"
	if err := site.Write(out); err != nil {
		return err
	}
	fmt.Println("stage done")
	return nil
}

// bakeImage runs build-image for a kata with guestPackages, unless the image
// is already there for the same base and package list.
func bakeImage(paths dojo.Paths, stock, stockSum, out string, kata *dojo.Kata, force bool) error {
	stamp := out + ".json"
	prune := kata.GuestPrune
	if prune == nil {
		prune = []string{}
	}
	want := fmt.Sprintf("%q %q %q\n", stockSum, kata.GuestPackages, prune)
	have, _ := os.ReadFile(stamp)
	if _, err := os.Stat(out); err == nil && !force && string(have) == want {
		fmt.Printf("keeping %s (%s)\n", filepath.Base(out), strings.Join(kata.GuestPackages, " "))
		return nil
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
	return os.WriteFile(stamp, []byte(want), 0o644)
}
