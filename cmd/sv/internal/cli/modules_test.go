package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/qjcg/arcadia/cmd/sv/internal/discovery"
)

func TestFilterModules(t *testing.T) {
	mods := []discovery.Module{
		{Name: ".", Path: "/repo"},
		{Name: "cmd/sv", Path: "/repo/cmd/sv"},
		{Name: "exp/slidesdeck", Path: "/repo/exp/slidesdeck"},
		{Name: "exp/roubaix", Path: "/repo/exp/roubaix"},
		{Name: "exp/roubaix/internal", Path: "/repo/exp/roubaix/internal"},
		{Name: "skills/go-gherkin-testing/references/godog-examples", Path: "/repo/skills/go-gherkin-testing/references/godog-examples"},
	}

	tests := []struct {
		name     string
		excludes []string
		want     []string
	}{
		{"no excludes", nil, []string{".", "cmd/sv", "exp/slidesdeck", "exp/roubaix", "exp/roubaix/internal", "skills/go-gherkin-testing/references/godog-examples"}},
		{"empty excludes", []string{}, []string{".", "cmd/sv", "exp/slidesdeck", "exp/roubaix", "exp/roubaix/internal", "skills/go-gherkin-testing/references/godog-examples"}},
		{"single exclude", []string{"exp/roubaix"}, []string{".", "cmd/sv", "exp/slidesdeck", "skills/go-gherkin-testing/references/godog-examples"}},
		{"multiple excludes", []string{"exp/roubaix", "cmd/sv"}, []string{".", "exp/slidesdeck", "skills/go-gherkin-testing/references/godog-examples"}},
		{"exclude root", []string{"."}, []string{"cmd/sv", "exp/slidesdeck", "exp/roubaix", "exp/roubaix/internal", "skills/go-gherkin-testing/references/godog-examples"}},
		{"exclude subtree prunes all", []string{"exp/roubaix/internal"}, []string{".", "cmd/sv", "exp/slidesdeck", "exp/roubaix", "skills/go-gherkin-testing/references/godog-examples"}},
		{"exclude skills prefix prunes all", []string{"skills"}, []string{".", "cmd/sv", "exp/slidesdeck", "exp/roubaix", "exp/roubaix/internal"}},
		{"exclude not found", []string{"nonexistent"}, []string{".", "cmd/sv", "exp/slidesdeck", "exp/roubaix", "exp/roubaix/internal", "skills/go-gherkin-testing/references/godog-examples"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := filterModules(mods, tt.excludes)
			if len(got) != len(tt.want) {
				t.Fatalf("filterModules() = %d modules %v, want %d %v", len(got), names(got), len(tt.want), tt.want)
			}
			for i, name := range tt.want {
				if got[i].Name != name {
					t.Errorf("filterModules() module[%d] = %q, want %q", i, got[i].Name, name)
				}
			}
		})
	}
}

func TestLoadSvIgnore(t *testing.T) {
	tests := []struct {
		name    string
		content string // nil = no .svignore file
		want    []string
	}{
		{"missing file", "", nil},
		{"comments and blanks skipped", "# agents tree\n\nagents/\n  exp/roubaix  \n", []string{"agents", "exp/roubaix"}},
		{"leading slash stripped", "/agents\n", []string{"agents"}},
		{"only comments", "# nothing here\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			if tt.content != "" {
				if err := os.WriteFile(filepath.Join(root, svIgnoreName), []byte(tt.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := loadSvIgnore(root)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("loadSvIgnore() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetModulesHonoursSvIgnore(t *testing.T) {
	root := t.TempDir()
	writeModule := func(rel string) {
		dir := filepath.Join(root, rel)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+rel), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeModule(".")
	writeModule("agents/skills/go-gherkin-testing/references/godog-examples")
	writeModule("exp/roubaix")
	if err := os.WriteFile(filepath.Join(root, svIgnoreName), []byte("agents/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for name, tc := range map[string]struct {
		paths   []string
		all     bool
		wantHas []string
		wantNot []string
	}{
		"all without flags": {all: true, wantHas: []string{".", "exp/roubaix"}, wantNot: []string{"agents/skills/go-gherkin-testing/references/godog-examples"}},
		// NB: --path entries resolve against the working directory, so
		// pass absolute paths here (the test's cwd is not the temp root).
		"explicit ignored path":          {paths: []string{filepath.Join(root, "agents/skills/go-gherkin-testing/references/godog-examples")}, wantNot: []string{"agents/skills/go-gherkin-testing/references/godog-examples"}},
		"explicit kept path still works": {paths: []string{filepath.Join(root, "exp/roubaix")}, wantHas: []string{"exp/roubaix"}, wantNot: []string{"agents/skills/go-gherkin-testing/references/godog-examples"}},
	} {
		t.Run(name, func(t *testing.T) {
			mods, err := getModules(root, tc.paths, nil, tc.all)
			if err != nil {
				t.Fatal(err)
			}
			got := names(mods)
			for _, want := range tc.wantHas {
				found := false
				for _, g := range got {
					found = found || g == want
				}
				if !found {
					t.Errorf("getModules() = %v, missing %q", got, want)
				}
			}
			for _, unwanted := range tc.wantNot {
				for _, g := range got {
					if g == unwanted {
						t.Errorf("getModules() = %v, should not contain ignored %q", got, unwanted)
					}
				}
			}
		})
	}
}

func names(modules []discovery.Module) []string {
	out := make([]string, len(modules))
	for i, m := range modules {
		out[i] = m.Name
	}
	return out
}
