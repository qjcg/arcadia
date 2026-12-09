// Package headless drives the dojo page in headless Chrome through the
// DevTools protocol (chromedp), for the verify commands.
package headless

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// FindChrome returns $CHROME, or the first Chrome or Chromium in the usual
// install paths.
func FindChrome() (string, error) {
	for _, p := range []string{
		os.Getenv("CHROME"),
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", errors.New("no Chrome found; set CHROME")
}

// Browser is a headless Chrome.
type Browser struct {
	ctx    context.Context
	cancel context.CancelFunc
}

// Launch starts headless Chrome. Cancel ctx, or call Close, to stop it.
func Launch(ctx context.Context) (*Browser, error) {
	chrome, err := FindChrome()
	if err != nil {
		return nil, err
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chrome),
		chromedp.NoSandbox,
		chromedp.Flag("enable-features", "WebAssemblyExperimentalJSPI"),
		chromedp.Flag("js-flags", "--experimental-wasm-jspi"),
	)
	actx, acancel := chromedp.NewExecAllocator(ctx, opts...)
	bctx, bcancel := chromedp.NewContext(actx)
	if err := chromedp.Do(bctx); err != nil {
		bcancel()
		acancel()
		return nil, fmt.Errorf("start %s: %w", chrome, err)
	}
	return &Browser{ctx: bctx, cancel: func() { bcancel(); acancel() }}, nil
}

// Close stops Chrome.
func (b *Browser) Close() { b.cancel() }

// Page is one tab. It records page errors, failed responses and console
// errors, the way the old puppeteer checks did.
type Page struct {
	Ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
	errs   []string
}

// NewPage opens a tab with a width x height viewport.
func (b *Browser) NewPage(width, height int64) (*Page, error) {
	p := &Page{}
	ctx, cancel := chromedp.NewContext(b.ctx, chromedp.WithListener(p.listen))
	p.Ctx, p.cancel = ctx, cancel
	enable := chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, network.Enable, network.EnableParams{})
		return err
	})
	if err := chromedp.Do(ctx, enable, chromedp.EmulateViewport(width, height)); err != nil {
		cancel()
		return nil, err
	}
	return p, nil
}

// listen records page errors, failed responses and console errors.
func (p *Page) listen(ev any) {
	switch ev := ev.(type) {
	case *runtime.EventExceptionThrown:
		msg := ev.ExceptionDetails.Text
		if ev.ExceptionDetails.Exception != nil && ev.ExceptionDetails.Exception.Description != "" {
			msg = ev.ExceptionDetails.Exception.Description
		}
		p.record("pageerror: " + msg)
	case *network.EventResponseReceived:
		if ev.Response.Status >= 400 {
			p.record(fmt.Sprintf("HTTP %d %s", ev.Response.Status, ev.Response.URL))
		}
	case *runtime.EventConsoleAPICalled:
		if ev.Type == runtime.ConsoleAPICalledTypeError {
			var parts []string
			for _, a := range ev.Args {
				if a.Value != nil {
					var s string
					if json.Unmarshal(a.Value, &s) == nil {
						parts = append(parts, s)
						continue
					}
					parts = append(parts, string(a.Value))
				} else {
					parts = append(parts, a.Description)
				}
			}
			p.record("console: " + strings.Join(parts, " "))
		}
	}
}

func (p *Page) record(s string) {
	p.mu.Lock()
	p.errs = append(p.errs, s)
	p.mu.Unlock()
}

// Errors returns what the page logged as errors so far.
func (p *Page) Errors() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.errs...)
}

// Close closes the tab.
func (p *Page) Close() { p.cancel() }

// Eval evaluates a JavaScript expression, awaiting it if it is a promise,
// and decodes its JSON value into out (which may be nil).
func (p *Page) Eval(ctx context.Context, expr string, out any) error {
	raw, err := chromedp.Run(ctx, chromedp.Evaluate[json.RawMessage](expr, chromedp.EvalAwaitPromise))
	if errors.Is(err, chromedp.ErrJSUndefined) || errors.Is(err, chromedp.ErrJSNull) {
		return nil
	}
	if err != nil {
		return err
	}
	if out == nil || len(raw) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// Navigate loads url and waits for its load event.
func (p *Page) Navigate(url string) error {
	return chromedp.Do(p.Ctx, chromedp.Navigate(url))
}

// Screenshot captures the viewport as PNG into file.
func (p *Page) Screenshot(file string) error {
	buf, err := chromedp.Run(p.Ctx, chromedp.CaptureScreenshot())
	if err != nil {
		return err
	}
	return os.WriteFile(file, buf, 0o644)
}

// WaitFor polls the boolean expression every interval until it is true.
func (p *Page) WaitFor(expr string, timeout, interval time.Duration) error {
	ctx, cancel := context.WithTimeout(p.Ctx, timeout)
	defer cancel()
	for {
		var ok bool
		if err := p.Eval(ctx, expr, &ok); err == nil && ok {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for %s: %w", expr, ctx.Err())
		case <-time.After(interval):
		}
	}
}

// WaitBoot waits until the desktop has booted the guest and the dojo has
// mounted the kata's tools (web/dojo.ts sets window.__dojoState), or the
// page reports a fatal error (KW.errors), and returns "ready" or "error",
// plus the dojo's state and the page's fatal errors.
func (p *Page) WaitBoot(timeout time.Duration) (state, status, errs string, err error) {
	const fatal = `(globalThis.KW?.errors ?? []).filter((e) => e.fatal)`
	if err := p.WaitFor(`window.__dojoState === "ready" || String(window.__dojoState ?? "").startsWith("error") || `+fatal+`.length > 0`, timeout, 500*time.Millisecond); err != nil {
		return "", "", "", err
	}
	var r struct{ State, Status, Errors string }
	err = p.Eval(p.Ctx, `({
		state: window.__dojoState === "ready" ? "ready" : "error",
		status: String(window.__dojoState ?? ""),
		errors: `+fatal+`.map((e) => (e.title || e.kind) + ": " + e.message).join("\n"),
	})`, &r)
	return r.State, r.Status, r.Errors, err
}

// Screen returns the console terminal's text (KW.screenText()).
func (p *Page) Screen() (string, error) {
	var s string
	err := p.Eval(p.Ctx, `globalThis.KW?.screenText ? KW.screenText() : ""`, &s)
	return s, err
}

// Result is a command's outcome in the guest.
type Result struct {
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	ExitCode int    `json:"exitCode"`
}

// Output is stdout followed by stderr.
func (r Result) Output() string { return r.Stdout + r.Stderr }

// Sh runs `sh -lc script` as root in the booted guest (KW.vm, the page's
// unkernel VM).
func (p *Page) Sh(script string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(p.Ctx, timeout)
	defer cancel()
	arg, _ := json.Marshal(script)
	var r Result
	err := p.Eval(ctx, fmt.Sprintf(`(async () => {
		const text = (v) => v == null ? "" : typeof v === "string" ? v : new TextDecoder().decode(v);
		const r = await KW.vm.exec("sh", ["-lc", %s], { user: "root" });
		return { stdout: text(r.stdout), stderr: text(r.stderr), exitCode: r.exitCode };
	})()`, arg), &r)
	if errors.Is(err, context.DeadlineExceeded) {
		err = fmt.Errorf("%s timed out after %s", script, timeout)
	}
	return r, err
}
