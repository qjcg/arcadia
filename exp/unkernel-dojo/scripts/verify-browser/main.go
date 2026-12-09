// Command verify-browser drives the dojo's desktop in headless Chrome: it
// opens the page, checks that it is cross-origin isolated, that unkernel's
// desktop rendered with the Dojo folder in its launcher, that the guest
// booted and the kata's tools are on PATH, then switches to every kata the
// way the launcher does (a reload with ?kata=), and ends by loading the bare
// URL, which must reopen the last kata.
//
// usage: go run ./scripts/verify-browser [-shots DIR] [-static DIR [-prefix /p/]]
//
// By default it serves the dojo in-process, the same as go run ./server.
// With -static it serves that folder (scripts/export's output) as plain
// files under -prefix, without the isolation headers, the way GitHub Pages
// does, so scripts/coi.js has to do its job. CHROME overrides the browser.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/headless"
	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/wisp"
)

// allowPrivate lifts the Wisp proxy's private-address deny list.
var allowPrivate bool

func main() {
	log.SetFlags(0)
	shots := flag.String("shots", "", "save a screenshot after each boot into `dir`")
	flag.BoolVar(&allowPrivate, "allow-private", os.Getenv("WISP_ALLOW_PRIVATE") == "1", "let the Wisp proxy dial private addresses")
	static := flag.String("static", "", "serve this exported `dir` as plain files instead of the dojo server")
	prefix := flag.String("prefix", "/arcadia/unkernel-dojo/", "the path -static serves under")
	flag.Parse()
	if err := run(*shots, *static, *prefix); err != nil {
		log.Fatal(err)
	}
}

type result struct {
	URL                 string   `json:"url"`
	Kata                string   `json:"kata"`
	CrossOriginIsolated bool     `json:"crossOriginIsolated"`
	Desktop             string   `json:"desktop"`
	Windows             int      `json:"windows"`
	Distro              string   `json:"distro"`
	Which               []string `json:"which"`
	Errors              string   `json:"errors"`
	Apps                []string `json:"apps"`
}

const inspect = `(async () => {
	const kata = window.DOJO?.kata;
	const text = (v) => v == null ? "" : typeof v === "string" ? v : new TextDecoder().decode(v);
	const which = kata && KW.vm
		? await KW.vm.exec("sh", ["-lc", kata.tools.map((t) => "command -v " + t).join("; ")], { user: "root" })
		: null;
	return {
		url: location.pathname + location.search,
		kata: kata?.name ?? "",
		crossOriginIsolated,
		desktop: document.documentElement.dataset.desktop ?? "",
		windows: KW.wm?.list?.().length ?? 0,
		distro: KW.config?.guest ?? "",
		which: which ? text(which.stdout).trim().split("\n") : [],
		errors: (KW.errors ?? []).filter((e) => e.fatal).map((e) => e.message).join("; "),
		apps: window.DOJO?.apps ?? [],
	};
})()`

func waitForBoot(page *headless.Page) (result, error) {
	var r result
	state, status, fatal, err := page.WaitBoot(5 * time.Minute)
	if err != nil {
		return r, err
	}
	if state != "ready" {
		return r, fmt.Errorf("boot: %s %s", status, fatal)
	}
	ctx, cancel := context.WithTimeout(page.Ctx, 2*time.Minute)
	defer cancel()
	err = page.Eval(ctx, inspect, &r)
	return r, err
}

// reload runs js (which navigates) and waits for the new page to load.
func reload(page *headless.Page, js string) error {
	if err := page.Eval(page.Ctx, `window.__old = true; `+js, nil); err != nil {
		return err
	}
	return page.WaitFor(`!window.__old && document.readyState === "complete"`, 2*time.Minute, 200*time.Millisecond)
}

// serveStatic serves dir under prefix as plain files, as a static host
// does: no isolation headers.
func serveStatic(dir, prefix string) (string, func(), error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	mux := http.NewServeMux()
	mux.Handle(prefix, http.StripPrefix(strings.TrimSuffix(prefix, "/"), http.FileServer(http.Dir(dir))))
	srv := dojo.HTTPServer(mux)
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String() + prefix, func() { _ = srv.Close() }, nil
}

func run(shots, static, prefix string) error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	names, err := paths.ListKatas()
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return fmt.Errorf("no katas in %s", paths.Katas)
	}
	if shots != "" {
		if err := os.MkdirAll(shots, 0o755); err != nil {
			return err
		}
	}
	var base string
	var stop func()
	if static != "" {
		base, stop, err = serveStatic(static, prefix)
	} else {
		srv := &dojo.Server{Paths: paths, Wisp: &wisp.Handler{AllowPrivate: allowPrivate}}
		base, stop, err = srv.Start("127.0.0.1:0")
	}
	if err != nil {
		return err
	}
	defer stop()
	fmt.Printf("serving %s\n", base)
	browser, err := headless.Launch(context.Background())
	if err != nil {
		return err
	}
	defer browser.Close()
	page, err := browser.NewPage(1440, 900)
	if err != nil {
		return err
	}
	defer page.Close()

	failed := false
	report := func(r result, want string) {
		ok := r.CrossOriginIsolated && r.Kata == want && r.Desktop != "" && len(r.Which) > 0 && r.Errors == ""
		for _, w := range r.Which {
			ok = ok && strings.HasPrefix(w, dojo.MountPoint+"/")
		}
		// The Dojo launcher folder: every kata, and the kernel source.
		for _, name := range names {
			ok = ok && slices.ContainsFunc(r.Apps, func(a string) bool { return strings.TrimSuffix(a, " (running)") == name })
		}
		ok = ok && slices.ContainsFunc(r.Apps, func(a string) bool { return strings.HasPrefix(a, "Kernel source: v") })
		label := "BROWSER_OK"
		if !ok {
			failed = true
			label = "BROWSER_FAIL"
		}
		b, _ := json.Marshal(r)
		fmt.Printf("%s %s\n", label, b)
	}
	shot := func(name string) error {
		if shots == "" {
			return nil
		}
		file := filepath.Join(shots, name+".png")
		fmt.Printf("screenshot %s\n", file)
		return page.Screenshot(file)
	}

	err = func() error {
		if err := page.Navigate(base); err != nil {
			return err
		}
		first, err := waitForBoot(page)
		if err != nil {
			return err
		}
		report(first, names[0])
		if err := shot("desktop-" + first.Kata); err != nil {
			return err
		}
		for _, name := range names[1:] {
			arg, _ := json.Marshal(name)
			if err := reload(page, fmt.Sprintf(`DOJO.switchTo(%s)`, arg)); err != nil {
				return err
			}
			r, err := waitForBoot(page)
			if err != nil {
				return err
			}
			report(r, name)
			if err := shot("desktop-" + name); err != nil {
				return err
			}
		}
		// The bare URL reopens the last kata picked.
		if err := reload(page, fmt.Sprintf(`location.assign(%q)`, base)); err != nil {
			return err
		}
		last, err := waitForBoot(page)
		if err != nil {
			return err
		}
		want := names[len(names)-1]
		fmt.Printf("bare URL: %s (expected %s)\n", last.Kata, want)
		report(last, want)
		return nil
	}()
	if errs := page.Errors(); len(errs) > 0 {
		fmt.Printf("page errors:\n%s\n", strings.Join(errs, "\n"))
	}
	if err != nil {
		return err
	}
	if failed {
		return errors.New("some katas failed in the browser")
	}
	return nil
}
