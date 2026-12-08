package dojo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDojo writes a dojo with two katas and a staged file.
func fakeDojo(t *testing.T) Paths {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "unkernel-dojo")
	files := map[string]string{
		"index.html":                   "<html><head></head></html>",
		"web/boot.mjs":                 "boot()",
		"katas/01-one/kata.json":       `{"title":"one","tools":["terebra"],"terminal":"xterm","try":["terebra --version"]}`,
		"katas/02-two/kata.json":       `{"title":"two","summary":"<b>&</b>","tools":["terebra","elbereth"],"terminal":"ghostty","network":true,"guestPackages":["emacs-nox"]}`,
		"katas/02-two/about.html":      "about",
		"staging/distros/alpine.erofs": "0123456789",
	}
	for name, body := range files {
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return At(dir)
}

func TestLocate(t *testing.T) {
	p := fakeDojo(t)
	t.Setenv("DOJO_DIR", "")
	t.Chdir(filepath.Join(p.Dojo, "katas", "01-one"))
	got, err := Locate()
	if err != nil {
		t.Fatal(err)
	}
	if got != p {
		t.Fatalf("Locate() = %+v, want %+v", got, p)
	}
}

func TestResolveKata(t *testing.T) {
	p := fakeDojo(t)
	for arg, want := range map[string]string{
		"01-one": "01-one", "01": "01-one", "two": "02-two", "03": "03",
	} {
		if got := p.ResolveKata(arg); got != want {
			t.Errorf("ResolveKata(%q) = %q, want %q", arg, got, want)
		}
	}
	if _, err := p.LoadKata("../katas"); err == nil {
		t.Error("LoadKata accepted a path")
	}
	if _, err := p.LoadKata("nope"); err == nil || !strings.Contains(err.Error(), "01-one, 02-two") {
		t.Errorf("LoadKata(nope) error = %v", err)
	}
}

func TestManifestOrder(t *testing.T) {
	p := fakeDojo(t)
	katas, err := p.LoadKatas(nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Manifest("01-one", katas, func(k *Kata, o *Object) {
		if k.Network {
			o.Set("network", false)
			o.Set("note", "off")
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// The order JavaScript gives { name, ...defaults, ...kataJson, image }.
	want := `{"default":"01-one","katas":[` +
		`{"name":"01-one","guestPackages":[],"checks":[],"network":false,"title":"one","tools":["terebra"],"terminal":"xterm","try":["terebra --version"],"image":"alpine.erofs"},` +
		`{"name":"02-two","guestPackages":["emacs-nox"],"checks":[],"network":false,"title":"two","summary":"<b>&</b>","tools":["terebra","elbereth"],"terminal":"ghostty","image":"alpine-02-two.erofs","note":"off"}]}`
	if string(got) != want {
		t.Fatalf("Manifest:\n got %s\nwant %s", got, want)
	}
}

func TestServer(t *testing.T) {
	p := fakeDojo(t)
	ts := httptest.NewServer(&Server{Paths: p, Fallback: "02-two"})
	defer ts.Close()
	get := func(method, path, rng string) (*http.Response, string) {
		req, _ := http.NewRequest(method, ts.URL+path, nil)
		if rng != "" {
			req.Header.Set("Range", rng)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp, string(body)
	}
	resp, body := get("GET", "/", "")
	if resp.StatusCode != 200 || body != "<html><head></head></html>" {
		t.Errorf("GET / = %d %q", resp.StatusCode, body)
	}
	for k, v := range Isolation {
		if resp.Header.Get(k) != v {
			t.Errorf("%s = %q, want %q", k, resp.Header.Get(k), v)
		}
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("index Cache-Control = %q", cc)
	}
	resp, body = get("GET", "/distros/alpine.erofs", "bytes=2-4")
	if resp.StatusCode != 206 || body != "234" || resp.Header.Get("Content-Range") != "bytes 2-4/10" {
		t.Errorf("Range = %d %q %q", resp.StatusCode, body, resp.Header.Get("Content-Range"))
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "public, max-age=3600" {
		t.Errorf("staged Cache-Control = %q", cc)
	}
	resp, _ = get("GET", "/distros/alpine.erofs", "bytes=20-")
	if resp.StatusCode != 416 || resp.Header.Get("Content-Range") != "bytes */10" {
		t.Errorf("unsatisfiable Range = %d %q", resp.StatusCode, resp.Header.Get("Content-Range"))
	}
	resp, body = get("GET", "/katas.json", "")
	if resp.StatusCode != 200 || !strings.HasPrefix(body, `{"default":"02-two","katas":[{"name":"01-one"`) {
		t.Errorf("katas.json = %d %s", resp.StatusCode, body)
	}
	resp, _ = get("POST", "/", "")
	if resp.StatusCode != 405 || resp.Header.Get("Allow") != "GET, HEAD" {
		t.Errorf("POST = %d", resp.StatusCode)
	}
	for _, path := range []string{"/nope", "/web/", "/web/../index.html", "/web/%2e%2e/index.html", "/katas/../../etc/passwd"} {
		if resp, _ := get("GET", path, ""); resp.StatusCode != 404 {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}
}

func TestExtract(t *testing.T) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range map[string]string{"package/dist/a.js": "a", "package/LICENSE": "MIT", "package/other": "x"} {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(body))
	}
	tw.Close()
	zw.Close()
	sum := sha512.Sum512(buf.Bytes())
	pkg := Package{Name: "@scope/fake", Version: "1.0.0", Integrity: "sha512-" + base64.StdEncoding.EncodeToString(sum[:])}

	cache := t.TempDir()
	t.Setenv("UNKERNEL_CACHE_DIR", cache)
	tgz := filepath.Join(cache, "npm", "@scope+fake-1.0.0.tgz")
	_ = os.MkdirAll(filepath.Dir(tgz), 0o755)
	if err := os.WriteFile(tgz, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	written, err := pkg.Extract(context.Background(), func(name string) string {
		if name == "dist/a.js" || name == "LICENSE" {
			return filepath.Join(out, filepath.Base(name))
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 2 {
		t.Fatalf("written = %v", written)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "LICENSE")); string(b) != "MIT" {
		t.Errorf("LICENSE = %q", b)
	}
	if got := pkg.Tarball(); got != "https://registry.npmjs.org/@scope/fake/-/fake-1.0.0.tgz" {
		t.Errorf("Tarball() = %s", got)
	}
}
