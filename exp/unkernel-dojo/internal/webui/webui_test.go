package webui

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCandidates(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"a.tsx":                `<div className="flex top-[calc(var(--st)+var(--tb-space,0px))] p-2">{x ? "hidden" : "block."}</div>`,
		"b.ts":                 "const c = `grid-cols-3 gap-1`;",
		"skip.md":              "not-scanned",
		"node_modules/x/c.tsx": `"in-node-modules"`,
	})
	got, err := Candidates([]string{dir}, ".tsx", ".ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"flex", "p-2", "top-[calc(var(--st)+var(--tb-space,0px))]", "hidden", "block", "grid-cols-3", "gap-1"} {
		if !slices.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, not := range []string{"not-scanned", "in-node-modules"} {
		if slices.Contains(got, not) {
			t.Errorf("%q should not be a candidate", not)
		}
	}
}

func TestExpandGlobs(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{"icons/b.svg": "b", "icons/a.svg": "a", "icons/c.png": "c"})
	b := &builder{}
	got, err := b.expandGlobs(`const icons = import.meta.glob("./icons/*.svg", { eager: true, query: "?url", import: "default" });`, dir)
	if err != nil {
		t.Fatal(err)
	}
	want := `import __glob0 from "./icons/a.svg?url";
import __glob1 from "./icons/b.svg?url";
const icons = {"./icons/a.svg": __glob0,"./icons/b.svg": __glob1,};`
	if got != want {
		t.Errorf("expandGlobs:\n%s\nwant\n%s", got, want)
	}
}

// TestTailwind compiles with the tailwindcss package a stage left in the
// cache, if there is one.
func TestTailwind(t *testing.T) {
	pkg := os.Getenv("TAILWIND_PKG")
	if pkg == "" {
		home, _ := os.UserHomeDir()
		matches, _ := filepath.Glob(filepath.Join(home, ".cache", "unkernel", "page", "*", "node_modules", "tailwindcss"))
		if len(matches) == 0 {
			t.Skip("no tailwindcss in the cache; run go run ./scripts/stage")
		}
		pkg = matches[0]
	}
	tw, err := NewTailwind(pkg)
	if err != nil {
		t.Fatal(err)
	}
	var skipped []string
	css, err := tw.Compile(`@import "tailwindcss"; @import "@fontsource-variable/geist"; @theme { --color-brand: #123456; }`,
		t.TempDir(), []string{"flex", "bg-brand", "top-[calc(1px+2px)]", "not-a-class"}, func(id string) { skipped = append(skipped, id) })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".flex", "display: flex", ".bg-brand", "--color-brand: #123456", `.top-\[calc\(1px\+2px\)\]`} {
		if !strings.Contains(css, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	if strings.Contains(css, "not-a-class") {
		t.Error("output has a non-utility")
	}
	if !slices.Equal(skipped, []string{"@fontsource-variable/geist"}) {
		t.Errorf("skipped = %q", skipped)
	}
}
