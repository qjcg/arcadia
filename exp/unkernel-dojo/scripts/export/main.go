// Command export writes the dojo as a static site, for GitHub Pages or any
// plain file host.
//
//	go run ./scripts/export [-out DIR]       default DIR: dist/
//
// Run `go run ./scripts/stage` first. The export is the same layout the dev
// server serves, as plain files: index.html, web/, katas/, bin/, distros/,
// vendor/ and licenses/, plus a generated katas.json. Every URL in the page
// is relative, so it works from any subpath.
//
// What a static host cannot do, and what the export does about it:
//   - Send COOP/COEP headers: scripts/coi.js is added as a service worker
//     that adds them, and the page reloads once on the first visit.
//   - Run the Wisp proxy: katas that want guest networking are exported with
//     networking off, and say so in the page header.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
)

// Note is what a networked kata says on the static copy.
const Note = "Guest networking is off on this static copy."

var (
	fetchHint = regexp.MustCompile(`\b(wget|curl)\b`)
	// The sentence about the Wisp proxy in a kata's about.html; the
	// manifest note replaces it.
	wispSentence = regexp.MustCompile(`(?i)(,?)\s*(?:and )?outbound TCP goes through this page’s Wisp proxy\.`)
)

func main() {
	log.SetFlags(0)
	out := flag.String("out", "", "output directory (default: the dojo's dist/)")
	flag.Parse()
	if err := run(*out); err != nil {
		log.Fatal(err)
	}
}

// dropWisp removes the first Wisp proxy sentence from about.html.
func dropWisp(html string) string {
	loc := wispSentence.FindStringSubmatchIndex(html)
	if loc == nil {
		return html
	}
	repl := ""
	if loc[3] > loc[2] { // the sentence followed a comma: end the clause
		repl = "."
	}
	return html[:loc[0]] + repl + html[loc[1]:]
}

// offline turns networking off in a kata's manifest entry.
func offline(kata *dojo.Kata, entry *dojo.Object) {
	if !kata.Network {
		return
	}
	entry.Set("network", false)
	entry.Set("note", Note)
	try := []string{}
	for _, hint := range kata.Try {
		if !fetchHint.MatchString(hint) {
			try = append(try, hint)
		}
	}
	entry.Set("try", try)
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyDir(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dest := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		return copyFile(p, dest)
	})
}

func size(dir string) (int64, error) {
	var total int64
	err := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err == nil {
			total += info.Size()
		}
		return err
	})
	return total, err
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
	if _, err := os.Stat(filepath.Join(paths.Staging, "bin")); err != nil {
		return errors.New("run go run ./scripts/stage first")
	}
	katas, err := paths.LoadKatas(nil)
	if err != nil {
		return err
	}
	if len(katas) == 0 {
		return fmt.Errorf("no katas in %s", paths.Katas)
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}

	// The page and its code.
	index, err := os.ReadFile(filepath.Join(paths.Dojo, "index.html"))
	if err != nil {
		return err
	}
	if !strings.Contains(string(index), "</head>") {
		return errors.New("index.html has no </head>")
	}
	page := strings.Replace(string(index), "</head>", "    <script src=\"coi.js\"></script>\n  </head>", 1)
	if err := os.WriteFile(filepath.Join(out, "index.html"), []byte(page), 0o644); err != nil {
		return err
	}
	if err := copyDir(filepath.Join(paths.Dojo, "web"), filepath.Join(out, "web")); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(paths.Dojo, "scripts", "coi.js"), filepath.Join(out, "coi.js")); err != nil {
		return err
	}

	// Katas: the manifest, plus each kata's blurb.
	manifest, err := dojo.Manifest(katas[0].Name, katas, offline)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "katas.json"), manifest, 0o644); err != nil {
		return err
	}
	for _, kata := range katas {
		dest := filepath.Join(out, "katas", kata.Name)
		if err := os.MkdirAll(dest, 0o755); err != nil {
			return err
		}
		about, err := os.ReadFile(filepath.Join(kata.Dir, "about.html"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return err
		}
		html := string(about)
		if kata.Network {
			html = dropWisp(html)
		}
		if err := os.WriteFile(filepath.Join(dest, "about.html"), []byte(html), 0o644); err != nil {
			return err
		}
	}

	// Staged assets: only the guest images the exported katas boot.
	for _, dir := range []string{"bin", "vendor", "licenses"} {
		if err := copyDir(filepath.Join(paths.Staging, dir), filepath.Join(out, dir)); err != nil {
			return err
		}
	}
	images := []string{"alpine.erofs"}
	for _, kata := range katas {
		if img := kata.Image(); !slices.Contains(images, img) {
			images = append(images, img)
		}
	}
	for _, img := range images {
		if err := copyFile(filepath.Join(paths.Staging, "distros", img), filepath.Join(out, "distros", img)); err != nil {
			return err
		}
	}

	total, err := size(out)
	if err != nil {
		return err
	}
	wd, _ := os.Getwd()
	rel, err := filepath.Rel(wd, out)
	if err != nil || rel == "" {
		rel = out
	}
	fmt.Printf("exported %d katas to %s (%.1f MiB)\n", len(katas), rel, float64(total)/(1<<20))
	return nil
}
