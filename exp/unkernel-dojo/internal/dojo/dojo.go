// Package dojo holds what the dojo's server, staging, export and checks
// share: where things live, the Go tools a kata can put on PATH, and the
// katas themselves. Package paths are relative to the arcadia repository
// root, so the binaries are built from this checkout, not from a published
// @version.
package dojo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// MountPoint is where a kata's tools are mounted, read-only. It is already on
// Alpine's PATH.
const MountPoint = "/usr/local/bin"

// Tool is a Go program a kata can put on PATH.
type Tool struct {
	Pkg         string   // package path, relative to the repository root
	VersionArgs []string // arguments that print its version
}

// Tools maps the names katas use to the packages they are built from.
var Tools = map[string]Tool{
	"terebra": {Pkg: "./exp/terebra", VersionArgs: []string{"--version"}},
	"pavona":  {Pkg: "./exp/pavona", VersionArgs: []string{"--version"}},
	// Terminal build: without -tags ebiten, so no cgo, X11 or ALSA.
	"fractalis": {Pkg: "./exp/fractalis/cmd/fractalis", VersionArgs: []string{"--version"}},
	"elbereth":  {Pkg: "./exp/elbereth/cmd/elbereth", VersionArgs: []string{"version"}},
}

// Paths are the dojo's directories.
type Paths struct {
	Dojo    string // exp/unkernel-dojo
	Repo    string // the arcadia checkout
	Staging string // build output the page serves
	Katas   string // one folder per kata
}

// Locate finds the dojo from $DOJO_DIR, or by walking up from the working
// directory: it works from the repository root, the dojo, or anywhere below
// either.
func Locate() (Paths, error) {
	if dir := os.Getenv("DOJO_DIR"); dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return Paths{}, err
		}
		if !isDojo(abs) {
			return Paths{}, fmt.Errorf("DOJO_DIR=%s is not the unkernel dojo", dir)
		}
		return At(abs), nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return Paths{}, err
	}
	for {
		if isDojo(dir) {
			return At(dir), nil
		}
		if sub := filepath.Join(dir, "exp", "unkernel-dojo"); isDojo(sub) {
			return At(sub), nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Paths{}, errors.New("cannot find exp/unkernel-dojo; run from the arcadia checkout or set DOJO_DIR")
		}
		dir = parent
	}
}

func isDojo(dir string) bool {
	for _, name := range []string{"index.html", "web", "katas"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return false
		}
	}
	return true
}

// At returns the paths for the dojo in dir, without checking it.
func At(dir string) Paths {
	return Paths{
		Dojo:    dir,
		Repo:    filepath.Dir(filepath.Dir(dir)),
		Staging: filepath.Join(dir, "staging"),
		Katas:   filepath.Join(dir, "katas"),
	}
}
