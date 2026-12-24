package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/qjcg/arcadia/cmd/sv/internal/discovery"
)

func getModules(root string, modulePaths, excludes []string, allModules bool) ([]discovery.Module, error) {
	var modules []discovery.Module
	var err error

	if allModules {
		modules, err = discovery.FindModules(root)
	} else if len(modulePaths) > 0 {
		for _, p := range modulePaths {
			absPath, pathErr := filepath.Abs(p)
			if pathErr != nil {
				return nil, pathErr
			}
			rel, pathErr := filepath.Rel(root, absPath)
			if pathErr != nil {
				return nil, pathErr
			}
			modules = append(modules, discovery.Module{Name: filepath.ToSlash(rel), Path: absPath})
		}
	} else {
		cwd, _ := os.Getwd()
		m, pathErr := discovery.GetCurrentModule(root, cwd)
		if pathErr != nil {
			return nil, pathErr
		}
		modules = []discovery.Module{m}
	}
	if err != nil {
		return nil, err
	}

	// The repo-root .svignore applies on top of the --exclude flags, so
	// ignored trees are skipped no matter how sv was invoked (bare
	// `sv next --all`, an explicit --path, or from inside the module).
	ignored, err := loadSvIgnore(root)
	if err != nil {
		return nil, err
	}
	return filterModules(modules, append(cleanExcludes(excludes), ignored...)), nil
}

// svIgnoreName is the repo-root file listing module paths (one per line,
// blank lines and #-comments ignored) that sv must ignore completely:
// they never produce versions, tags, or changelogs.
const svIgnoreName = ".svignore"

func loadSvIgnore(root string) ([]string, error) {
	f, err := os.Open(filepath.Join(root, svIgnoreName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", svIgnoreName, err)
	}
	defer f.Close()

	var ignores []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if cleaned := cleanExclude(line); cleaned != "" {
			ignores = append(ignores, cleaned)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", svIgnoreName, err)
	}
	return ignores, nil
}

// cleanExclude normalises one exclude entry: surrounding whitespace and a
// leading or trailing slash (e.g. "agents/") do not affect matching.
func cleanExclude(e string) string {
	return strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(e), "/"), "/")
}

func cleanExcludes(excludes []string) []string {
	cleaned := make([]string, 0, len(excludes))
	for _, e := range excludes {
		if e = cleanExclude(e); e != "" {
			cleaned = append(cleaned, e)
		}
	}
	return cleaned
}

// filterModules removes modules that match an entry in excludes, either by
// exact repo-relative path (e.g. "." or "exp/foo") or by directory subtree
// prefix (e.g. "exp" also prunes "exp/roubaix", "exp/roubaix/internal", ...).
func filterModules(modules []discovery.Module, excludes []string) []discovery.Module {
	if len(excludes) == 0 {
		return modules
	}
	filtered := make([]discovery.Module, 0, len(modules))
	for _, m := range modules {
		if !isExcluded(m.Name, excludes) {
			filtered = append(filtered, m)
		}
	}
	return filtered
}

// isExcluded reports whether moduleName falls under any excluded path.
// An exclude matches the module if the module's repo-relative path equals
// the exclude, or begins with the exclude followed by a path separator.
func isExcluded(moduleName string, excludes []string) bool {
	for _, e := range excludes {
		if moduleName == e || strings.HasPrefix(moduleName, e+"/") {
			return true
		}
	}
	return false
}
