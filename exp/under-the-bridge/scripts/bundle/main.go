// Command bundle builds Under the Bridge with esbuild, in Go: no Node, npm or
// Vite.
//
//	go run ./scripts/bundle                 static build into dist/
//	go run ./scripts/bundle -single         one self-contained HTML file in
//	                                        dist-single/under-the-bridge.html
//	go run ./scripts/bundle -serve :5173    dev server; rebuilds on each page load
//
// Run it from exp/under-the-bridge (or the repository root). It bundles
// src/main.ts and src/style.css, and writes index.html with relative URLs
// (base ./), so the build works from any subpath. Type-checking is separate:
// go tool tsgo --noEmit -p . (see Taskfile.yaml).
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
)

// The lines index.html uses in development, and what a build swaps in.
const (
	styleTag  = `<link rel="stylesheet" href="/src/style.css" />`
	scriptTag = `<script type="module" src="/src/main.ts"></script>`
)

func main() {
	log.SetFlags(0)
	out := flag.String("out", "", "output directory (default dist/, or dist-single/ with -single)")
	single := flag.Bool("single", false, "inline the script and styles into one HTML file")
	serve := flag.String("serve", "", "serve a development build on `addr` (e.g. 127.0.0.1:5173)")
	flag.Parse()
	dir, err := gameDir()
	if err != nil {
		log.Fatal(err)
	}
	switch {
	case *serve != "":
		err = devServer(dir, *serve)
	case *single:
		err = writeSingle(dir, cmpOr(*out, filepath.Join(dir, "dist-single")))
	default:
		err = writeStatic(dir, cmpOr(*out, filepath.Join(dir, "dist")))
	}
	if err != nil {
		log.Fatal(err)
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// gameDir is the working directory, or exp/under-the-bridge below it.
func gameDir() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for _, dir := range []string{wd, filepath.Join(wd, "exp", "under-the-bridge")} {
		if _, err := os.Stat(filepath.Join(dir, "src", "main.ts")); err == nil {
			return dir, nil
		}
	}
	return "", errors.New("run from exp/under-the-bridge or the repository root")
}

// Build is one esbuild run: the page, and the bundled script and styles.
type Build struct {
	HTML    string
	JS      []byte
	CSS     []byte
	JSName  string // under assets/, content-hashed
	CSSName string
}

// bundle runs esbuild over src/main.ts and src/style.css.
func bundle(dir string, minify bool) (*Build, error) {
	res := api.Build(api.BuildOptions{
		AbsWorkingDir: dir,
		EntryPointsAdvanced: []api.EntryPoint{
			{InputPath: "src/main.ts", OutputPath: "index"},
			{InputPath: "src/style.css", OutputPath: "index"},
		},
		Bundle:            true,
		Format:            api.FormatESModule,
		Platform:          api.PlatformBrowser,
		Target:            api.ES2022,
		Tsconfig:          "tsconfig.json",
		MinifyWhitespace:  minify,
		MinifyIdentifiers: minify,
		MinifySyntax:      minify,
		LegalComments:     api.LegalCommentsNone,
		EntryNames:        "assets/[name]-[hash]",
		Outdir:            filepath.Join(dir, "dist"),
		Write:             false,
		LogLevel:          api.LogLevelWarning,
	})
	if len(res.Errors) > 0 {
		var msgs []string
		for _, m := range api.FormatMessages(res.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage}) {
			msgs = append(msgs, strings.TrimSpace(m))
		}
		return nil, errors.New(strings.Join(msgs, "\n"))
	}
	b := &Build{}
	for _, f := range res.OutputFiles {
		rel, err := filepath.Rel(filepath.Join(dir, "dist"), f.Path)
		if err != nil {
			return nil, err
		}
		rel = filepath.ToSlash(rel)
		switch path.Ext(rel) {
		case ".js":
			b.JS, b.JSName = f.Contents, rel
		case ".css":
			b.CSS, b.CSSName = f.Contents, rel
		}
	}
	if b.JS == nil || b.CSS == nil {
		return nil, errors.New("esbuild wrote no script or no stylesheet")
	}
	html, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		return nil, err
	}
	b.HTML = string(html)
	for _, tag := range []string{styleTag, scriptTag} {
		if !strings.Contains(b.HTML, tag) {
			return nil, fmt.Errorf("index.html has no %s", tag)
		}
	}
	return b, nil
}

// Page is index.html pointing at the bundled files, relative to itself.
func (b *Build) Page() string {
	html := strings.Replace(b.HTML, styleTag, `<link rel="stylesheet" crossorigin href="./`+b.CSSName+`" />`, 1)
	return strings.Replace(html, scriptTag, `<script type="module" crossorigin src="./`+b.JSName+`"></script>`, 1)
}

// SinglePage is index.html with the script and styles inlined.
func (b *Build) SinglePage() string {
	css := strings.ReplaceAll(strings.TrimSpace(string(b.CSS)), "</style", `<\/style`)
	js := strings.ReplaceAll(strings.TrimSpace(string(b.JS)), "</script", `<\/script`)
	// strings.Replacer does no $-expansion, unlike a regexp replacement.
	html := strings.Replace(b.HTML, styleTag, "<style>\n"+css+"\n</style>", 1)
	return strings.Replace(html, scriptTag, "<script type=\"module\">\n"+js+"\n</script>", 1)
}

func writeStatic(dir, out string) error {
	b, err := bundle(dir, true)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	files := map[string][]byte{
		"index.html": []byte(b.Page()),
		b.JSName:     b.JS,
		b.CSSName:    b.CSS,
	}
	for name, data := range files {
		file := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
		fmt.Printf("%-40s %7.2f kB\n", filepath.Join(filepath.Base(out), filepath.FromSlash(name)), float64(len(data))/1000)
	}
	return nil
}

func writeSingle(dir, out string) error {
	b, err := bundle(dir, true)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	file := filepath.Join(out, "under-the-bridge.html")
	page := b.SinglePage()
	if err := os.WriteFile(file, []byte(page), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s %.2f kB\n", file, float64(len(page))/1000)
	return nil
}

// devServer rebuilds, unminified, every time the page itself is requested,
// so a browser refresh picks up source changes, and serves the assets of the
// latest build.
func devServer(dir, addr string) error {
	var mu sync.Mutex
	var last *Build
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			b, err := bundle(dir, false)
			if err != nil {
				log.Printf("build failed:\n%v", err)
				http.Error(w, "build failed:\n\n"+err.Error(), http.StatusInternalServerError)
				return
			}
			mu.Lock()
			last = b
			mu.Unlock()
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(b.Page()))
			return
		}
		mu.Lock()
		b := last
		mu.Unlock()
		name := strings.TrimPrefix(r.URL.Path, "/")
		switch {
		case b != nil && name == b.JSName:
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			_, _ = w.Write(b.JS)
		case b != nil && name == b.CSSName:
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
			_, _ = w.Write(b.CSS)
		default:
			http.NotFound(w, r)
		}
	})
	host := addr
	if strings.HasPrefix(host, ":") {
		host = "127.0.0.1" + host
	}
	fmt.Printf("Under the Bridge  http://%s/  (rebuilds on every page load; add ?seed=4)\n", host)
	return http.ListenAndServe(addr, nil)
}
