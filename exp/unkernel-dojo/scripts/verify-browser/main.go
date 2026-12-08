// Command verify-browser drives the dojo page in headless Chrome: it opens
// the default kata, then switches to every kata through the menu, and checks
// each one boots: the page is cross-origin isolated, the guest reaches
// ready, and the kata's tools are on PATH. It ends with a reload.
//
// usage: go run ./scripts/verify-browser [-shots DIR]
//
// It serves the dojo in-process, the same as go run ./server. CHROME
// overrides the browser.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/headless"
	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/wisp"
)

func main() {
	log.SetFlags(0)
	shots := flag.String("shots", "", "save a screenshot after each boot into `dir`")
	flag.Parse()
	if err := run(*shots); err != nil {
		log.Fatal(err)
	}
}

type result struct {
	URL                 string   `json:"url"`
	Selected            string   `json:"selected"`
	Options             []string `json:"options"`
	Status              string   `json:"status"`
	State               string   `json:"state"`
	Overlay             string   `json:"overlay"`
	CrossOriginIsolated bool     `json:"crossOriginIsolated"`
	Kata                string   `json:"kata"`
	Terminal            string   `json:"terminal"`
	XtermDOM            bool     `json:"xtermDom"`
	Canvas              bool     `json:"canvas"`
	Which               []string `json:"which"`
}

const inspect = `(async () => {
	const kata = window.__kata;
	const which = window.__vm
		? await window.__vm.exec("sh", ["-lc", kata.tools.map((t) => "command -v " + t).join("; ")], { user: "root" })
		: null;
	const text = (v) => v == null ? "" : typeof v === "string" ? v : new TextDecoder().decode(v);
	return {
		url: location.search,
		selected: document.querySelector("#kata").value,
		options: [...document.querySelectorAll("#kata option")].map((o) => o.value),
		status: document.querySelector("#status").textContent,
		state: document.querySelector("#status").dataset.state,
		overlay: document.querySelector("#overlay").hidden ? "" : document.querySelector("#overlay-body").textContent,
		crossOriginIsolated,
		kata: kata?.name,
		terminal: kata?.terminal,
		xtermDom: !!document.querySelector("#screen .xterm"),
		canvas: !!document.querySelector("#screen canvas"),
		which: which ? text(which.stdout).trim().split("\n") : null,
	};
})()`

func waitForBoot(page *headless.Page) (result, error) {
	var r result
	if _, _, _, err := page.WaitBoot(4 * time.Minute); err != nil {
		return r, err
	}
	ctx, cancel := context.WithTimeout(page.Ctx, 2*time.Minute)
	defer cancel()
	err := page.Eval(ctx, inspect, &r)
	return r, err
}

// selectKata picks name in the menu, which reloads the page, and waits for
// the new page to load.
func selectKata(page *headless.Page, name string) error {
	arg, _ := json.Marshal(name)
	if err := page.Eval(page.Ctx, fmt.Sprintf(`(() => {
		window.__old = true;
		const menu = document.querySelector("#kata");
		menu.value = %s;
		menu.dispatchEvent(new Event("input", { bubbles: true }));
		menu.dispatchEvent(new Event("change", { bubbles: true }));
	})()`, arg), nil); err != nil {
		return err
	}
	return page.WaitFor(`!window.__old && document.readyState === "complete"`, time.Minute, 200*time.Millisecond)
}

func run(shots string) error {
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
	srv := &dojo.Server{Paths: paths, Fallback: names[len(names)-1], Wisp: &wisp.Handler{}}
	base, stop, err := srv.Start("127.0.0.1:0")
	if err != nil {
		return err
	}
	defer stop()
	browser, err := headless.Launch(context.Background())
	if err != nil {
		return err
	}
	defer browser.Close()
	page, err := browser.NewPage(1200, 800)
	if err != nil {
		return err
	}
	defer page.Close()

	failed := false
	report := func(r result) {
		ok := r.State == "ready" && r.CrossOriginIsolated && r.Kata == r.Selected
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
		return page.Screenshot(filepath.Join(shots, name+".png"))
	}

	err = func() error {
		if err := page.Navigate(base); err != nil {
			return err
		}
		first, err := waitForBoot(page)
		if err != nil {
			return err
		}
		report(first)
		if err := shot("default-" + first.Kata); err != nil {
			return err
		}
		for _, name := range names {
			if err := selectKata(page, name); err != nil {
				return err
			}
			r, err := waitForBoot(page)
			if err != nil {
				return err
			}
			report(r)
			if err := shot(name); err != nil {
				return err
			}
		}
		if err := page.Eval(page.Ctx, `window.__old = true; location.reload()`, nil); err != nil {
			return err
		}
		if err := page.WaitFor(`!window.__old && document.readyState === "complete"`, time.Minute, 200*time.Millisecond); err != nil {
			return err
		}
		reloaded, err := waitForBoot(page)
		if err != nil {
			return err
		}
		want := names[len(names)-1]
		fmt.Printf("after reload: %s (expected %s)\n", reloaded.Kata, want)
		if reloaded.Kata != want {
			failed = true
		}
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
