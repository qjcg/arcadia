// Package webui builds unkernel's desktop page (web/ in the unkernel
// repository: React, Tailwind, the SDK from source) without Node: esbuild's
// Go API does what Vite does for it, and Tailwind's compiler runs in goja.
// What Vite gave the page for free is done here by esbuild plugins:
//
//   - virtual:unkernel-kernel, the page's kernel and images (the caller
//     supplies the module's source);
//   - `?url` and `?raw` imports, and import.meta.glob of `?url` files;
//   - new URL("./file", import.meta.url): a .ts/.js file is bundled as its
//     own module (the SDK's kernel and CPU workers), any other file is
//     copied, and the URL points at the output;
//   - CSS imported from code is collected into the one stylesheet, after
//     the page's own Tailwind stylesheet.
//
// Patches are small, checked string replacements on upstream files (each
// must apply exactly once, so a release that changes the code fails the
// build instead of quietly breaking the page).
package webui

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/evanw/esbuild/pkg/api"
)

// Patch replaces Old with New in the upstream file File (relative to the
// source root). It must match exactly once.
type Patch struct {
	File, Old, New string
}

// Options says what to build.
type Options struct {
	Src         string            // the unkernel source tree
	NodeModules string            // the page's npm dependencies, unpacked
	Out         string            // the site folder; code goes to Out/assets
	Kernel      string            // source of virtual:unkernel-kernel
	Prelude     []string          // modules imported before the page's main.tsx
	Alias       map[string]string // extra import aliases
	Define      map[string]string // extra compile-time constants
	Patches     []Patch
	Minify      bool
}

// Result is what Build wrote.
type Result struct {
	Script, Style string   // the entry module and stylesheet, relative to Out
	Files         []string // everything written under Out/assets
}

type builder struct {
	opt     Options
	web     string
	assets  string
	mu      sync.Mutex
	css     []string          // stylesheets imported from code, in order
	emitted map[string]string // source path -> output name
	workers map[string]string
	patched map[string]string // file -> patched source
}

// Build bundles the page into opt.Out.
func Build(opt Options) (*Result, error) {
	b := &builder{
		opt: opt, web: filepath.Join(opt.Src, "web"), assets: filepath.Join(opt.Out, "assets"),
		emitted: map[string]string{}, workers: map[string]string{}, patched: map[string]string{},
	}
	for i, p := range opt.Patches {
		file := filepath.Join(opt.Src, filepath.FromSlash(p.File))
		src, ok := b.patched[file]
		if !ok {
			data, err := os.ReadFile(file)
			if err != nil {
				return nil, fmt.Errorf("patch %d: %w", i, err)
			}
			src = string(data)
		}
		if n := strings.Count(src, p.Old); n != 1 {
			return nil, fmt.Errorf("patch %d: %s: %q matches %d times, want 1 (did upstream change?)", i, p.File, p.Old, n)
		}
		b.patched[file] = strings.Replace(src, p.Old, p.New, 1)
	}
	if err := os.MkdirAll(b.assets, 0o755); err != nil {
		return nil, err
	}

	// The entry: the preludes, then the page.
	var entry strings.Builder
	for _, p := range opt.Prelude {
		fmt.Fprintf(&entry, "import %q;\n", p)
	}
	entry.WriteString("import \"./main.tsx\";\n")
	res := api.Build(b.options(api.BuildOptions{
		Stdin: &api.StdinOptions{
			Contents: entry.String(), ResolveDir: filepath.Join(b.web, "src"),
			Sourcefile: "dojo-entry.ts", Loader: api.LoaderTS,
		},
		Splitting: true, Outdir: b.assets, Metafile: true, Write: true,
		EntryNames: "page-[hash]", ChunkNames: "chunk-[hash]",
	}))
	if err := buildErr("page", res); err != nil {
		return nil, err
	}
	out := &Result{}
	var meta struct {
		Outputs map[string]struct {
			EntryPoint string `json:"entryPoint"`
		} `json:"outputs"`
	}
	if err := json.Unmarshal([]byte(res.Metafile), &meta); err != nil {
		return nil, err
	}
	for name, o := range meta.Outputs {
		if strings.HasSuffix(o.EntryPoint, "dojo-entry.ts") && strings.HasSuffix(name, ".js") {
			rel, err := filepath.Rel(opt.Out, absOut(name))
			if err != nil {
				return nil, err
			}
			out.Script = filepath.ToSlash(rel)
		}
	}
	if out.Script == "" {
		return nil, errors.New("page: esbuild wrote no entry module")
	}

	style, err := b.stylesheet()
	if err != nil {
		return nil, err
	}
	out.Style = style
	entries, err := os.ReadDir(b.assets)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		out.Files = append(out.Files, "assets/"+e.Name())
	}
	return out, nil
}

// absOut makes a metafile output path absolute (esbuild writes them
// relative to the working directory).
func absOut(name string) string {
	if filepath.IsAbs(name) {
		return name
	}
	wd, _ := os.Getwd()
	return filepath.Join(wd, name)
}

func buildErr(what string, res api.BuildResult) error {
	if len(res.Errors) == 0 {
		return nil
	}
	msgs := api.FormatMessages(res.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage})
	if len(msgs) > 5 {
		msgs = msgs[:5]
	}
	return fmt.Errorf("%s: %d errors:\n%s", what, len(res.Errors), strings.Join(msgs, ""))
}

func (b *builder) options(o api.BuildOptions) api.BuildOptions {
	define := map[string]string{
		"process.env.NODE_ENV": `"production"`,
		"import.meta.hot":      "undefined",
		"import.meta.env.DEV":  "false",
		"import.meta.env.PROD": "true",
	}
	for k, v := range b.opt.Define {
		define[k] = v
	}
	alias := map[string]string{}
	for k, v := range b.opt.Alias {
		alias[k] = v
	}
	o.Bundle = true

	o.Format = api.FormatESModule
	o.Platform = api.PlatformBrowser
	o.Target = api.ES2022
	o.Engines = []api.Engine{{Name: api.EngineChrome, Version: "120"}, {Name: api.EngineFirefox, Version: "128"}, {Name: api.EngineSafari, Version: "17"}}
	o.NodePaths = []string{b.opt.NodeModules}
	o.Define = define
	o.Alias = alias
	o.Tsconfig = filepath.Join(b.web, "tsconfig.json")
	o.MinifyWhitespace, o.MinifySyntax, o.MinifyIdentifiers = b.opt.Minify, b.opt.Minify, b.opt.Minify
	o.LegalComments = api.LegalCommentsEndOfFile
	o.Charset = api.CharsetUTF8
	o.LogLevel = api.LogLevelSilent
	o.Plugins = []api.Plugin{b.plugin()}
	o.Loader = map[string]api.Loader{
		".svg": api.LoaderFile, ".png": api.LoaderFile, ".woff2": api.LoaderFile, ".woff": api.LoaderFile,
		".wasm": api.LoaderFile, ".webp": api.LoaderFile, ".jpg": api.LoaderFile, ".ttf": api.LoaderFile,
	}
	o.AssetNames = "[name]-[hash]"
	return o
}

// emit copies a file into assets/ under a content-hashed name, once.
func (b *builder) emit(file string) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if name, ok := b.emitted[file]; ok {
		return name, nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	ext := filepath.Ext(file)
	name := strings.TrimSuffix(filepath.Base(file), ext) + "-" + hex.EncodeToString(sum[:])[:10] + ext
	if err := os.WriteFile(filepath.Join(b.assets, name), data, 0o644); err != nil {
		return "", err
	}
	b.emitted[file] = name
	return name, nil
}

// worker bundles a module that the code starts with new URL(…,
// import.meta.url), as its own file, once.
func (b *builder) worker(file string) (string, error) {
	b.mu.Lock()
	if name, ok := b.workers[file]; ok {
		b.mu.Unlock()
		return name, nil
	}
	b.mu.Unlock()
	res := api.Build(b.options(api.BuildOptions{EntryPoints: []string{file}, Write: false, Outdir: b.assets}))
	if err := buildErr(filepath.Base(file), res); err != nil {
		return "", err
	}
	var js []byte
	for _, f := range res.OutputFiles {
		if strings.HasSuffix(f.Path, ".js") {
			js = f.Contents
		} else if err := os.WriteFile(f.Path, f.Contents, 0o644); err != nil {
			return "", err
		}
	}
	sum := sha256.Sum256(js)
	base := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	name := base + "-" + hex.EncodeToString(sum[:])[:10] + ".js"
	if err := os.WriteFile(filepath.Join(b.assets, name), js, 0o644); err != nil {
		return "", err
	}
	b.mu.Lock()
	b.workers[file] = name
	b.mu.Unlock()
	return name, nil
}

var (
	urlRef  = regexp.MustCompile(`new URL\(\s*(["'])(\.{1,2}/[^"'?]+)(["'])\s*,\s*import\.meta\.url\s*\)`)
	globRef = regexp.MustCompile(`import\.meta\.glob(?:<[^>]*>)?\(\s*"([^"]+)"\s*,\s*\{\s*eager:\s*true,\s*query:\s*"\?url",\s*import:\s*"default"\s*\}\s*\)`)
)

func loaderFor(file string) api.Loader {
	switch filepath.Ext(file) {
	case ".tsx":
		return api.LoaderTSX
	case ".ts", ".mts":
		return api.LoaderTS
	case ".jsx":
		return api.LoaderJSX
	}
	return api.LoaderJS
}

// nested marks resolutions the plugin asks for itself, so it does not
// answer them again.
const nested = "unkernel-page-nested"

func (b *builder) plugin() api.Plugin {
	return api.Plugin{Name: "unkernel-page", Setup: func(pb api.PluginBuild) {
		pb.OnResolve(api.OnResolveOptions{Filter: `^virtual:unkernel-kernel$`}, func(a api.OnResolveArgs) (api.OnResolveResult, error) {
			return api.OnResolveResult{Path: "kernel", Namespace: "unkernel-virtual"}, nil
		})
		pb.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "unkernel-virtual"}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
			src := b.opt.Kernel
			return api.OnLoadResult{Contents: &src, Loader: api.LoaderJS, ResolveDir: filepath.Join(b.web, "src")}, nil
		})

		// ?url: the file's URL, next to the code. ?raw: its text.
		pb.OnResolve(api.OnResolveOptions{Filter: `\?(url|raw)$`}, func(a api.OnResolveArgs) (api.OnResolveResult, error) {
			spec, query, _ := strings.Cut(a.Path, "?")
			r := pb.Resolve(spec, api.ResolveOptions{ResolveDir: a.ResolveDir, Kind: api.ResolveJSImportStatement, Importer: a.Importer})
			if len(r.Errors) > 0 {
				return api.OnResolveResult{}, errors.New(r.Errors[0].Text)
			}
			return api.OnResolveResult{Path: r.Path, Namespace: "unkernel-" + query}, nil
		})
		pb.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "unkernel-url"}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
			name, err := b.emit(a.Path)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			src := fmt.Sprintf("export default new URL(%q, import.meta.url).href;", "./"+name)
			return api.OnLoadResult{Contents: &src, Loader: api.LoaderJS}, nil
		})
		pb.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "unkernel-raw"}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
			data, err := os.ReadFile(a.Path)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			src := string(data)
			return api.OnLoadResult{Contents: &src, Loader: api.LoaderText}, nil
		})

		// Images, fonts and wasm imported from code: their URL, next to the
		// code (esbuild's file loader would give a path relative to the
		// page, which is not where assets/ is).
		pb.OnResolve(api.OnResolveOptions{Filter: `\.(svg|png|webp|jpe?g|gif|woff2?|ttf|wasm)$`}, func(a api.OnResolveArgs) (api.OnResolveResult, error) {
			if a.PluginData == nested || (a.Kind != api.ResolveJSImportStatement && a.Kind != api.ResolveJSDynamicImport) {
				return api.OnResolveResult{}, nil
			}
			r := pb.Resolve(a.Path, api.ResolveOptions{ResolveDir: a.ResolveDir, Kind: api.ResolveJSImportStatement, Importer: a.Importer, Namespace: "file", PluginData: nested})
			if len(r.Errors) > 0 {
				return api.OnResolveResult{}, errors.New(r.Errors[0].Text)
			}
			return api.OnResolveResult{Path: r.Path, Namespace: "unkernel-url"}, nil
		})

		// CSS from code: collected into the one stylesheet.
		pb.OnResolve(api.OnResolveOptions{Filter: `\.css$`}, func(a api.OnResolveArgs) (api.OnResolveResult, error) {
			if a.Kind == api.ResolveCSSImportRule || a.Kind == api.ResolveEntryPoint || a.Namespace == "unkernel-css" {
				return api.OnResolveResult{}, nil
			}
			r := pb.Resolve(a.Path, api.ResolveOptions{ResolveDir: a.ResolveDir, Kind: api.ResolveCSSImportRule, Importer: a.Importer})
			if len(r.Errors) > 0 {
				return api.OnResolveResult{}, errors.New(r.Errors[0].Text)
			}
			b.mu.Lock()
			if !slices.Contains(b.css, r.Path) {
				b.css = append(b.css, r.Path)
			}
			b.mu.Unlock()
			return api.OnResolveResult{Path: r.Path, Namespace: "unkernel-css"}, nil
		})
		pb.OnLoad(api.OnLoadOptions{Filter: `.*`, Namespace: "unkernel-css"}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
			src := ""
			return api.OnLoadResult{Contents: &src, Loader: api.LoaderJS}, nil
		})

		// Code: patches, globs and new URL(…, import.meta.url).
		pb.OnLoad(api.OnLoadOptions{Filter: `\.(m?[jt]sx?)$`}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
			src, ok := b.patched[a.Path]
			if !ok {
				data, err := os.ReadFile(a.Path)
				if err != nil {
					return api.OnLoadResult{}, err
				}
				src = string(data)
			}
			changed := ok
			dir := filepath.Dir(a.Path)
			if strings.Contains(src, "import.meta.glob") {
				var err error
				src, err = b.expandGlobs(src, dir)
				if err != nil {
					return api.OnLoadResult{}, fmt.Errorf("%s: %w", a.Path, err)
				}
				changed = true
			}
			if strings.Contains(src, "import.meta.url") {
				var ferr error
				src = urlRef.ReplaceAllStringFunc(src, func(m string) string {
					rel := urlRef.FindStringSubmatch(m)[2]
					file := filepath.Join(dir, filepath.FromSlash(rel))
					if _, err := os.Stat(file); err != nil {
						return m // not a file here (e.g. a published package's own layout)
					}
					var name string
					var err error
					switch filepath.Ext(file) {
					case ".ts", ".js", ".mjs", ".mts":
						name, err = b.worker(file)
					default:
						name, err = b.emit(file)
					}
					if err != nil {
						ferr = err
						return m
					}
					changed = true
					return fmt.Sprintf("new URL(%q, import.meta.url)", "./"+name)
				})
				if ferr != nil {
					return api.OnLoadResult{}, ferr
				}
			}
			if !changed {
				return api.OnLoadResult{}, nil // esbuild loads it as usual
			}
			return api.OnLoadResult{Contents: &src, Loader: loaderFor(a.Path), ResolveDir: dir}, nil
		})
	}}
}

// expandGlobs replaces eager `?url` globs with imports of each file.
func (b *builder) expandGlobs(src, dir string) (string, error) {
	var imports strings.Builder
	n := 0
	var ferr error
	src = globRef.ReplaceAllStringFunc(src, func(m string) string {
		pattern := globRef.FindStringSubmatch(m)[1]
		files, err := filepath.Glob(filepath.Join(dir, filepath.FromSlash(pattern)))
		if err != nil {
			ferr = err
			return m
		}
		slices.Sort(files)
		var obj strings.Builder
		obj.WriteString("{")
		for _, f := range files {
			rel, _ := filepath.Rel(dir, f)
			key := "./" + filepath.ToSlash(rel)
			id := fmt.Sprintf("__glob%d", n)
			n++
			fmt.Fprintf(&imports, "import %s from %q;\n", id, key+"?url")
			fmt.Fprintf(&obj, "%q: %s,", key, id)
		}
		obj.WriteString("}")
		return obj.String()
	})
	return imports.String() + src, ferr
}
