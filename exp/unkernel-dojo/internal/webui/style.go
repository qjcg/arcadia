package webui

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// stylesheet writes assets/page-<hash>.css: the page's src/style.css
// through Tailwind, the stylesheets it imports that are not Tailwind's
// (its fonts), then those imported from code, in import order.
func (b *builder) stylesheet() (string, error) {
	tw, err := NewTailwind(filepath.Join(b.opt.NodeModules, "tailwindcss"))
	if err != nil {
		return "", err
	}
	srcDir := filepath.Join(b.web, "src")
	styleFile := filepath.Join(srcDir, "style.css")
	style, err := os.ReadFile(styleFile)
	if err != nil {
		return "", err
	}
	cands, err := Candidates([]string{srcDir, filepath.Join(b.web, "index.html")}, ".ts", ".tsx", ".html", ".js", ".mjs")
	if err != nil {
		return "", err
	}
	var imports []string
	css, err := tw.Compile(string(style), srcDir, cands, func(id string) { imports = append(imports, id) })
	if err != nil {
		return "", err
	}
	// Written next to style.css, so its url()s resolve as they did.
	compiled := filepath.Join(srcDir, ".dojo-style.css")
	if err := os.WriteFile(compiled, []byte(css), 0o644); err != nil {
		return "", err
	}
	var entry strings.Builder
	for _, id := range imports {
		fmt.Fprintf(&entry, "@import %q;\n", id)
	}
	entry.WriteString("@import \"./.dojo-style.css\";\n")
	for _, f := range b.css {
		if !slices.Contains(imports, f) {
			fmt.Fprintf(&entry, "@import %q;\n", f)
		}
	}
	o := b.options(api.BuildOptions{
		Stdin:  &api.StdinOptions{Contents: entry.String(), ResolveDir: srcDir, Sourcefile: "dojo-entry.css", Loader: api.LoaderCSS},
		Outdir: b.assets, EntryNames: "page-[hash]", Write: false,
	})
	o.Plugins = nil
	o.Conditions = []string{"style"}
	res := api.Build(o)
	if err := buildErr("stylesheet", res); err != nil {
		return "", err
	}
	var name string
	for _, f := range res.OutputFiles {
		if err := os.WriteFile(f.Path, f.Contents, 0o644); err != nil {
			return "", err
		}
		if strings.HasSuffix(f.Path, ".css") {
			name = "assets/" + filepath.Base(f.Path)
		}
	}
	return name, nil
}
