package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// extractAPK unpacks an .apk into dest. An .apk is concatenated gzip streams
// (signature, control, data) that together form one tar stream, which the
// gzip reader joins for us.
//
// It applies the same rules as Python's tarfile "data" filter, which the
// original script used: nothing may land outside dest, links must be
// relative and stay inside dest (and are normalized), device files and
// other special files are refused, regular files lose setuid, setgid and
// group/other write bits and always stay owner-readable and -writable, and
// owners are ignored.
func extractAPK(blob []byte, dest string) error {
	zr, err := gzip.NewReader(bytes.NewReader(blob))
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		name, err := safeName(hdr.Name)
		if err != nil {
			return err
		}
		if name == "." {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(name))

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := writeFile(target, tr, fileMode(hdr.Mode)); err != nil {
				return err
			}
			_ = os.Chtimes(target, hdr.ModTime, hdr.ModTime)
		case tar.TypeSymlink:
			link, err := safeLink(name, hdr.Linkname, true)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Symlink(link, target); err != nil {
				return err
			}
		case tar.TypeLink:
			link, err := safeLink(name, hdr.Linkname, false)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			_ = os.Remove(target)
			src := filepath.Join(dest, filepath.FromSlash(link))
			if err := os.Link(src, target); err != nil {
				if err := copyFile(src, target); err != nil {
					return fmt.Errorf("hard link %s: %w", name, err)
				}
			}
		default:
			return fmt.Errorf("%s: unexpected file type %q", hdr.Name, hdr.Typeflag)
		}
	}
}

// safeName cleans an archive path and refuses ones that leave the archive.
func safeName(name string) (string, error) {
	name = strings.TrimLeft(name, "/")
	clean := path.Clean(name)
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("%s: path is outside the destination", name)
	}
	return clean, nil
}

// safeLink checks a link target and returns it normalized. A symlink target
// is relative to the link's directory, a hard link target to the archive
// root.
func safeLink(name, linkname string, symlink bool) (string, error) {
	if strings.HasPrefix(linkname, "/") {
		return "", fmt.Errorf("%s: link to absolute path %s", name, linkname)
	}
	normalized := path.Clean(linkname)
	resolved := normalized
	if symlink {
		resolved = path.Join(path.Dir(name), linkname)
	}
	if resolved == ".." || strings.HasPrefix(resolved, "../") {
		return "", fmt.Errorf("%s: link %s points outside the destination", name, linkname)
	}
	return normalized, nil
}

// fileMode is the permission a regular file gets on extraction.
func fileMode(mode int64) os.FileMode {
	m := os.FileMode(mode) & 0o755
	if m&0o100 == 0 {
		m &^= 0o111
	}
	return m | 0o600
}

func writeFile(target string, r io.Reader, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(target, mode)
}

// copyFile copies a regular file with its permissions and modification time.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if err := writeFile(dst, in, info.Mode().Perm()); err != nil {
		return err
	}
	return os.Chtimes(dst, info.ModTime(), info.ModTime())
}

// overlay copies pkgTree onto dest without replacing anything dest already
// has, and skips paths the pruner matches. It returns how many files and
// symlinks it added.
func overlay(pkgTree, dest string, prune *pruner) (int, error) {
	return overlayDir(pkgTree, dest, "", prune)
}

func overlayDir(pkgTree, dest, relDir string, prune *pruner) (int, error) {
	entries, err := os.ReadDir(filepath.Join(pkgTree, filepath.FromSlash(relDir)))
	if err != nil {
		return 0, err
	}
	added := 0
	for _, e := range entries {
		rel := path.Join(relDir, e.Name())
		src := filepath.Join(pkgTree, filepath.FromSlash(rel))
		target := filepath.Join(dest, filepath.FromSlash(rel))

		if e.IsDir() { // a real directory, not a symlink to one
			if prune.matches(rel) {
				continue
			}
			if err := os.MkdirAll(target, 0o755); err != nil {
				return added, err
			}
			n, err := overlayDir(pkgTree, dest, rel, prune)
			added += n
			if err != nil {
				return added, err
			}
			continue
		}
		if relDir == "" && strings.HasPrefix(e.Name(), ".") {
			continue // .PKGINFO, .SIGN.*, install scripts
		}
		if prune.matches(rel) {
			continue
		}
		if _, err := os.Lstat(target); err == nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return added, err
		}
		if e.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(src)
			if err != nil {
				return added, err
			}
			if err := os.Symlink(link, target); err != nil {
				return added, err
			}
		} else if err := copyFile(src, target); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}
