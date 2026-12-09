package dojo

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// PinFile is the one place the dojo names its unkernel release, relative to
// the dojo folder. scripts/bump rewrites it; everything else reads it.
const PinFile = "unkernel.json"

// Pin is the unkernel release the dojo builds on: its tag and commit, the
// SHA-256 of GitHub's source tarball of that commit (the desktop page and
// the SDK are built from it), and the SHA-256 of the release's page.json,
// which in turn names the size and SHA-256 of every release asset the page
// loads (kernels, GL and Vulkan helpers, distro images).
type Pin struct {
	Repo         string `json:"repo"`
	Tag          string `json:"tag"`
	Commit       string `json:"commit"`
	SourceSHA256 string `json:"sourceSha256"`
	PageSHA256   string `json:"pageSha256"`
}

var (
	repoName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$`)
	tagName  = regexp.MustCompile(`^v[0-9A-Za-z.+-]+$`)
	hex40    = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// Validate checks that every field is well formed.
func (p Pin) Validate() error {
	switch {
	case !repoName.MatchString(p.Repo):
		return fmt.Errorf("pin: bad repo %q", p.Repo)
	case !tagName.MatchString(p.Tag):
		return fmt.Errorf("pin: bad tag %q", p.Tag)
	case !hex40.MatchString(p.Commit):
		return fmt.Errorf("pin: bad commit %q", p.Commit)
	case !hex64.MatchString(p.SourceSHA256):
		return fmt.Errorf("pin: bad sourceSha256 %q", p.SourceSHA256)
	case !hex64.MatchString(p.PageSHA256):
		return fmt.Errorf("pin: bad pageSha256 %q", p.PageSHA256)
	}
	return nil
}

// LoadPin reads the dojo's unkernel.json.
func (p Paths) LoadPin() (Pin, error) {
	var pin Pin
	data, err := os.ReadFile(filepath.Join(p.Dojo, PinFile))
	if err != nil {
		return pin, err
	}
	if err := json.Unmarshal(data, &pin); err != nil {
		return pin, fmt.Errorf("%s: %w", PinFile, err)
	}
	return pin, pin.Validate()
}

// SavePin writes unkernel.json.
func (p Paths) SavePin(pin Pin) error {
	if err := pin.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(pin, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(p.Dojo, PinFile), append(data, '\n'))
}

// Version is the npm-style version in the tag, without its "v".
func (p Pin) Version() string { return strings.TrimPrefix(p.Tag, "v") }

// ReleaseURL is where the release's assets are downloaded from.
func (p Pin) ReleaseURL(file string) string {
	if base := os.Getenv("UNKERNEL_RELEASE_URL"); base != "" {
		return strings.TrimRight(base, "/") + "/" + file
	}
	return "https://github.com/" + p.Repo + "/releases/download/" + p.Tag + "/" + file
}

// SourceURL is GitHub's tarball of the pinned commit.
func (p Pin) SourceURL() string {
	return "https://codeload.github.com/" + p.Repo + "/tar.gz/" + p.Commit
}

// Asset is one file of a release, as page.json describes it.
type Asset struct {
	File   string `json:"file"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	GZ     *Asset `json:"gz,omitempty"`
	Name   string `json:"name,omitempty"`  // distros only
	Image  string `json:"image,omitempty"` // distros only
}

// PageManifest is a release's page.json: what unkernel's own page loads.
type PageManifest struct {
	Tag       string  `json:"tag"`
	ABI       int     `json:"abi"`
	Base      string  `json:"base"`
	Linux     string  `json:"linux"`
	Kernel    Asset   `json:"kernel"`
	KernelSMP *Asset  `json:"kernelSmp"`
	GL        []Asset `json:"gl"`
	VK        *Asset  `json:"vk"`
	Distros   []Asset `json:"distros"`
}

var assetFile = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]*$`)

func (a *Asset) valid() bool {
	if a == nil {
		return true
	}
	return assetFile.MatchString(a.File) && a.Size >= 0 && hex64.MatchString(a.SHA256) && a.GZ.valid()
}

// Valid checks the file names and hashes, so they are safe to use as paths.
func (m *PageManifest) Valid() error {
	ok := m.Kernel.valid() && m.KernelSMP.valid() && m.VK.valid() && len(m.Distros) > 0
	for i := range m.GL {
		ok = ok && m.GL[i].valid()
	}
	for i := range m.Distros {
		ok = ok && m.Distros[i].valid() && distroName.MatchString(m.Distros[i].Name)
	}
	if !ok {
		return errors.New("page.json: bad file names, sizes or hashes")
	}
	return nil
}

// Distro returns the distro of that name.
func (m *PageManifest) Distro(name string) (Asset, error) {
	var names []string
	for _, d := range m.Distros {
		if d.Name == name {
			return d, nil
		}
		names = append(names, d.Name)
	}
	return Asset{}, fmt.Errorf("page.json has no distro %q (it has: %s)", name, strings.Join(names, ", "))
}

// ReleaseDir is where the pinned release's assets are cached.
func (p Pin) ReleaseDir() string { return filepath.Join(CacheDir(), p.Tag) }

// Page downloads (or reads from the cache) the release's page.json and
// checks it against the pin.
func (p Pin) Page(ctx context.Context) (*PageManifest, []byte, error) {
	file := filepath.Join(p.ReleaseDir(), "page.json")
	if err := fetchChecked(ctx, p.ReleaseURL("page.json"), file, -1, p.PageSHA256); err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var m PageManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, nil, fmt.Errorf("page.json: %w", err)
	}
	if m.Tag != p.Tag {
		return nil, nil, fmt.Errorf("page.json is for %s, not %s", m.Tag, p.Tag)
	}
	return &m, data, m.Valid()
}

// Fetch downloads (or reads from the cache) one release asset, checked
// against its size and SHA-256 from page.json.
func (p Pin) Fetch(ctx context.Context, a Asset) (string, error) {
	file := filepath.Join(p.ReleaseDir(), a.File)
	if err := fetchChecked(ctx, p.ReleaseURL(a.File), file, a.Size, a.SHA256); err != nil {
		return "", err
	}
	return file, nil
}

// fetchChecked makes file hold url's body with that SHA-256 (and size, unless
// size < 0), downloading it only if the cached copy does not match.
func fetchChecked(ctx context.Context, url, file string, size int64, sum string) error {
	ok := func() bool {
		st, err := os.Stat(file)
		if err != nil || (size >= 0 && st.Size() != size) {
			return false
		}
		got, err := hashFile(file, sha256.New())
		return err == nil && hex.EncodeToString(got) == sum
	}
	if ok() {
		return nil
	}
	if size > 1<<20 {
		fmt.Fprintf(os.Stderr, "downloading %s (%.1f MiB)\n", url, float64(size)/(1<<20))
	}
	if err := download(ctx, url, file); err != nil {
		return err
	}
	if !ok() {
		_ = os.Remove(file)
		return fmt.Errorf("%s does not match its pinned size and sha256 (%s)", url, sum)
	}
	return nil
}

// Source returns the folder holding the pinned commit's source tree,
// downloading and unpacking GitHub's tarball (checked against the pin) on
// first use.
func (p Pin) Source(ctx context.Context) (string, error) {
	dir := filepath.Join(CacheDir(), "src", p.Commit)
	stamp := filepath.Join(dir, ".unpacked")
	if b, err := os.ReadFile(stamp); err == nil && string(b) == p.SourceSHA256 {
		return dir, nil
	}
	tgz := filepath.Join(CacheDir(), "src", p.Commit+".tar.gz")
	if err := fetchChecked(ctx, p.SourceURL(), tgz, -1, p.SourceSHA256); err != nil {
		return "", err
	}
	if err := os.RemoveAll(dir); err != nil {
		return "", err
	}
	if err := untar(tgz, dir, 1); err != nil {
		return "", err
	}
	return dir, os.WriteFile(stamp, []byte(p.SourceSHA256), 0o644)
}

// untar unpacks a .tar.gz into dir, dropping the first strip path elements
// and refusing anything that would land outside dir. Only regular files
// and folders are written; symlinks are skipped.
func untar(tgz, dir string, strip int) error {
	f, err := os.Open(tgz)
	if err != nil {
		return err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("%s: %w", tgz, err)
	}
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", tgz, err)
		}
		parts := strings.Split(path.Clean(hdr.Name), "/")
		if len(parts) <= strip {
			continue
		}
		rel := path.Join(parts[strip:]...)
		dest := within(dir, rel)
		if dest == "" || dest == dir {
			continue
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			if err := out.Close(); err != nil {
				return err
			}
		}
	}
}
