// Command server serves the dojo: one page with a menu that boots any kata.
//
//	go run ./server [default-kata]     e.g. 03-emacs, 03, or emacs
//
// The optional argument (or $KATA) only picks which kata the menu opens when
// the URL has no ?kata=. Every response carries the cross-origin isolation
// headers unkernel needs for SharedArrayBuffer, files answer HTTP Range (the
// guest image is read on demand), and a Wisp proxy at /wisp/ carries guest
// TCP for katas that turn networking on. $HOST and $PORT set the listen
// address (default 127.0.0.1:8741). Run `go run ./scripts/stage` first to
// fill staging/.
package main

import (
	"cmp"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/wisp"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	katas, err := paths.LoadKatas(nil)
	if err != nil {
		return err
	}
	if len(katas) == 0 {
		return fmt.Errorf("no katas in %s", paths.Katas)
	}
	fallback := katas[len(katas)-1].Name
	arg := os.Getenv("KATA")
	if len(os.Args) > 1 {
		arg = os.Args[1]
	}
	if arg != "" {
		kata, err := paths.LoadKata(paths.ResolveKata(arg))
		if err != nil {
			return err
		}
		fallback = kata.Name
	}
	host := cmp.Or(os.Getenv("HOST"), "127.0.0.1")
	port := cmp.Or(os.Getenv("PORT"), "8741")
	ln, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return err
	}
	addr := ln.Addr().(*net.TCPAddr)
	base := fmt.Sprintf("%s:%d", host, addr.Port)
	fmt.Printf("unkernel dojo  http://%s/  (default kata %s)\n", base, fallback)
	fmt.Printf("wisp proxy     ws://%s/wisp/\n", base)
	for _, kata := range katas {
		fmt.Printf("  http://%s/?kata=%s\n", base, kata.Name)
	}
	return http.Serve(ln, &dojo.Server{Paths: paths, Fallback: fallback, Wisp: &wisp.Handler{}})
}
