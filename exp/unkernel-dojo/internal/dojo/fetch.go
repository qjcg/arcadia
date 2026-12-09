package dojo

import (
	"context"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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

var (
	distroName = regexp.MustCompile(`^[a-z0-9]+$`)
	hex64      = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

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

// copyTree copies the regular files under from into to.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dest := filepath.Join(to, rel)
		if d.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return CopyFile(p, dest)
	})
}

// CopyFile copies a file, creating its folder.
func CopyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
