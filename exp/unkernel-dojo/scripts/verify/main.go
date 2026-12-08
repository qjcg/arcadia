// Command verify boots each kata's guest in headless Chrome and checks it:
// its tools are on PATH and run, its extra checks pass, and, when networking
// is on, a wget goes out through the Wisp proxy (or, when it is off, fails).
//
// usage: go run ./scripts/verify [-shots DIR] [kata ...]   (default: all katas)
//
// It serves the dojo in-process (the same server and Wisp proxy as
// go run ./server), opens each kata in its own tab, waits for the page's own
// boot checks, then runs commands in the guest through the page's unkernel
// VM. NET_URL overrides the URL fetched; CHROME overrides the browser. With
// -shots, it types the kata's first `try` hint into the terminal and saves a
// screenshot per kata. Run `go run ./scripts/stage` first.
package main

import (
	"cmp"
	"context"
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
	shots := flag.String("shots", "", "save a screenshot of each booted kata into `dir`")
	flag.Parse()
	if err := run(flag.Args(), *shots); err != nil {
		log.Fatal(err)
	}
}

func run(names []string, shots string) error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	katas, err := paths.LoadKatas(names)
	if err != nil {
		return err
	}
	if shots != "" {
		if err := os.MkdirAll(shots, 0o755); err != nil {
			return err
		}
	}
	srv := &dojo.Server{Paths: paths, Fallback: katas[0].Name, Wisp: &wisp.Handler{}}
	base, stop, err := srv.Start("127.0.0.1:0")
	if err != nil {
		return err
	}
	defer stop()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	browser, err := headless.Launch(ctx)
	if err != nil {
		return err
	}
	defer browser.Close()

	failed := false
	for _, kata := range katas {
		if err := verify(browser, base, paths, kata, shots); err != nil {
			failed = true
			fmt.Printf("VERIFY_FAIL %s: %v\n", kata.Name, err)
		}
	}
	if failed {
		return errors.New("some katas failed")
	}
	return nil
}

func verify(browser *headless.Browser, base string, paths dojo.Paths, kata *dojo.Kata, shots string) error {
	network := "off"
	if kata.Network {
		network = "on"
	}
	fmt.Printf("\n=== %s (%s; terminal %s; network %s)\n", kata.Name, strings.Join(kata.Tools, ", "), kata.Terminal, network)
	if _, err := os.Stat(filepath.Join(paths.Staging, "distros", kata.Image())); err != nil {
		return fmt.Errorf("%s missing; run go run ./scripts/stage", kata.Image())
	}
	page, err := browser.NewPage(1200, 800)
	if err != nil {
		return err
	}
	defer page.Close()
	defer func() {
		if errs := page.Errors(); len(errs) > 0 {
			fmt.Printf("page errors:\n%s\n", strings.Join(errs, "\n"))
		}
	}()

	started := time.Now()
	if err := page.Navigate(base + "?kata=" + kata.Name); err != nil {
		return err
	}
	state, status, overlay, err := page.WaitBoot(4 * time.Minute)
	if err != nil {
		return fmt.Errorf("boot: %w", err)
	}
	if state != "ready" {
		return fmt.Errorf("boot: %s: %s", status, overlay)
	}
	fmt.Printf("booted in %d ms: %s\n", time.Since(started).Milliseconds(), status)

	sh := func(script string) (string, error) {
		r, err := page.Sh(script, 2*time.Minute)
		if err != nil {
			return "", err
		}
		out := r.Output()
		first, _, _ := strings.Cut(strings.TrimSpace(script), "\n")
		fmt.Printf("$ %s  (exit %d)\n%s\n", first, r.ExitCode, strings.TrimRight(out, " \n"))
		if r.ExitCode != 0 {
			return out, fmt.Errorf("%s exited %d", first, r.ExitCode)
		}
		return out, nil
	}
	expect := func(label, text, needle string) error {
		if !strings.Contains(text, needle) {
			return fmt.Errorf("%s: expected %q in %q", label, needle, text)
		}
		return nil
	}

	var which []string
	for _, t := range kata.Tools {
		which = append(which, "command -v "+t)
	}
	out, err := sh(strings.Join(which, "; "))
	if err != nil {
		return err
	}
	for _, t := range kata.Tools {
		if err := expect("command -v", out, dojo.MountPoint+"/"+t); err != nil {
			return err
		}
	}
	for _, t := range kata.Tools {
		if _, err := sh(t + " " + strings.Join(dojo.Tools[t].VersionArgs, " ")); err != nil {
			return err
		}
	}
	for _, c := range kata.Checks {
		out, err := sh(c.Run)
		if err != nil {
			return err
		}
		if err := expect(c.Run, out, c.Expect); err != nil {
			return err
		}
	}
	if kata.Network {
		url := cmp.Or(os.Getenv("NET_URL"), "https://example.com/")
		out, err := sh(fmt.Sprintf(`NET_URL=%s
			if command -v udhcpc >/dev/null; then udhcpc -i eth0 -n -q -t 5 -T 1 >/tmp/dhcp.log 2>&1 || true; fi
			wget -q -O /tmp/example.html "$NET_URL" && grep -o 'Example Domain' /tmp/example.html
		`, url))
		if err != nil {
			return err
		}
		if err := expect("network", out, "Example Domain"); err != nil {
			return err
		}
	} else {
		// No net device: a fetch must fail rather than hang.
		r, err := page.Sh("wget -q -T 3 -O /dev/null https://example.com/", time.Minute)
		if err != nil {
			return fmt.Errorf("offline wget: %w", err)
		}
		if r.ExitCode == 0 {
			return errors.New("network is off but wget succeeded")
		}
		fmt.Println("offline wget failed as expected")
	}

	if shots != "" {
		if len(kata.Try) > 0 {
			cmd, _ := dojo.Marshal(kata.Try[0] + "\r")
			if err := page.Eval(page.Ctx, fmt.Sprintf(`window.__vm.write(%s)`, cmd), nil); err != nil {
				return err
			}
			time.Sleep(5 * time.Second)
		}
		file := filepath.Join(shots, kata.Name+".png")
		if err := page.Screenshot(file); err != nil {
			return err
		}
		fmt.Printf("screenshot %s\n", file)
	}
	fmt.Printf("VERIFY_OK %s\n", kata.Name)
	return nil
}
