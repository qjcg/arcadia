package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/qjcg/arcadia/exp/billy-bear/rom"
)

const (
	jsnesURL       = "https://registry.npmjs.org/jsnes/-/jsnes-3.1.0.tgz"
	jsnesSHA512B64 = "BGuJwA8n76NrJMOrPACC/3tJyFoxlPOn8Lw8QzdvsE7+q7IASYwf8GnNBJbbp32XZZl1NKHS/ORE4LFGjwMkTg=="
	jsnesCacheFile = ".cache/jsnes-3.1.0.js"
)

func main() {
	outDir := flag.String("out", "dist", "output directory")
	serve := flag.String("serve", "", "serve dist on ADDR (e.g. 127.0.0.1:5174)")
	flag.Parse()

	if err := build(*outDir); err != nil {
		fmt.Fprintln(os.Stderr, "bundle:", err)
		os.Exit(1)
	}

	if *serve != "" {
		fmt.Printf("serving %s on http://%s\n", *outDir, *serve)
		if err := http.ListenAndServe(*serve, http.FileServer(http.Dir(*outDir))); err != nil {
			fmt.Fprintln(os.Stderr, "serve:", err)
			os.Exit(1)
		}
	}
}

func build(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	// 1. Build genuine iNES ROM (billy-bear.nes)
	nesBytes, err := rom.BuildROM()
	if err != nil {
		return fmt.Errorf("build ROM: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "billy-bear.nes"), nesBytes, 0o644); err != nil {
		return err
	}

	// 2. Ensure verified jsnes@3.1.0 is cached locally
	jsnesPath, err := ensureJSNES()
	if err != nil {
		return fmt.Errorf("stage jsnes: %w", err)
	}
	absJSNES, err := filepath.Abs(jsnesPath)
	if err != nil {
		return err
	}

	// 3. Bundle web/main.js + jsnes with esbuild's Go API
	res := api.Build(api.BuildOptions{
		EntryPoints: []string{"web/main.js"},
		Bundle:      true,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Format:      api.FormatIIFE,
		Target:      api.ES2020,
		Outfile:     filepath.Join(outDir, "app.js"),
		Write:       true,
		Alias: map[string]string{
			"jsnes": absJSNES,
		},
	})
	if len(res.Errors) > 0 {
		var msgs []string
		for _, e := range res.Errors {
			msgs = append(msgs, e.Text)
		}
		return errors.New("esbuild: " + strings.Join(msgs, "; "))
	}

	// 4. Copy index.html and style.css
	for _, name := range []string{"index.html", "style.css"} {
		data, err := os.ReadFile(filepath.Join("web", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(outDir, name), data, 0o644); err != nil {
			return err
		}
	}

	fmt.Printf("built %s/ (billy-bear.nes: %d bytes)\n", outDir, len(nesBytes))
	return nil
}

func ensureJSNES() (string, error) {
	if info, err := os.Stat(jsnesCacheFile); err == nil && info.Size() > 0 {
		return jsnesCacheFile, nil
	}
	if err := os.MkdirAll(filepath.Dir(jsnesCacheFile), 0o755); err != nil {
		return "", err
	}

	resp, err := http.Get(jsnesURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: HTTP %d", jsnesURL, resp.StatusCode)
	}
	tgz, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	sum := sha512.Sum512(tgz)
	got := base64.StdEncoding.EncodeToString(sum[:])
	if got != jsnesSHA512B64 {
		return "", fmt.Errorf("jsnes sha512 mismatch: got %s, want %s", got, jsnesSHA512B64)
	}

	gz, err := gzip.NewReader(strings.NewReader(string(tgz)))
	if err != nil {
		return "", err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if hdr.Name == "package/dist/jsnes.js" {
			data, err := io.ReadAll(tr)
			if err != nil {
				return "", err
			}
			if err := os.WriteFile(jsnesCacheFile, data, 0o644); err != nil {
				return "", err
			}
			return jsnesCacheFile, nil
		}
	}
	return "", errors.New("package/dist/jsnes.js not found in tarball")
}
