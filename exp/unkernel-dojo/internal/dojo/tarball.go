package dojo

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Extract fetches the package and copies files out of it. pick gets each
// regular file's path inside the package (without npm's leading
// "package/") and returns where to write it, or "" to skip it. It returns
// the destinations written, in tarball order.
func (p Package) Extract(ctx context.Context, pick func(name string) string) ([]string, error) {
	tgz, err := p.Fetch(ctx)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(tgz)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", tgz, err)
	}
	tr := tar.NewReader(zr)
	var written []string
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return written, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tgz, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		// npm tarballs put everything under one top folder, usually
		// "package/".
		_, name, ok := strings.Cut(path.Clean(hdr.Name), "/")
		if !ok {
			continue
		}
		dest := pick(name)
		if dest == "" {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return nil, err
		}
		out, err := os.Create(dest)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			return nil, err
		}
		if err := out.Close(); err != nil {
			return nil, err
		}
		written = append(written, dest)
	}
}
