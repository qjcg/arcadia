// Command server serves the dojo: unkernel's desktop, booting any kata.
//
//	go run ./server [-allow-private] [default-kata]   e.g. 03-emacs, 03, or emacs
//
// The optional argument (or $KATA) only picks which kata the page opens when
// the URL has no ?kata= and none was picked before. Every response carries
// the cross-origin isolation headers unkernel needs for SharedArrayBuffer,
// files answer HTTP Range (guest images are read on demand), and a Wisp
// proxy at /wisp/ carries guest TCP for katas that turn networking on.
//
// The proxy only dials public internet addresses: loopback, private,
// link-local and other special ranges are refused, after DNS. Pass
// -allow-private (or WISP_ALLOW_PRIVATE=1) to let the guest reach the host
// or its LAN. $HOST and $PORT set the listen address (default
// 127.0.0.1:8741); keep it on loopback unless you mean to share the proxy.
// Run `go run ./scripts/stage` first to fill staging/.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/dojo"
	"github.com/qjcg/arcadia/exp/unkernel-dojo/internal/wisp"
)

func main() {
	log.SetFlags(0)
	allowPrivate := flag.Bool("allow-private", os.Getenv("WISP_ALLOW_PRIVATE") == "1", "let the Wisp proxy dial loopback and private addresses")
	flag.Parse()
	if err := run(flag.Arg(0), *allowPrivate); err != nil {
		log.Fatal(err)
	}
}

func run(arg string, allowPrivate bool) error {
	paths, err := dojo.Locate()
	if err != nil {
		return err
	}
	site, err := dojo.ReadSite(paths.Staging)
	if err != nil {
		return fmt.Errorf("run go run ./scripts/stage first: %w", err)
	}
	arg = cmp.Or(arg, os.Getenv("KATA"))
	var fallback string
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
	base := fmt.Sprintf("%s:%d", host, ln.Addr().(*net.TCPAddr).Port)
	fmt.Printf("unkernel dojo  http://%s/  (unkernel %s)\n", base, site.Tag)
	fmt.Printf("wisp proxy     ws://%s/wisp/  (private addresses %s)\n", base, map[bool]string{true: "allowed", false: "refused"}[allowPrivate])
	for _, kata := range site.Katas {
		fmt.Printf("  http://%s/?kata=%s\n", base, kata.Name)
	}
	srv := dojo.HTTPServer(&dojo.Server{Paths: paths, Fallback: fallback, Wisp: &wisp.Handler{AllowPrivate: allowPrivate}})
	return srv.Serve(ln)
}
