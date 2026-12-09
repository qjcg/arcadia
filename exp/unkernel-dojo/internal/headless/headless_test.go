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
		_, _ = w.Write([]byte(`<html><body><script>
console.error("boom"); fetch("/missing"); window.answer = 42;
window.KW = { errors: [], screenText: () => "~ ⇒ " };
setTimeout(() => { window.__dojoState = "ready"; }, 100);
</script></body></html>`))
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
	state, status, errs, err := p.WaitBoot(10 * time.Second)
	if err != nil || state != "ready" || status != "ready" || errs != "" {
		t.Fatalf("WaitBoot = %q %q %q %v", state, status, errs, err)
	}
	if s, err := p.Screen(); err != nil || s != "~ ⇒ " {
		t.Fatalf("Screen() = %q, %v", s, err)
	}
	var n int
	if err := p.Eval(p.Ctx, `Promise.resolve(window.answer)`, &n); err != nil || n != 42 {
		t.Fatalf("Eval = %d, %v", n, err)
	}
	if err := p.WaitFor(`true`, time.Second, 10*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	logged := strings.Join(p.Errors(), "\n")
	if !strings.Contains(logged, "console: boom") || !strings.Contains(logged, "HTTP 404 "+ts.URL+"/missing") {
		t.Fatalf("Errors() = %q", logged)
	}
}
