package dojo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// Package is an npm registry tarball with its integrity. Staging downloads
// it over HTTPS and checks the integrity, so no Node or npm is involved.
type Package struct {
	Name      string
	Version   string
	Integrity string // sha512-<base64>, as in a lockfile
}

// Tarball is the registry URL of the package's tarball.
func (p Package) Tarball() string {
	base := p.Name
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	return fmt.Sprintf("https://registry.npmjs.org/%s/-/%s-%s.tgz", p.Name, base, p.Version)
}

// Lock is the part of a pnpm lockfile (v9) the dojo reads: one importer's
// dependencies, and every package's integrity and dependencies.
type Lock struct {
	Importers map[string]struct {
		Dependencies    map[string]lockDep `yaml:"dependencies"`
		DevDependencies map[string]lockDep `yaml:"devDependencies"`
	} `yaml:"importers"`
	Packages map[string]struct {
		Resolution struct {
			Integrity string `yaml:"integrity"`
		} `yaml:"resolution"`
	} `yaml:"packages"`
	Snapshots map[string]struct {
		Dependencies map[string]string `yaml:"dependencies"`
	} `yaml:"snapshots"`
}

type lockDep struct {
	Version string `yaml:"version"`
}

// ReadLock reads a pnpm lockfile. pnpm writes a document for its own
// install before the project's; the one with importer imp is returned.
func ReadLock(file, imp string) (*Lock, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var l Lock
		if err := dec.Decode(&l); errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s has no importer %q", file, imp)
		} else if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if _, ok := l.Importers[imp]; ok {
			return &l, nil
		}
	}
}

// bare drops pnpm's peer suffix: "19.3.1(react@19.3.1)" is "19.3.1".
func bare(version string) string {
	v, _, _ := strings.Cut(version, "(")
	return v
}

// Resolve returns roots (dependencies of importer imp) and everything they
// depend on, as pinned packages, sorted by name.
func (l *Lock) Resolve(imp string, roots []string) ([]Package, error) {
	im := l.Importers[imp]
	seen := map[string]Package{}
	var walk func(name, version string) error
	walk = func(name, version string) error {
		if _, ok := seen[name]; ok {
			return nil
		}
		key := name + "@" + bare(version)
		pkg, ok := l.Packages[key]
		if !ok || pkg.Resolution.Integrity == "" {
			return fmt.Errorf("lockfile has no integrity for %s", key)
		}
		seen[name] = Package{Name: name, Version: bare(version), Integrity: pkg.Resolution.Integrity}
		for dep, v := range l.Snapshots[name+"@"+version].Dependencies {
			if err := walk(dep, v); err != nil {
				return err
			}
		}
		return nil
	}
	for _, name := range roots {
		dep, ok := im.Dependencies[name]
		if !ok {
			dep, ok = im.DevDependencies[name]
		}
		if !ok {
			return nil, fmt.Errorf("importer %q does not depend on %s", imp, name)
		}
		if strings.HasPrefix(dep.Version, "link:") || strings.Contains(bare(dep.Version), "@") {
			return nil, fmt.Errorf("%s: unsupported lockfile version %q", name, dep.Version)
		}
		if err := walk(name, dep.Version); err != nil {
			return nil, err
		}
	}
	var out []Package
	for _, p := range seen {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Package) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// Install unpacks packages into dir/node_modules/<name>, as npm would lay
// them out flat, skipping those already there at the same version. It
// returns the node_modules folder.
func Install(ctx context.Context, dir string, pkgs []Package) (string, error) {
	nm := filepath.Join(dir, "node_modules")
	for _, p := range pkgs {
		dest := within(nm, p.Name)
		if dest == "" || dest == nm {
			return "", fmt.Errorf("bad package name %q", p.Name)
		}
		stamp := filepath.Join(dest, ".integrity")
		if b, err := os.ReadFile(stamp); err == nil && string(b) == p.Integrity {
			continue
		}
		tgz, err := p.Fetch(ctx)
		if err != nil {
			return "", err
		}
		if err := os.RemoveAll(dest); err != nil {
			return "", err
		}
		if err := untar(tgz, dest, 1); err != nil {
			return "", err
		}
		if err := os.WriteFile(stamp, []byte(p.Integrity), 0o644); err != nil {
			return "", err
		}
	}
	return nm, nil
}
