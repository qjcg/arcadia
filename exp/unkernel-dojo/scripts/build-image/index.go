package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/rsa"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// pkg is one entry of an Alpine APKINDEX.
type pkg struct {
	name, ver, repo string
	checksum        string // C:, "Q1" + base64 SHA-1 of the control member
	deps            []string
}

var httpClient = &http.Client{Timeout: 5 * time.Minute}

// httpGet fetches url, retrying a few times on network errors and 5xx.
func httpGet(url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		resp, err := httpClient.Get(url)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		switch {
		case err != nil:
			lastErr = err
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("GET %s: %s", url, resp.Status)
		case resp.StatusCode != http.StatusOK:
			return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
		default:
			return body, nil
		}
	}
	return nil, lastErr
}

// loadIndexes reads the main and community indexes of a release. A package
// in community replaces one of the same name in main. provides maps what a
// package provides (so:libz.so.1, cmd:emacs, ...) to the packages offering it.
func loadIndexes(mirror, release string, keys map[string]*rsa.PublicKey) (map[string]*pkg, map[string][]string, error) {
	pkgs := map[string]*pkg{}
	provides := map[string][]string{}
	for _, repo := range []string{"main", "community"} {
		url := fmt.Sprintf("%s/%s/%s/aarch64/APKINDEX.tar.gz", mirror, release, repo)
		blob, err := httpGet(url)
		if err != nil {
			return nil, nil, err
		}
		if err := verifyIndex(blob, keys); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", url, err)
		}
		text, err := readIndex(blob)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", url, err)
		}
		parseIndex(text, repo, pkgs, provides)
	}
	return pkgs, provides, nil
}

// readIndex returns the APKINDEX file inside an APKINDEX.tar.gz, which is
// in the last gzip member (the first holds the signature).
func readIndex(blob []byte) (string, error) {
	ms, err := members(blob)
	if err != nil {
		return "", err
	}
	zr, err := gzip.NewReader(bytes.NewReader(ms[len(ms)-1]))
	if err != nil {
		return "", err
	}
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return "", fmt.Errorf("no APKINDEX in archive")
		}
		if err != nil {
			return "", err
		}
		if hdr.Name == "APKINDEX" {
			text, err := io.ReadAll(tr)
			return string(text), err
		}
	}
}

// parseIndex adds the packages of one APKINDEX to pkgs and provides. Blocks
// are separated by blank lines; each line is "K:value".
func parseIndex(text, repo string, pkgs map[string]*pkg, provides map[string][]string) {
	for _, block := range strings.Split(text, "\n\n") {
		fields := map[byte][]string{}
		for _, line := range strings.Split(block, "\n") {
			line = strings.TrimSuffix(line, "\r")
			if len(line) > 2 && line[1] == ':' {
				fields[line[0]] = append(fields[line[0]], line[2:])
			}
		}
		names := fields['P']
		if len(names) == 0 {
			continue
		}
		p := &pkg{name: names[0], repo: repo}
		if v := fields['V']; len(v) > 0 {
			p.ver = v[0]
		}
		if c := fields['C']; len(c) > 0 {
			p.checksum = c[0]
		}
		if d := fields['D']; len(d) > 0 {
			p.deps = strings.Fields(d[0])
		}
		pkgs[p.name] = p
		for _, line := range fields['p'] {
			for _, item := range strings.Fields(line) {
				key, _, _ := strings.Cut(item, "=")
				provides[key] = append(provides[key], p.name)
			}
		}
	}
}

// resolve maps a dependency token (a package, or something a package
// provides, with an optional version constraint) to a package name, or ""
// when it should be skipped.
func resolve(token string, pkgs map[string]*pkg, provides map[string][]string) string {
	if i := strings.IndexAny(token, "=><~"); i >= 0 {
		token = token[:i]
	}
	if strings.HasPrefix(token, "!") || token == "musl" {
		return ""
	}
	if _, ok := pkgs[token]; ok {
		return token
	}
	// Prefer the shortest provider; break ties by name so the result does
	// not depend on index order.
	seen := map[string]bool{}
	var cands []string
	for _, name := range provides[token] {
		if !seen[name] {
			seen[name] = true
			cands = append(cands, name)
		}
	}
	if len(cands) == 0 {
		return ""
	}
	sort.Slice(cands, func(i, j int) bool {
		if len(cands[i]) != len(cands[j]) {
			return len(cands[i]) < len(cands[j])
		}
		return cands[i] < cands[j]
	})
	return cands[0]
}

// closure returns roots and everything they depend on, breadth first, so
// that earlier packages win when the same path is in several.
func closure(roots []string, pkgs map[string]*pkg, provides map[string][]string) ([]string, error) {
	var order []string
	seen := map[string]bool{}
	queue := append([]string{}, roots...)
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if seen[name] {
			continue
		}
		p, ok := pkgs[name]
		if !ok {
			return nil, fmt.Errorf("unknown Alpine package %s", name)
		}
		seen[name] = true
		order = append(order, name)
		for _, dep := range p.deps {
			if next := resolve(dep, pkgs, provides); next != "" && !seen[next] {
				queue = append(queue, next)
			}
		}
	}
	return order, nil
}
