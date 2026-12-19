package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qjcg/arcadia/exp/billy-bear/rom"
)

func main() {
	out := flag.String("out", "dist/billy-bear.nes", "output .nes ROM path")
	flag.Parse()

	data, err := rom.BuildROM()
	if err != nil {
		fmt.Fprintln(os.Stderr, "build-rom:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "build-rom:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "build-rom:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d bytes)\n", *out, len(data))
}
