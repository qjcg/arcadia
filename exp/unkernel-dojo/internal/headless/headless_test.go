package headless

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPageErrorsAndEval(t *testing.T) {
	if _, err := FindChrome(); err != nil {
		t.Skip(err)
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`<html><body><p id="status" data-state="ready">Ready</p>
<div id="overlay" hidden><p id="overlay-body"></p></div>
<script>console.error("boom"); fetch("/missing"); window.answer = 42;</script></body></html>`))
	}))
	defer ts.Close()
	b, err := Launch(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	p, err := b.NewPage(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.Navigate(ts.URL + "/"); err != nil {
		t.Fatal(err)
	}
	state, status, overlay, err := p.WaitBoot(10 * time.Second)
	if err != nil || state != "ready" || status != "Ready" || overlay != "" {
		t.Fatalf("WaitBoot = %q %q %q %v", state, status, overlay, err)
	}
	var n int
	if err := p.Eval(p.Ctx, `Promise.resolve(window.answer)`, &n); err != nil || n != 42 {
		t.Fatalf("Eval = %d, %v", n, err)
	}
	if err := p.WaitFor(`true`, time.Second, 10*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	errs := strings.Join(p.Errors(), "\n")
	if !strings.Contains(errs, "console: boom") || !strings.Contains(errs, "HTTP 404 "+ts.URL+"/missing") {
		t.Fatalf("Errors() = %q", errs)
	}
}
