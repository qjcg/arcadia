package dojo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/webui"
)

// PageDeps are the npm packages unkernel's page bundles or builds with, as
// named in its web/package.json. Their versions and integrity come from
// unkernel's pnpm lockfile at the pinned commit; their dependencies too.
var PageDeps = []string{
	"react", "react-dom", "@wterm/dom", "wland",
	"@fontsource-variable/geist", "@fontsource-variable/geist-mono",
	"tailwindcss",
}

// BuildPage builds unkernel's desktop page from the pinned source into out
// (index.html, assets/, the page's public files and licenses.md). It
// returns the npm packages it used.
func (p Paths) BuildPage(ctx context.Context, pin Pin, page *PageManifest, out string) ([]Package, error) {
	src, err := pin.Source(ctx)
	if err != nil {
		return nil, err
	}
	lock, err := ReadLock(filepath.Join(src, "pnpm-lock.yaml"), "web")
	if err != nil {
		return nil, err
	}
	pkgs, err := lock.Resolve("web", PageDeps)
	if err != nil {
		return nil, err
	}
	nm, err := Install(ctx, filepath.Join(CacheDir(), "page", pin.Commit), pkgs)
	if err != nil {
		return nil, err
	}
	build, err := json.Marshal(map[string]string{"linux": page.Linux, "kernel": pin.Tag, "commit": pin.Commit, "date": ""})
	if err != nil {
		return nil, err
	}
	web := filepath.Join(p.Dojo, "web")
	res, err := webui.Build(webui.Options{
		Src: src, NodeModules: nm, Out: out, Minify: true,
		Kernel:  `export * from "dojo-web/kernel.ts";`,
		Prelude: []string{"dojo-web/dojo.ts"},
		Alias: map[string]string{
			"dojo-web":     web,
			"unkernel-web": filepath.Join(src, "web", "src"),
			"unkernel-js":  filepath.Join(src, "js"),
		},
		Define: map[string]string{"__KW_BUILD__": string(build), "__KW_WISP__": "[]"},
		Patches: []webui.Patch{
			{
				// The Dojo folder, after the page's own apps.
				File: "web/src/apps/index.ts",
				Old:  "export const GROUPS: Group[] = [system, ",
				New:  "import dojoGroup from \"dojo-web/apps.ts\";\nexport const GROUPS: Group[] = [system, dojoGroup, ",
			},
			{
				// licenses.md next to the page (it may live under a
				// subpath), and the kernel source the dojo runs.
				File: "web/src/components/About.tsx",
				Old:  `<A href="/licenses.md">licenses</A></span><br />`,
				New: `<A href="licenses.md">licenses</A></span><br />` +
					fmt.Sprintf(`arcadia unkernel dojo · kernel source <A href=%q>%s@%s</A><br />`,
						"https://github.com/"+pin.Repo+"/tree/"+pin.Tag, pin.Repo, pin.Tag),
			},
		},
	})
	if err != nil {
		return nil, err
	}
	if err := p.pageHTML(src, out, res, pin); err != nil {
		return nil, err
	}
	if err := copyPublic(filepath.Join(src, "web", "public"), out); err != nil {
		return nil, err
	}
	return pkgs, writeLicenses(src, nm, pkgs, out)
}

var (
	rootRef = regexp.MustCompile(`(href|src|content)="/([^/"][^"]*)?"`)
	relRef  = regexp.MustCompile(`(href|src)="(\.\.?/[^"]+)"`)
)

// pageHTML writes index.html: unkernel's, loading the built code, with its
// root-relative links made relative (the page may live under a subpath).
func (p Paths) pageHTML(src, out string, res *webui.Result, pin Pin) error {
	data, err := os.ReadFile(filepath.Join(src, "web", "index.html"))
	if err != nil {
		return err
	}
	html := string(data)
	for _, r := range []struct{ old, new string }{
		{`<link rel="stylesheet" href="/src/style.css">`, fmt.Sprintf(`<link rel="stylesheet" href=%q>`, res.Style)},
		{`<script type="module" src="/src/main.tsx"></script>`, fmt.Sprintf(`<script type="module" src=%q></script>`, res.Script)},
		{`<title>unkernel</title>`, `<title>unkernel dojo</title>`},
	} {
		if strings.Count(html, r.old) != 1 {
			return fmt.Errorf("web/index.html: %q is not there once (did upstream change?)", r.old)
		}
		html = strings.Replace(html, r.old, r.new, 1)
	}
	var ferr error
	html = relRef.ReplaceAllStringFunc(html, func(m string) string {
		sub := relRef.FindStringSubmatch(m)
		file := filepath.Join(src, "web", filepath.FromSlash(sub[2]))
		data, err := os.ReadFile(file)
		if err != nil {
			return m // not a file: left as it is
		}
		sum := sha256.Sum256(data)
		ext := filepath.Ext(file)
		name := "assets/" + strings.TrimSuffix(filepath.Base(file), ext) + "-" + hex.EncodeToString(sum[:])[:10] + ext
		if err := os.WriteFile(filepath.Join(out, name), data, 0o644); err != nil {
			ferr = err
		}
		return sub[1] + `="` + name + `"`
	})
	if ferr != nil {
		return ferr
	}
	html = rootRef.ReplaceAllString(html, `$1="./$2"`)
	html = strings.Replace(html, "<head>", fmt.Sprintf("<head>\n<!-- arcadia unkernel dojo: built from %s@%s (%s) -->", pin.Repo, pin.Tag, pin.Commit), 1)
	return os.WriteFile(filepath.Join(out, "index.html"), []byte(html), 0o644)
}

// copyPublic copies the page's public files, with the web manifest's
// root-relative URLs made relative.
func copyPublic(from, to string) error {
	if err := copyTree(from, to); err != nil {
		return err
	}
	file := filepath.Join(to, "manifest.webmanifest")
	data, err := os.ReadFile(file)
	if err != nil {
		return nil // no manifest in this release
	}
	fixed := regexp.MustCompile(`"/([^"]*)"`).ReplaceAllString(string(data), `"./$1"`)
	return os.WriteFile(file, []byte(fixed), 0o644)
}

// writeLicenses writes licenses.md, as unkernel's own build does: its
// THIRD-PARTY.md, then each bundled package with its license text.
func writeLicenses(src, nm string, pkgs []Package, out string) error {
	var b strings.Builder
	third, err := os.ReadFile(filepath.Join(src, "THIRD-PARTY.md"))
	if err != nil {
		return err
	}
	b.Write(third)
	b.WriteString("\n## Packages in this page's bundle\n\n")
	for _, p := range pkgs {
		fmt.Fprintf(&b, "### %s %s\n\n", p.Name, p.Version)
		for _, name := range []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "license", "LICENCE"} {
			if text, err := os.ReadFile(filepath.Join(nm, p.Name, name)); err == nil {
				b.WriteString("```text\n" + strings.TrimSpace(string(text)) + "\n```\n\n")
				break
			}
		}
	}
	return os.WriteFile(filepath.Join(out, "licenses.md"), []byte(b.String()), 0o644)
}
