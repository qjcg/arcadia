package dojo

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpstream(t *testing.T) {
	const tag = "v1.2.3-261208-e33fa0c"
	commit := "e33fa0c" + strings.Repeat("1", 33)
	sum := strings.Repeat("b", 64)
	page := `{"tag":"` + tag + `","linux":"7.3","kernel":{"file":"up.wasm","size":1,"sha256":"` + sum + `"},"distros":[{"name":"alpine","file":"alpine.erofs","size":1,"sha256":"` + sum + `"}]}`
	src := "source tarball"
	var auth string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/repos/o/r/releases/latest":
			auth = r.Header.Get("Authorization")
			w.Write([]byte(`{"tag_name":"` + tag + `","draft":false}`))
		case "/api/repos/o/r/commits/" + tag:
			if r.Header.Get("Accept") != "application/vnd.github.sha" {
				http.Error(w, "accept", 400)
				return
			}
			w.Write([]byte(commit))
		case "/web/o/r/releases/download/" + tag + "/page.json":
			w.Write([]byte(page))
		case "/codeload/o/r/tar.gz/" + commit:
			w.Write([]byte(src))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	up := Upstream{API: ts.URL + "/api", Web: ts.URL + "/web", Codeload: ts.URL + "/codeload", Token: "tok"}
	ctx := context.Background()
	got, err := up.Latest(ctx, "o/r")
	if err != nil || got != tag || auth != "Bearer tok" {
		t.Fatalf("Latest = %q, %v (auth %q)", got, err, auth)
	}
	pin, m, err := up.PinFor(ctx, "o/r", tag)
	if err != nil {
		t.Fatal(err)
	}
	hash := func(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
	want := Pin{Repo: "o/r", Tag: tag, Commit: commit, SourceSHA256: hash(src), PageSHA256: hash(page)}
	if pin != want || m.Linux != "7.3" {
		t.Errorf("PinFor = %+v, want %+v", pin, want)
	}
	commit = strings.Repeat("2", 40)
	if _, _, err := up.PinFor(ctx, "o/r", tag); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Errorf("a tag naming another commit: %v", err)
	}
}
