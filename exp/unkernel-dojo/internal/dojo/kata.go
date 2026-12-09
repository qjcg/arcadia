package dojo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Check is a command run in the guest, and text its output must contain.
type Check struct {
	Run    string `json:"run"`
	Expect string `json:"expect"`
}

// Kata is one kata.json, plus its name and folder.
type Kata struct {
	Name          string   `json:"-"`
	Dir           string   `json:"-"`
	Title         string   `json:"title"`
	Summary       string   `json:"summary"`
	Tools         []string `json:"tools"`
	Network       bool     `json:"network"`
	GuestPackages []string `json:"guestPackages"`
	GuestPrune    []string `json:"guestPrune"`
	Checks        []Check  `json:"checks"`
	Try           []string `json:"try"`
}

// Image is the guest image file a kata boots: "" for the release's stock
// Alpine image, or one with the kata's extra Alpine packages baked in.
func (k *Kata) Image() string {
	if len(k.GuestPackages) > 0 {
		return "alpine-" + k.Name + ".erofs"
	}
	return ""
}

// ListKatas returns the names of the folders in katas/ with a kata.json,
// sorted.
func (p Paths) ListKatas() ([]string, error) {
	entries, err := os.ReadDir(p.Katas)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(p.Katas, e.Name(), "kata.json")); err == nil {
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	return names, nil
}

// LoadKata reads katas/<name>/kata.json. Unknown fields are an error, so a
// typo does not go unnoticed.
func (p Paths) LoadKata(name string) (*Kata, error) {
	dir := filepath.Join(p.Katas, name)
	data, err := os.ReadFile(filepath.Join(dir, "kata.json"))
	if name == "" || strings.ContainsAny(name, `/\`) || err != nil {
		names, _ := p.ListKatas()
		return nil, fmt.Errorf("unknown kata %q; choose one of: %s", name, strings.Join(names, ", "))
	}
	kata := &Kata{Name: name, Dir: dir}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(kata); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if kata.Title == "" {
		kata.Title = name
	}
	for _, tool := range kata.Tools {
		if _, ok := Tools[tool]; !ok {
			return nil, fmt.Errorf("%s: unknown tool %s", name, tool)
		}
	}
	return kata, nil
}

// LoadKatas loads the named katas, or all of them when names is empty.
// Names may be short forms (see ResolveKata).
func (p Paths) LoadKatas(names []string) ([]*Kata, error) {
	if len(names) == 0 {
		var err error
		if names, err = p.ListKatas(); err != nil {
			return nil, err
		}
	}
	katas := make([]*Kata, 0, len(names))
	for _, name := range names {
		kata, err := p.LoadKata(p.ResolveKata(name))
		if err != nil {
			return nil, err
		}
		katas = append(katas, kata)
	}
	return katas, nil
}

// ResolveKata resolves a kata name given as "03-emacs", "03", or "emacs". An
// unknown name comes back unchanged.
func (p Paths) ResolveKata(arg string) string {
	names, _ := p.ListKatas()
	for _, n := range names {
		if n == arg {
			return n
		}
	}
	for _, n := range names {
		num, rest, _ := strings.Cut(n, "-")
		if num == arg || rest == arg {
			return n
		}
	}
	return arg
}
