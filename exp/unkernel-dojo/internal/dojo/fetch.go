package dojo

import (
	"context"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// UnkernelVersion is the unkernel release the dojo runs: its browser runtime
// (from the npm tarball) and its stock Alpine image (from the GitHub
// release) must match.
const UnkernelVersion = "0.2.0-261127-3b71fa5"

// Package is a pinned npm registry tarball. Staging downloads it over HTTPS
// and checks its integrity, so no Node or npm is involved; only the files
// the browser loads are taken out of it.
type Package struct {
	Name      string
	Version   string
	Integrity string // sha512-<base64>, as in an npm lockfile
}

// Tarball is the registry URL of the package's tarball.
func (p Package) Tarball() string {
	base := p.Name
	if i := strings.LastIndex(base, "/"); i >= 0 {
		base = base[i+1:]
	}
	return fmt.Sprintf("https://registry.npmjs.org/%s/-/%s-%s.tgz", p.Name, base, p.Version)
}

// The browser-side packages the page loads.
var (
	Unkernel = Package{
		Name: "unkernel", Version: UnkernelVersion,
		Integrity: "sha512-GoHaEnhdJkK9JNU2q8uy1VYjhdnZrolQxPPpQIPr4wQQzK0PjICIOkvwSBo/PuEj8J0r4ygMHTKFEvJKsTRi8A==",
	}
	Xterm = Package{
		Name: "@xterm/xterm", Version: "6.0.0",
		Integrity: "sha512-TQwDdQGtwwDt+2cgKDLn0IRaSxYu1tSUjgKarSDkUM0ZNiSRXFpjxEsvc/Zgc5kq5omJ+V0a8/kIM2WD3sMOYg==",
	}
	XtermFit = Package{
		Name: "@xterm/addon-fit", Version: "0.11.0",
		Integrity: "sha512-jYcgT6xtVYhnhgxh3QgYDnnNMYTcf8ElbxxFzX0IZo+vabQqSPAjC3c1wJrKB5E19VwQei89QCiZZP86DCPF7g==",
	}
	GhosttyWeb = Package{
		Name: "ghostty-web", Version: "0.4.0",
		Integrity: "sha512-0puDBik2qapbD/QQBW9o5ZHfXnZBqZWx/ctBiVtKZ6ZLds4NYb+wZuw1cRLXZk9zYovIQ908z3rvFhexAvc5Hg==",
	}
)

// CacheDir is where downloads are kept between runs: $UNKERNEL_CACHE_DIR,
// $XDG_CACHE_HOME/unkernel, or ~/.cache/unkernel, the same place unkernel's
// own fetchDistro uses.
func CacheDir() string {
	if dir := os.Getenv("UNKERNEL_CACHE_DIR"); dir != "" {
		abs, _ := filepath.Abs(dir)
		return abs
	}
	if xdg := os.Getenv("XDG_CACHE_HOME"); filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "unkernel")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".cache", "unkernel")
	}
	return filepath.Join(os.TempDir(), "unkernel-cache")
}

// Fetch returns the path of the package's tarball in the cache, downloading
// it first if it is missing or does not match its integrity.
func (p Package) Fetch(ctx context.Context) (string, error) {
	algo, want, ok := strings.Cut(p.Integrity, "-")
	if !ok || algo != "sha512" {
		return "", fmt.Errorf("%s: unsupported integrity %q", p.Name, p.Integrity)
	}
	file := filepath.Join(CacheDir(), "npm", strings.ReplaceAll(p.Name, "/", "+")+"-"+p.Version+".tgz")
	check := func() bool {
		sum, err := hashFile(file, sha512.New())
		return err == nil && base64.StdEncoding.EncodeToString(sum) == want
	}
	if check() {
		return file, nil
	}
	if err := download(ctx, p.Tarball(), file); err != nil {
		return "", err
	}
	if !check() {
		_ = os.Remove(file)
		return "", fmt.Errorf("%s: %s does not match %s", p.Name, p.Tarball(), p.Integrity)
	}
	return file, nil
}

// DistroIndex is a release's distros.json.
type DistroIndex struct {
	Distros []Distro `json:"distros"`
}

// Distro is one guest image in a release.
type Distro struct {
	Name   string `json:"name"`
	File   string `json:"file"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

var (
	distroName = regexp.MustCompile(`^[a-z0-9]+$`)
	distroFile = regexp.MustCompile(`^[a-z0-9]+\.(erofs|ext4)$`)
	hex64      = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func (ix *DistroIndex) valid() bool {
	for _, d := range ix.Distros {
		if !distroName.MatchString(d.Name) || !distroFile.MatchString(d.File) || d.Size < 0 || !hex64.MatchString(d.SHA256) {
			return false
		}
	}
	return len(ix.Distros) > 0
}

// FetchDistro does what unkernel's fetchDistro does for the Node SDK: it
// downloads a stock guest image from the release matching UnkernelVersion
// (or $UNKERNEL_RELEASE_URL) into CacheDir()/v<version>/, checks its size and
// SHA-256, and returns its path. With no network it falls back to a cached
// index and image.
func FetchDistro(ctx context.Context, name string) (string, error) {
	if !distroName.MatchString(name) {
		return "", fmt.Errorf("not a distro name: %q (a name is [a-z0-9]+)", name)
	}
	base, tag := os.Getenv("UNKERNEL_RELEASE_URL"), ""
	if base != "" {
		base = strings.TrimRight(base, "/") + "/"
		sum := sha256.Sum256([]byte(base))
		tag = "url-" + hex.EncodeToString(sum[:])[:12]
	} else {
		tag = "v" + UnkernelVersion
		base = "https://github.com/pithings/unkernel/releases/download/" + tag + "/"
	}
	dir := filepath.Join(CacheDir(), tag)
	indexFile := filepath.Join(dir, "distros.json")

	var index DistroIndex
	body, err := get(ctx, base+"distros.json")
	if err == nil {
		if err = json.Unmarshal(body, &index); err == nil && !index.valid() {
			err = errors.New("not a distros.json index")
		}
		if err == nil {
			err = writeAtomic(indexFile, body)
		}
	}
	if err != nil {
		cached, rerr := os.ReadFile(indexFile)
		if rerr != nil {
			return "", fmt.Errorf("cannot read %sdistros.json: %w; unkernel images are downloaded on first use into %s", base, err, dir)
		}
		index = DistroIndex{}
		if err := json.Unmarshal(cached, &index); err != nil || !index.valid() {
			return "", fmt.Errorf("%s is not a distros.json index", indexFile)
		}
	}
	var entry *Distro
	var names []string
	for i := range index.Distros {
		names = append(names, index.Distros[i].Name)
		if index.Distros[i].Name == name {
			entry = &index.Distros[i]
		}
	}
	if entry == nil {
		return "", fmt.Errorf("no distro %q in %sdistros.json (it has: %s)", name, base, strings.Join(names, ", "))
	}
	file := filepath.Join(dir, entry.File)
	verified := func() bool {
		st, err := os.Stat(file)
		if err != nil || st.Size() != entry.Size {
			return false
		}
		sum, err := hashFile(file, sha256.New())
		return err == nil && hex.EncodeToString(sum) == entry.SHA256
	}
	if verified() {
		return file, nil
	}
	fmt.Fprintf(os.Stderr, "downloading %s%s (%.1f MiB)\n", base, entry.File, float64(entry.Size)/(1<<20))
	if err := download(ctx, base+entry.File, file); err != nil {
		return "", err
	}
	if !verified() {
		_ = os.Remove(file)
		return "", fmt.Errorf("%s%s does not match its size and sha256 in distros.json", base, entry.File)
	}
	return file, nil
}

func hashFile(file string, h hash.Hash) ([]byte, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

func request(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp, nil
}

func get(ctx context.Context, url string) ([]byte, error) {
	resp, err := request(ctx, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// download writes url to file through a temporary file in the same folder.
func download(ctx context.Context, url, file string) error {
	resp, err := request(ctx, url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return fmt.Errorf("GET %s: %w", url, err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), file)
}

func writeAtomic(file string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, file)
}
