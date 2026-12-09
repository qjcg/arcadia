package dojo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPin = `{
  "repo": "pithings/unkernel",
  "tag": "v0.3.0-261208-e33fa0c",
  "commit": "e33fa0cd7c874eda0f3d586eb58832b14ccea7b1",
  "sourceSha256": "b79d64cf90b99daaa9f30f8855abe538df1a27da962289424f4e015031b7e373",
  "pageSha256": "5ae619022953583fcabff69b179d9e9b0b854cf0247bef8df08e6e6c8889fcf8"
}
`

// fakeDojo writes a dojo with two katas and a staged site.
func fakeDojo(t *testing.T) Paths {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "unkernel-dojo")
	site := `{"repo":"pithings/unkernel","tag":"v1","katas":[{"name":"01-one"},{"name":"02-two"}],"default":"01-one","wisp":"wisp/"}`
	files := map[string]string{
		PinFile:                        testPin,
		"web/state.ts":                 "export {}",
		"katas/01-one/kata.json":       `{"title":"one","tools":["terebra"],"try":["terebra --version"]}`,
		"katas/02-two/kata.json":       `{"title":"two","summary":"<b>&</b>","tools":["terebra","elbereth"],"network":true,"guestPackages":["emacs-nox"]}`,
		"staging/index.html":           "<html><head></head></html>",
		"staging/assets/page-ABC.js":   "page()",
		"staging/distros/alpine.erofs": "0123456789",
		"staging/" + SiteFile:          site,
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

func TestKatas(t *testing.T) {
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
	katas, err := p.LoadKatas(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(katas) != 2 || katas[0].Image() != "" || katas[1].Image() != "alpine-02-two.erofs" {
		t.Errorf("images: %q %q", katas[0].Image(), katas[1].Image())
	}
	// Unknown fields (such as the old "terminal") are mistakes.
	bad := filepath.Join(p.Katas, "03-bad")
	_ = os.MkdirAll(bad, 0o755)
	_ = os.WriteFile(filepath.Join(bad, "kata.json"), []byte(`{"title":"x","terminal":"xterm"}`), 0o644)
	if _, err := p.LoadKata("03-bad"); err == nil {
		t.Error("an unknown kata.json field was accepted")
	}
}

func TestPin(t *testing.T) {
	p := fakeDojo(t)
	pin, err := p.LoadPin()
	if err != nil {
		t.Fatal(err)
	}
	if pin.Version() != "0.3.0-261208-e33fa0c" {
		t.Errorf("Version() = %s", pin.Version())
	}
	if got := pin.SourceURL(); got != "https://codeload.github.com/pithings/unkernel/tar.gz/e33fa0cd7c874eda0f3d586eb58832b14ccea7b1" {
		t.Errorf("SourceURL() = %s", got)
	}
	if got := pin.ReleaseURL("page.json"); got != "https://github.com/pithings/unkernel/releases/download/v0.3.0-261208-e33fa0c/page.json" {
		t.Errorf("ReleaseURL() = %s", got)
	}
	t.Setenv("UNKERNEL_RELEASE_URL", "http://mirror/x/")
	if got := pin.ReleaseURL("a.wasm"); got != "http://mirror/x/a.wasm" {
		t.Errorf("ReleaseURL() with a mirror = %s", got)
	}
	for _, bad := range []func(*Pin){
		func(p *Pin) { p.Repo = "../evil" },
		func(p *Pin) { p.Tag = "main" },
		func(p *Pin) { p.Commit = "e33fa0c" },
		func(p *Pin) { p.SourceSHA256 = "" },
		func(p *Pin) { p.PageSHA256 = strings.ToUpper(p.PageSHA256) },
	} {
		q := pin
		bad(&q)
		if q.Validate() == nil {
			t.Errorf("Validate(%+v) = nil", q)
		}
		if p.SavePin(q) == nil {
			t.Errorf("SavePin(%+v) = nil", q)
		}
	}
	pin.Tag = "v0.4.0"
	if err := p.SavePin(pin); err != nil {
		t.Fatal(err)
	}
	if again, _ := p.LoadPin(); again != pin {
		t.Errorf("round trip = %+v", again)
	}
}

func TestPageManifest(t *testing.T) {
	sum := strings.Repeat("a", 64)
	good := func() *PageManifest {
		return &PageManifest{
			Kernel:  Asset{File: "unkernel-up.wasm", Size: 1, SHA256: sum, GZ: &Asset{File: "unkernel-up.wasm.gz", SHA256: sum}},
			GL:      []Asset{{File: "virgl.mjs", SHA256: sum}},
			Distros: []Asset{{File: "alpine.erofs", Name: "alpine", SHA256: sum}, {File: "debian.erofs", Name: "debian", SHA256: sum}},
		}
	}
	if err := good().Valid(); err != nil {
		t.Fatal(err)
	}
	for name, bad := range map[string]func(*PageManifest){
		"path in a file":  func(m *PageManifest) { m.Kernel.File = "../up.wasm" },
		"path in a gz":    func(m *PageManifest) { m.Kernel.GZ.File = "a/b.gz" },
		"short hash":      func(m *PageManifest) { m.GL[0].SHA256 = "abc" },
		"bad distro name": func(m *PageManifest) { m.Distros[0].Name = "Alpine Linux" },
		"no distros":      func(m *PageManifest) { m.Distros = nil },
	} {
		m := good()
		bad(m)
		if m.Valid() == nil {
			t.Errorf("%s: Valid() = nil", name)
		}
	}
	m := good()
	if d, err := m.Distro("debian"); err != nil || d.File != "debian.erofs" {
		t.Errorf("Distro(debian) = %+v, %v", d, err)
	}
	if _, err := m.Distro("arch"); err == nil || !strings.Contains(err.Error(), "alpine, debian") {
		t.Errorf("Distro(arch) error = %v", err)
	}
}

const testLock = `lockfileVersion: '9.0'
importers:
  .:
    dependencies:
      pnpm:
        specifier: 10.0.0
        version: 10.0.0
---
lockfileVersion: '9.0'
importers:
  .:
    devDependencies:
      typescript:
        specifier: ^5
        version: 5.9.0
  web:
    dependencies:
      react-dom:
        specifier: ^19
        version: 19.3.1(react@19.3.1)
      react:
        specifier: ^19
        version: 19.3.1
      local:
        specifier: workspace:*
        version: link:../local
    devDependencies:
      tailwindcss:
        specifier: ^4
        version: 4.2.0
packages:
  react@19.3.1:
    resolution: {integrity: sha512-cmVhY3Q=}
  react-dom@19.3.1:
    resolution: {integrity: sha512-ZG9t}
  scheduler@0.27.0:
    resolution: {integrity: sha512-c2NoZWR1bGVy}
  tailwindcss@4.2.0:
    resolution: {integrity: sha512-dHc=}
snapshots:
  react@19.3.1: {}
  react-dom@19.3.1(react@19.3.1):
    dependencies:
      react: 19.3.1
      scheduler: 0.27.0
  scheduler@0.27.0: {}
  tailwindcss@4.2.0: {}
`

func TestLock(t *testing.T) {
	file := filepath.Join(t.TempDir(), "pnpm-lock.yaml")
	if err := os.WriteFile(file, []byte(testLock), 0o644); err != nil {
		t.Fatal(err)
	}
	lock, err := ReadLock(file, "web")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := lock.Resolve("web", []string{"react-dom", "tailwindcss"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pkgs {
		got = append(got, p.Name+"@"+p.Version+" "+p.Integrity)
	}
	want := []string{
		"react@19.3.1 sha512-cmVhY3Q=",
		"react-dom@19.3.1 sha512-ZG9t",
		"scheduler@0.27.0 sha512-c2NoZWR1bGVy",
		"tailwindcss@4.2.0 sha512-dHc=",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("Resolve:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if _, err := lock.Resolve("web", []string{"local"}); err == nil {
		t.Error("a link: dependency was resolved")
	}
	if _, err := lock.Resolve("web", []string{"vite"}); err == nil {
		t.Error("a missing dependency was resolved")
	}
	if _, err := ReadLock(file, "nope"); err == nil {
		t.Error("ReadLock found a missing importer")
	}
}

func tgz(t *testing.T, files map[string]string, links map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, body := range files {
		_ = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg})
		_, _ = tw.Write([]byte(body))
	}
	for name, target := range links {
		_ = tw.WriteHeader(&tar.Header{Name: name, Linkname: target, Typeflag: tar.TypeSymlink})
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func TestUntar(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.tgz")
	blob := tgz(t, map[string]string{
		"root/ok/a.txt":            "a",
		"root/../../escape.txt":    "x",
		"root/../root2/sneaky.txt": "x",
		"/abs.txt":                 "x",
	}, map[string]string{"root/link": "/etc/passwd"})
	if err := os.WriteFile(file, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	dir := filepath.Join(parent, "out")
	if err := untar(file, dir, 1); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "ok", "a.txt")); err != nil || string(b) != "a" {
		t.Errorf("ok/a.txt = %q, %v", b, err)
	}
	if _, err := os.Lstat(filepath.Join(dir, "link")); err == nil {
		t.Error("a symlink was written")
	}
	_ = filepath.Walk(parent, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && !strings.HasPrefix(path, dir+string(filepath.Separator)) {
			t.Errorf("%s was written outside the folder", path)
		}
		return nil
	})
}

func TestInstall(t *testing.T) {
	blob := tgz(t, map[string]string{"package/index.js": "x", "package/LICENSE": "MIT"}, nil)
	sum := sha512.Sum512(blob)
	pkg := Package{Name: "@scope/fake", Version: "1.0.0", Integrity: "sha512-" + base64.StdEncoding.EncodeToString(sum[:])}
	if got := pkg.Tarball(); got != "https://registry.npmjs.org/@scope/fake/-/fake-1.0.0.tgz" {
		t.Errorf("Tarball() = %s", got)
	}
	cache := t.TempDir()
	t.Setenv("UNKERNEL_CACHE_DIR", cache)
	cached := filepath.Join(cache, "npm", "@scope+fake-1.0.0.tgz")
	_ = os.MkdirAll(filepath.Dir(cached), 0o755)
	if err := os.WriteFile(cached, blob, 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	nm, err := Install(context.Background(), dir, []Package{pkg})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(nm, "@scope", "fake", "LICENSE")); string(b) != "MIT" {
		t.Errorf("LICENSE = %q", b)
	}
	if _, err := Install(context.Background(), dir, []Package{{Name: "../evil", Integrity: pkg.Integrity}}); err == nil {
		t.Error("a package name with a path was installed")
	}
}

func TestServer(t *testing.T) {
	p := fakeDojo(t)
	wisp := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "wisp") })
	ts := httptest.NewServer(&Server{Paths: p, Fallback: "02-two", Wisp: wisp})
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
	resp, _ = get("GET", "/assets/page-ABC.js", "")
	if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "immutable") || !strings.HasPrefix(resp.Header.Get("Content-Type"), "text/javascript") {
		t.Errorf("asset = %q %q", cc, resp.Header.Get("Content-Type"))
	}
	resp, body = get("GET", "/distros/alpine.erofs", "bytes=2-4")
	if resp.StatusCode != 206 || body != "234" || resp.Header.Get("Content-Range") != "bytes 2-4/10" {
		t.Errorf("Range = %d %q %q", resp.StatusCode, body, resp.Header.Get("Content-Range"))
	}
	resp, _ = get("GET", "/distros/alpine.erofs", "bytes=20-")
	if resp.StatusCode != 416 || resp.Header.Get("Content-Range") != "bytes */10" {
		t.Errorf("unsatisfiable Range = %d %q", resp.StatusCode, resp.Header.Get("Content-Range"))
	}
	resp, body = get("GET", "/"+SiteFile, "")
	var site Site
	if err := json.Unmarshal([]byte(body), &site); resp.StatusCode != 200 || err != nil || site.Default != "02-two" || site.Wisp != "wisp/" {
		t.Errorf("dojo.json = %d %v %+v", resp.StatusCode, err, site)
	}
	if _, body := get("GET", "/wisp/", ""); body != "wisp" {
		t.Errorf("/wisp/ = %q", body)
	}
	resp, _ = get("POST", "/", "")
	if resp.StatusCode != 405 || resp.Header.Get("Allow") != "GET, HEAD" {
		t.Errorf("POST = %d", resp.StatusCode)
	}
	for _, path := range []string{"/nope", "/assets/", "/../unkernel.json", "/%2e%2e/unkernel.json", "/katas/01-one/kata.json", "/assets/../../unkernel.json"} {
		if resp, _ := get("GET", path, ""); resp.StatusCode != 404 {
			t.Errorf("GET %s = %d, want 404", path, resp.StatusCode)
		}
	}

	// Without a proxy, the page is told there is none.
	ts2 := httptest.NewServer(&Server{Paths: p})
	defer ts2.Close()
	resp, err := http.Get(ts2.URL + "/" + SiteFile)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	site = Site{}
	_ = json.NewDecoder(resp.Body).Decode(&site)
	if site.Wisp != "" || site.Default != "01-one" {
		t.Errorf("dojo.json without a proxy = %+v", site)
	}
}

func TestHTTPServer(t *testing.T) {
	s := HTTPServer(http.NotFoundHandler())
	if s.ReadHeaderTimeout == 0 || s.IdleTimeout == 0 || s.MaxHeaderBytes == 0 {
		t.Errorf("HTTPServer has no limits: %+v", s)
	}
}
