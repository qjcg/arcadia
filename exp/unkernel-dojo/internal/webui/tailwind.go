package webui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/dop251/goja"
	"github.com/evanw/esbuild/pkg/api"
)

// Tailwind compiles a Tailwind v4 stylesheet the way @tailwindcss/vite
// does, without Node: Tailwind's own compiler (the tailwindcss package's
// lib.mjs, bundled by esbuild) runs in goja, and the candidates are every
// token in the scanned sources, as Tailwind's scanner would find them.
// Imports other than tailwindcss's own are left to the caller: skip
// reports them, and they are dropped from the output.
type Tailwind struct {
	Pkg string // the tailwindcss package folder
	vm  *goja.Runtime
}

// NewTailwind loads the compiler.
func NewTailwind(pkg string) (*Tailwind, error) {
	res := api.Build(api.BuildOptions{
		EntryPoints: []string{filepath.Join(pkg, "dist", "lib.mjs")},
		Bundle:      true, Format: api.FormatIIFE, GlobalName: "TW",
		Target: api.ES2017, Platform: api.PlatformNeutral, LogLevel: api.LogLevelSilent,
	})
	if len(res.Errors) > 0 {
		return nil, fmt.Errorf("bundling tailwindcss: %s", res.Errors[0].Text)
	}
	vm := goja.New()
	if _, err := vm.RunString(string(res.OutputFiles[0].Contents)); err != nil {
		return nil, fmt.Errorf("loading tailwindcss: %w", err)
	}
	return &Tailwind{Pkg: pkg, vm: vm}, nil
}

// Compile turns css (whose own folder is base) into plain CSS for the
// candidates. Imports that are not tailwindcss's are passed to skip and
// replaced with nothing.
func (t *Tailwind) Compile(css, base string, candidates []string, skip func(id string)) (string, error) {
	vm := t.vm
	load := func(id, from string) (map[string]any, error) {
		var file string
		switch {
		case id == "tailwindcss":
			file = filepath.Join(t.Pkg, "index.css")
		case strings.HasPrefix(id, "tailwindcss/"):
			file = filepath.Join(t.Pkg, strings.TrimPrefix(id, "tailwindcss/"))
			if filepath.Ext(file) == "" {
				file += ".css"
			}
		case strings.HasPrefix(id, "./") && strings.HasPrefix(from, t.Pkg):
			file = filepath.Join(from, id)
		default:
			skip(id)
			return map[string]any{"path": id, "base": from, "content": ""}, nil
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		return map[string]any{"path": file, "base": filepath.Dir(file), "content": string(data)}, nil
	}
	_ = vm.Set("__load", func(call goja.FunctionCall) goja.Value {
		m, err := load(call.Argument(0).String(), call.Argument(1).String())
		if err != nil {
			panic(vm.NewGoError(err))
		}
		return vm.ToValue(m)
	})
	_ = vm.Set("__css", css)
	_ = vm.Set("__base", base)
	_ = vm.Set("__candidates", candidates)
	_, err := vm.RunString(`
		var __out = undefined, __err = undefined;
		TW.compile(__css, { base: __base, loadStylesheet: async (id, base) => __load(id, base) })
			.then((c) => { __out = c.build(__candidates.slice()); }, (e) => { __err = String(e && e.stack || e); });
	`)
	if err != nil {
		return "", err
	}
	if e := vm.Get("__err"); e != nil && !goja.IsUndefined(e) {
		return "", errors.New("tailwindcss: " + e.String())
	}
	out := vm.Get("__out")
	if out == nil || goja.IsUndefined(out) {
		return "", errors.New("tailwindcss: compile did not finish")
	}
	return out.String(), nil
}

// token splits source text where Tailwind class names cannot continue.
var token = regexp.MustCompile("[^\\s\"'`<>{};\\\\]+")

// Candidates returns the distinct tokens in the files under dirs whose
// extension is in exts. Tailwind ignores tokens that are not utilities, so
// this over-approximation only costs time.
func Candidates(dirs []string, exts ...string) ([]string, error) {
	seen := map[string]bool{}
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			if d.IsDir() || !slices.Contains(exts, filepath.Ext(p)) {
				return nil
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			var toks []string
			for _, tok := range token.FindAllString(string(data), -1) {
				// Commas belong to arbitrary values (top-[calc(a,b)]) but
				// also separate lists: try both.
				toks = append(toks, tok)
				if strings.ContainsAny(tok, ",=") {
					toks = append(toks, strings.FieldsFunc(tok, func(r rune) bool { return r == ',' || r == '=' })...)
				}
			}
			for _, tok := range toks {
				if len(tok) > 1 && len(tok) < 200 {
					seen[tok] = true
					// Tailwind also tries tokens with trailing
					// punctuation trimmed (a class at the end of a
					// sentence or a template).
					if t := strings.TrimRight(tok, ".:)"); t != tok && t != "" {
						seen[t] = true
					}
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	out := make([]string, 0, len(seen))
	for t := range seen {
		out = append(out, t)
	}
	slices.Sort(out)
	return out, nil
}
