package main

import (
	"archive/tar"
	"bytes"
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
	emFceuxURL       = "https://registry.npmjs.org/em-fceux/-/em-fceux-2.2.0.tgz"
	emFceuxSHA512B64 = "dEeVfPw+D3T3qtyy+5jXRaurR+FsvW9RojAlDF2hk6NzIAL7T0tLzAAoq0JC9aPYNN8T+nnxBgOJHc4R4/WAkQ=="
	emFceuxCacheDir  = ".cache/em-fceux-2.2.0"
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

	// 1. Build genuine 3D MMC5 iNES ROM (billy-bear.nes)
	nesBytes, stats, err := rom.BuildROMWithStats()
	if err != nil {
		return fmt.Errorf("build ROM: %w", err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "billy-bear.nes"), nesBytes, 0o644); err != nil {
		return err
	}

	// 2. Ensure verified em-fceux@2.2.0 (fceux.js + fceux.wasm) is cached locally
	jsPath, wasmPath, err := ensureEmFceux()
	if err != nil {
		return fmt.Errorf("stage em-fceux: %w", err)
	}
	absJS, err := filepath.Abs(jsPath)
	if err != nil {
		return err
	}

	// Copy fceux.wasm into dist/
	wasmBytes, err := os.ReadFile(wasmPath)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "fceux.wasm"), wasmBytes, 0o644); err != nil {
		return err
	}

	// 3. Bundle web/main.js + em-fceux with esbuild's Go API
	res := api.Build(api.BuildOptions{
		EntryPoints:       []string{"web/main.js"},
		Bundle:            true,
		MinifyWhitespace:  true,
		MinifyIdentifiers: true,
		MinifySyntax:      true,
		Format:            api.FormatIIFE,
		Target:            api.ES2020,
		Outfile:           filepath.Join(outDir, "app.js"),
		Write:             true,
		External:          []string{"fs", "path"},
		Alias: map[string]string{
			"em-fceux": absJS,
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

	fmt.Printf("built %s/ (billy-bear.nes: %d bytes, %d views, %d/%d tiles)\n",
		outDir, len(nesBytes), stats.NumViews, stats.CodebookSize, rom.MaxSceneTiles)
	return nil
}

func ensureEmFceux() (jsPath, wasmPath string, err error) {
	jsPath = filepath.Join(emFceuxCacheDir, "fceux.js")
	wasmPath = filepath.Join(emFceuxCacheDir, "fceux.wasm")
	if info1, err1 := os.Stat(jsPath); err1 == nil && info1.Size() > 0 {
		if info2, err2 := os.Stat(wasmPath); err2 == nil && info2.Size() > 0 {
			return jsPath, wasmPath, nil
		}
	}
	if err := os.MkdirAll(emFceuxCacheDir, 0o755); err != nil {
		return "", "", err
	}

	resp, err := http.Get(emFceuxURL)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("download %s: HTTP %d", emFceuxURL, resp.StatusCode)
	}
	tgz, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	sum := sha512.Sum512(tgz)
	got := base64.StdEncoding.EncodeToString(sum[:])
	if got != emFceuxSHA512B64 {
		return "", "", fmt.Errorf("em-fceux sha512 mismatch: got %s, want %s", got, emFceuxSHA512B64)
	}

	gz, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return "", "", err
	}
	defer gz.Close()

	var gotJS, gotWASM bool
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", "", err
		}
		switch hdr.Name {
		case "package/dist/fceux.js":
			data, err := io.ReadAll(tr)
			if err != nil {
				return "", "", err
			}
			if err := os.WriteFile(jsPath, data, 0o644); err != nil {
				return "", "", err
			}
			gotJS = true
		case "package/dist/fceux.wasm":
			data, err := io.ReadAll(tr)
			if err != nil {
				return "", "", err
			}
			if err := os.WriteFile(wasmPath, data, 0o644); err != nil {
				return "", "", err
			}
			gotWASM = true
		}
	}
	if !gotJS || !gotWASM {
		return "", "", errors.New("em-fceux dist files not found in tarball")
	}
	return jsPath, wasmPath, nil
}
