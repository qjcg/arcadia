package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestPruner(t *testing.T) {
	p, err := newPruner([]string{"*.el.gz", "usr/share/emacs/*/etc/images", "doc/[!a]?.txt"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		rel  string
		want bool
	}{
		{"usr/share/emacs/30.2/lisp/subr.el.gz", true}, // no slash: matches the base name too
		{"subr.el.gz", true},
		{"subr.el", false},
		{"usr/share/emacs/30.2/etc/images", true},
		{"usr/share/emacs/30.2/etc/images/x.png", false}, // a pruned directory is skipped whole
		{"usr/share/emacs/30.2/etc/refcards", false},
		{"doc/b1.txt", true},
		{"doc/a1.txt", false},
	}
	for _, tt := range tests {
		if got := p.matches(tt.rel); got != tt.want {
			t.Errorf("matches(%q) = %v, want %v", tt.rel, got, tt.want)
		}
	}
	var none *pruner
	if none.matches("anything") {
		t.Error("a nil pruner must match nothing")
	}
}

const sampleIndex = `C:Q1abc
P:emacs-nox
V:30.2-r0
D:so:libc.musl-aarch64.so.1 libgnutls so:libz.so.1=1.3 !conflicting musl>=1.2
p:cmd:emacs=30.2-r0

P:gnutls-libs
V:3.8-r1
D:nettle
p:so:libgnutls.so.30=30

P:libgnutls
V:3.8-r1
p:so:libgnutls.so.30=30

P:zlib
V:1.3-r0
p:so:libz.so.1=1.3

P:nettle
V:3.10-r0
`

func sampleIndexes(t *testing.T) (map[string]*pkg, map[string][]string) {
	t.Helper()
	pkgs, provides := map[string]*pkg{}, map[string][]string{}
	parseIndex(sampleIndex, "main", pkgs, provides)
	return pkgs, provides
}

func TestParseIndex(t *testing.T) {
	pkgs, provides := sampleIndexes(t)
	e := pkgs["emacs-nox"]
	if e == nil || e.ver != "30.2-r0" || e.repo != "main" {
		t.Fatalf("emacs-nox = %+v", e)
	}
	wantDeps := []string{"so:libc.musl-aarch64.so.1", "libgnutls", "so:libz.so.1=1.3", "!conflicting", "musl>=1.2"}
	if !reflect.DeepEqual(e.deps, wantDeps) {
		t.Errorf("deps = %q, want %q", e.deps, wantDeps)
	}
	if got := provides["so:libgnutls.so.30"]; !reflect.DeepEqual(got, []string{"gnutls-libs", "libgnutls"}) {
		t.Errorf("provides = %q", got)
	}
}

func TestClosure(t *testing.T) {
	pkgs, provides := sampleIndexes(t)
	got, err := closure([]string{"emacs-nox"}, pkgs, provides)
	if err != nil {
		t.Fatal(err)
	}
	// Breadth first. The shortest provider of so:libz.so.1 is zlib, the
	// shortest provider of so:libgnutls.so.30 is libgnutls (then
	// gnutls-libs is only reached by name), "!conflicting" and musl are
	// skipped, and unresolvable tokens are ignored.
	want := []string{"emacs-nox", "libgnutls", "zlib"}
	if !slices.Equal(got, want) {
		t.Errorf("closure = %q, want %q", got, want)
	}
	if _, err := closure([]string{"nope"}, pkgs, provides); err == nil || !strings.Contains(err.Error(), "unknown Alpine package nope") {
		t.Errorf("unknown package error = %v", err)
	}
}

func TestResolve(t *testing.T) {
	pkgs, provides := sampleIndexes(t)
	tests := map[string]string{
		"zlib":               "zlib",
		"zlib>=1.0":          "zlib",
		"so:libz.so.1=1.3":   "zlib",
		"so:libgnutls.so.30": "libgnutls",
		"!zlib":              "",
		"musl":               "",
		"so:missing.so":      "",
	}
	for token, want := range tests {
		if got := resolve(token, pkgs, provides); got != want {
			t.Errorf("resolve(%q) = %q, want %q", token, got, want)
		}
	}
}

// tarEntries writes a tar stream. When end is false it has no trailing zero
// blocks, like the signature and control parts of an .apk.
func tarEntries(t *testing.T, entries []tar.Header, bodies map[string]string, end bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, h := range entries {
		h := h
		h.Size = int64(len(bodies[h.Name]))
		if h.Typeflag != tar.TypeReg {
			h.Size = 0
		}
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte(bodies[h.Name])); err != nil {
				t.Fatal(err)
			}
		}
	}
	if end {
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	if err := tw.Flush(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func gz(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(data)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// makeAPK builds a signature, control and data stream, concatenated.
func makeAPK(t *testing.T, data []tar.Header, bodies map[string]string) []byte {
	t.Helper()
	sig := tarEntries(t, []tar.Header{{Name: ".SIGN.RSA.test.rsa.pub", Typeflag: tar.TypeReg, Mode: 0o644}}, map[string]string{".SIGN.RSA.test.rsa.pub": "sig"}, false)
	ctl := tarEntries(t, []tar.Header{{Name: ".PKGINFO", Typeflag: tar.TypeReg, Mode: 0o644}}, map[string]string{".PKGINFO": "pkgname = x"}, false)
	return slices.Concat(gz(t, sig), gz(t, ctl), gz(t, tarEntries(t, data, bodies, true)))
}

func TestExtractAPK(t *testing.T) {
	apk := makeAPK(t, []tar.Header{
		{Name: "usr/", Typeflag: tar.TypeDir, Mode: 0o700},
		{Name: "usr/bin/tool", Typeflag: tar.TypeReg, Mode: 0o4755}, // setuid is dropped
		{Name: "usr/share/readme", Typeflag: tar.TypeReg, Mode: 0o464},
		{Name: "usr/share/private", Typeflag: tar.TypeReg, Mode: 0o004},
		{Name: "usr/bin/alias", Typeflag: tar.TypeSymlink, Linkname: "./tool"},
		{Name: "usr/bin/up", Typeflag: tar.TypeSymlink, Linkname: "../share/readme"},
		{Name: "usr/bin/hard", Typeflag: tar.TypeLink, Linkname: "usr/bin/tool"},
		{Name: "/abs/file", Typeflag: tar.TypeReg, Mode: 0o644},
	}, map[string]string{"usr/bin/tool": "#!/bin/sh\n", "usr/share/readme": "hi", "usr/share/private": "x", "/abs/file": "a"})

	dest := t.TempDir()
	if err := extractAPK(apk, dest); err != nil {
		t.Fatal(err)
	}
	modes := map[string]os.FileMode{
		".PKGINFO":          0o644,
		"usr/bin/tool":      0o755,
		"usr/bin/hard":      0o755,
		"usr/share/readme":  0o644, // 0464 loses group write, then loses exec bits it never had
		"abs/file":          0o644, // a leading slash is stripped
		"usr/share/private": 0o604, // owner read and write are forced on
	}
	for name, want := range modes {
		info, err := os.Stat(filepath.Join(dest, name))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if info.Mode().Perm() != want {
			t.Errorf("%s mode = %v, want %v", name, info.Mode().Perm(), want)
		}
	}
	for name, want := range map[string]string{"usr/bin/alias": "tool", "usr/bin/up": "../share/readme"} {
		if got, err := os.Readlink(filepath.Join(dest, name)); err != nil || got != want {
			t.Errorf("readlink %s = %q, %v; want %q", name, got, err, want)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "usr/bin/hard")); string(b) != "#!/bin/sh\n" {
		t.Errorf("hard link content = %q", b)
	}
}

func TestExtractAPKRefuses(t *testing.T) {
	tests := []struct {
		name string
		hdr  tar.Header
		want string
	}{
		{"absolute symlink", tar.Header{Name: "bin/x", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd"}, "absolute"},
		{"symlink out of tree", tar.Header{Name: "bin/x", Typeflag: tar.TypeSymlink, Linkname: "../../../etc"}, "outside"},
		{"hard link out of tree", tar.Header{Name: "bin/x", Typeflag: tar.TypeLink, Linkname: "../x"}, "outside"},
		{"path traversal", tar.Header{Name: "../evil", Typeflag: tar.TypeReg, Mode: 0o644}, "outside"},
		{"device", tar.Header{Name: "dev/null", Typeflag: tar.TypeChar}, "unexpected file type"},
		{"fifo", tar.Header{Name: "run/pipe", Typeflag: tar.TypeFifo}, "unexpected file type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := extractAPK(makeAPK(t, []tar.Header{tt.hdr}, nil), t.TempDir())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want one containing %q", err, tt.want)
			}
		})
	}
}

func TestOverlay(t *testing.T) {
	pkgTree, dest := t.TempDir(), t.TempDir()
	write := func(root, rel, body string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(pkgTree, ".PKGINFO", "meta")
	write(pkgTree, "etc/new.conf", "new")
	write(pkgTree, "etc/shared.conf", "from package")
	write(pkgTree, "usr/share/emacs/30.2/lisp/a.el.gz", "pruned")
	write(pkgTree, "usr/share/emacs/30.2/etc/images/x.png", "pruned")
	write(pkgTree, "usr/share/emacs/30.2/etc/keep", "kept")
	if err := os.Symlink("new.conf", filepath.Join(pkgTree, "etc", "link.conf")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../usr", filepath.Join(pkgTree, "etc", "dirlink")); err != nil {
		t.Fatal(err)
	}
	write(dest, "etc/shared.conf", "from image")

	p, err := newPruner([]string{"*.el.gz", "usr/share/emacs/*/etc/images"})
	if err != nil {
		t.Fatal(err)
	}
	added, err := overlay(pkgTree, dest, p)
	if err != nil {
		t.Fatal(err)
	}
	// new.conf, link.conf, dirlink and keep; shared.conf already existed.
	if added != 4 {
		t.Errorf("added = %d, want 4", added)
	}
	read := func(rel string) string {
		b, _ := os.ReadFile(filepath.Join(dest, rel))
		return string(b)
	}
	if got := read("etc/shared.conf"); got != "from image" {
		t.Errorf("shared.conf = %q; the image's file must win", got)
	}
	if got := read("etc/new.conf"); got != "new" {
		t.Errorf("new.conf = %q", got)
	}
	if got := read("usr/share/emacs/30.2/etc/keep"); got != "kept" {
		t.Errorf("keep = %q", got)
	}
	for _, rel := range []string{".PKGINFO", "usr/share/emacs/30.2/lisp/a.el.gz", "usr/share/emacs/30.2/etc/images"} {
		if _, err := os.Lstat(filepath.Join(dest, rel)); err == nil {
			t.Errorf("%s should not have been copied", rel)
		}
	}
	for rel, want := range map[string]string{"etc/link.conf": "new.conf", "etc/dirlink": "../usr"} {
		if got, err := os.Readlink(filepath.Join(dest, rel)); err != nil || got != want {
			t.Errorf("readlink %s = %q, %v; want %q", rel, got, err, want)
		}
	}
}

// tarMember is one gzip member holding a tar of files, as apk writes them.
func tarMember(t *testing.T, files ...[2]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, f := range files {
		tw.WriteHeader(&tar.Header{Name: f[0], Mode: 0o644, Size: int64(len(f[1]))})
		tw.Write([]byte(f[1]))
	}
	tw.Close()
	return gz(t, buf.Bytes())
}

// signedIndex is an APKINDEX.tar.gz signed with key, as Alpine's are.
func signedIndex(t *testing.T, key *rsa.PrivateKey, body string) []byte {
	t.Helper()
	index := tarMember(t, [2]string{"DESCRIPTION", "d"}, [2]string{"APKINDEX", body})
	sum := sha256.Sum256(index)
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return append(tarMember(t, [2]string{".SIGN.RSA256.test.rsa.pub", string(sig)}), index...)
}

func testKey(t *testing.T) (*rsa.PrivateKey, map[string]*rsa.PublicKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	return key, map[string]*rsa.PublicKey{"test.rsa.pub": &key.PublicKey}
}

func TestLoadIndexes(t *testing.T) {
	key, keys := testKey(t)
	main := signedIndex(t, key, "P:a\nV:1\nC:Q1abc=\nD:b\n\nP:shared\nV:1\n")
	community := signedIndex(t, key, "P:b\nV:2\n\nP:shared\nV:2\n")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v3.24/main/aarch64/APKINDEX.tar.gz":
			w.Write(main)
		case "/v3.24/community/aarch64/APKINDEX.tar.gz":
			w.Write(community)
		case "/v3.25/main/aarch64/APKINDEX.tar.gz":
			ms, _ := members(main)
			tampered := append(bytes.Clone(ms[0]), tarMember(t, [2]string{"APKINDEX", "P:evil\nV:1\n"})...)
			w.Write(tampered)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	pkgs, _, err := loadIndexes(srv.URL, "v3.24", keys)
	if err != nil {
		t.Fatal(err)
	}
	if pkgs["a"].repo != "main" || pkgs["b"].repo != "community" || pkgs["a"].checksum != "Q1abc=" {
		t.Errorf("a=%+v b=%+v", pkgs["a"], pkgs["b"])
	}
	if s := pkgs["shared"]; s.repo != "community" || s.ver != "2" {
		t.Errorf("shared = %+v; community must replace main", s)
	}
	if _, _, err := loadIndexes(srv.URL, "v9.99", keys); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("missing release error = %v", err)
	}
	if _, _, err := loadIndexes(srv.URL, "v3.25", keys); err == nil || !strings.Contains(err.Error(), "signature") {
		t.Errorf("tampered index error = %v", err)
	}
	other, _ := testKey(t)
	if _, _, err := loadIndexes(srv.URL, "v3.24", map[string]*rsa.PublicKey{"test.rsa.pub": &other.PublicKey}); err == nil {
		t.Error("an index signed by another key was accepted")
	}
}

func TestVerifyAPK(t *testing.T) {
	data := tarMember(t, [2]string{"usr/bin/hello", "hi"})
	ds := sha256.Sum256(data)
	control := tarMember(t, [2]string{".PKGINFO", "pkgname = hello\ndatahash = " + hex.EncodeToString(ds[:]) + "\n"})
	cs := sha1.Sum(control)
	checksum := "Q1" + base64.StdEncoding.EncodeToString(cs[:])
	sig := tarMember(t, [2]string{".SIGN.RSA.x", "s"})
	apk := append(append(bytes.Clone(sig), control...), data...)
	if err := verifyAPK(apk, checksum); err != nil {
		t.Fatal(err)
	}
	badData := append(append(bytes.Clone(sig), control...), tarMember(t, [2]string{"usr/bin/hello", "evil"})...)
	if err := verifyAPK(badData, checksum); err == nil || !strings.Contains(err.Error(), "datahash") {
		t.Errorf("tampered data: %v", err)
	}
	if err := verifyAPK(apk, "Q1"+base64.StdEncoding.EncodeToString(make([]byte, 20))); err == nil {
		t.Error("a wrong index checksum was accepted")
	}
	if err := verifyAPK(apk, ""); err == nil {
		t.Error("a missing index checksum was accepted")
	}
}

func TestKwdistroHeader(t *testing.T) {
	base := make([]byte, headerSize+10)
	copy(base, "KWDISTRO")
	copy(base[32:], "alpine")
	copy(base[64:], "alpine")

	h, err := kwdistroHeader(base, 33_000_000, "emacs-nox")
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != headerSize || string(h[:8]) != "KWDISTRO" {
		t.Fatalf("header = %q", h)
	}
	if v, n := binary.LittleEndian.Uint32(h[8:]), binary.LittleEndian.Uint32(h[12:]); v != 1 || n != headerSize {
		t.Errorf("version, size = %d, %d", v, n)
	}
	if got := binary.LittleEndian.Uint64(h[16:]); got != 33_000_000 {
		t.Errorf("image size = %d", got)
	}
	if got := binary.LittleEndian.Uint64(h[24:]); got != prefetch {
		t.Errorf("prefetch = %d, want %d", got, prefetch)
	}
	if got := strings.TrimRight(string(h[32:64]), "\x00"); got != "alpine" {
		t.Errorf("distro id = %q", got)
	}
	if got := strings.TrimRight(string(h[64:96]), "\x00"); got != "alpine+emacs-nox" {
		t.Errorf("image name = %q", got)
	}

	small, _ := kwdistroHeader(base, 1000, "x")
	if got := binary.LittleEndian.Uint64(small[24:]); got != 1000 {
		t.Errorf("prefetch of a small image = %d, want 1000", got)
	}
	if _, err := kwdistroHeader(base[:10], 1, "x"); err == nil {
		t.Error("a short base image must be an error")
	}
	long, _ := kwdistroHeader(base, 1, strings.Repeat("p", 100))
	if got := len(strings.TrimRight(string(long[64:]), "\x00")); got != 63 {
		t.Errorf("name length = %d, want 63", got)
	}
}

// fakeFsck writes a stand-in fsck.erofs whose --help prints help.
func fakeFsck(t *testing.T, help string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fsck.erofs")
	script := "#!/bin/sh\nif [ \"$1\" = --help ]; then cat <<'EOF'\n" + help + "\nEOF\nfi\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Skipf("cannot write a helper script: %v", err)
	}
	return p
}

func TestExtractArgs(t *testing.T) {
	tests := []struct {
		name, help string
		wantPath   bool
	}{
		{"erofs-utils 1.9 has --path", " --extract[=X]\n --path=X   check or extract from the target inode of path X", true},
		{"erofs-utils 1.8 does not", " --extract[=X]   check if all files are well encoded\n --nid=#", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsck := fakeFsck(t, tt.help)
			got := erofsTools{fsck: fsck}.extractArgs("/tree", "/img.erofs")
			want := []string{fsck, "--extract=/tree", "--overwrite"}
			if tt.wantPath {
				want = append(want, "--path=/")
			}
			want = append(want, "/img.erofs")
			if !slices.Equal(got, want) {
				t.Errorf("args = %q, want %q", got, want)
			}
		})
	}
}
