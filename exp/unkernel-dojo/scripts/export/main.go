// Command export writes the dojo as a static site, for GitHub Pages or any
// plain file host.
//
//	go run ./scripts/export [-out DIR]       default DIR: dist/
//
// Run `go run ./scripts/stage` first. The export is staging/ as plain
// files: the desktop page, its kernel, images and tools, licenses.md and
// dojo.json. Every URL in the page is relative, so it works from any
// subpath.
//
// What a static host cannot do, and what the export does about it:
//   - Send COOP/COEP headers: scripts/coi.js is added as a service worker
//     that adds them, and the page reloads once on the first visit.
//   - Run the Wisp proxy: dojo.json says there is none ("wisp": ""), so the
//     page boots without a network device (web/dojo.ts) unless the user
//     names a Wisp server of their own in Settings, and the Dojo folder says
//     so for networked katas (web/apps.ts).
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
)

func main() {
	log.SetFlags(0)
	out := flag.String("out", "", "output directory (default: the dojo's dist/)")
	flag.Parse()
	if err := run(*out); err != nil {
		log.Fatal(err)
	}
}

// coiTag loads the isolation service worker before anything else.
const coiTag = `<script src="coi.js"></script>`

// isolate adds coi.js to the page's <head>, ahead of its own scripts.
func isolate(html string) (string, error) {
	if strings.Count(html, "<head>") != 1 {
		return "", errors.New("index.html has no single <head>")
	}
	return strings.Replace(html, "<head>", "<head>\n"+coiTag, 1), nil
}

// skip reports staging files the export leaves out: build stamps.
func skip(rel string) bool {
	return strings.HasSuffix(rel, ".erofs.json")
}

func run(out string) error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	if out == "" {
		out = filepath.Join(paths.Dojo, "dist")
	}
	if out, err = filepath.Abs(out); err != nil {
		return err
	}
	site, err := dojo.ReadSite(paths.Staging)
	if err != nil {
		return fmt.Errorf("run go run ./scripts/stage first: %w", err)
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	var total int64
	err = filepath.WalkDir(paths.Staging, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(paths.Staging, p)
		if d.IsDir() || skip(rel) || rel == dojo.SiteFile || rel == "index.html" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return dojo.CopyFile(p, filepath.Join(out, rel))
	})
	if err != nil {
		return err
	}
	index, err := os.ReadFile(filepath.Join(paths.Staging, "index.html"))
	if err != nil {
		return err
	}
	html, err := isolate(string(index))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(html), 0o644); err != nil {
		return err
	}
	if err := dojo.CopyFile(filepath.Join(paths.Dojo, "scripts", "coi.js"), filepath.Join(out, "coi.js")); err != nil {
		return err
	}
	site.Wisp = ""
	if err := site.Write(out); err != nil {
		return err
	}
	wd, _ := os.Getwd()
	rel, err := filepath.Rel(wd, out)
	if err != nil || rel == "" {
		rel = out
	}
	fmt.Printf("exported unkernel %s with %d katas to %s (%.1f MiB)\n", site.Tag, len(site.Katas), rel, float64(total)/(1<<20))
	return nil
}
