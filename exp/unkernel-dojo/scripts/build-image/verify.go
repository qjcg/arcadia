package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Alpine's trust chain, which the dojo checks the way apk does:
//
//   - APKINDEX.tar.gz is signed: its first gzip member is a tar holding
//     .SIGN.RSA.<key> (SHA-1) or .SIGN.RSA256.<key> (SHA-256), an RSA
//     PKCS#1 v1.5 signature over the rest of the file, by one of the keys
//     in the stock image's /etc/apk/keys (the image itself is checked
//     against the pinned unkernel release).
//   - Each index entry's C: field is "Q1" plus the base64 SHA-1 of the
//     package's control member (its .PKGINFO).
//   - .PKGINFO's datahash is the hex SHA-256 of the data member.
//
// So every byte unpacked into a kata's image traces back to a pinned hash.

// members splits concatenated gzip streams into their raw bytes.
func members(blob []byte) ([][]byte, error) {
	var out [][]byte
	r := bytes.NewReader(blob)
	for r.Len() > 0 {
		start := len(blob) - r.Len()
		zr, err := gzip.NewReader(r)
		if err != nil {
			return nil, err
		}
		zr.Multistream(false)
		if _, err := io.Copy(io.Discard, zr); err != nil {
			return nil, err
		}
		out = append(out, blob[start:len(blob)-r.Len()])
	}
	return out, nil
}

// firstFile returns the name and content of the first file in a gzipped
// tar member. apk strips the end-of-archive blocks, so a missing trailer
// is not an error.
func firstFile(member []byte, want func(name string) bool) (string, []byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(member))
	if err != nil {
		return "", nil, err
	}
	tr := tar.NewReader(zr)
	for {
		hdr, err := tr.Next()
		if err != nil {
			return "", nil, fmt.Errorf("no matching file: %w", err)
		}
		if want(hdr.Name) {
			data, err := io.ReadAll(tr)
			if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
				return "", nil, err
			}
			return hdr.Name, data, nil
		}
	}
}

// loadKeys reads the RSA public keys in dir (the image's /etc/apk/keys),
// by file name.
func loadKeys(dir string) (map[string]*rsa.PublicKey, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	keys := map[string]*rsa.PublicKey{}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		block, _ := pem.Decode(data)
		if block == nil {
			continue
		}
		k, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			continue
		}
		if rk, ok := k.(*rsa.PublicKey); ok {
			keys[e.Name()] = rk
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("no RSA keys in %s", dir)
	}
	return keys, nil
}

// verifyIndex checks an APKINDEX.tar.gz's signature.
func verifyIndex(blob []byte, keys map[string]*rsa.PublicKey) error {
	ms, err := members(blob)
	if err != nil {
		return err
	}
	if len(ms) < 2 {
		return errors.New("unsigned index")
	}
	name, sig, err := firstFile(ms[0], func(n string) bool { return strings.HasPrefix(n, ".SIGN.RSA") })
	if err != nil {
		return fmt.Errorf("signature: %w", err)
	}
	signed := blob[len(ms[0]):]
	var hash crypto.Hash
	var keyName string
	switch {
	case strings.HasPrefix(name, ".SIGN.RSA256."):
		hash, keyName = crypto.SHA256, strings.TrimPrefix(name, ".SIGN.RSA256.")
	case strings.HasPrefix(name, ".SIGN.RSA."):
		hash, keyName = crypto.SHA1, strings.TrimPrefix(name, ".SIGN.RSA.")
	default:
		return fmt.Errorf("unknown signature %s", name)
	}
	key, ok := keys[keyName]
	if !ok {
		return fmt.Errorf("signed by %s, which is not in the image's /etc/apk/keys", keyName)
	}
	h := hash.New()
	h.Write(signed)
	if err := rsa.VerifyPKCS1v15(key, hash, h.Sum(nil), sig); err != nil {
		return fmt.Errorf("bad signature by %s: %w", keyName, err)
	}
	return nil
}

// verifyAPK checks a package against its index checksum (C:Q1...).
func verifyAPK(blob []byte, checksum string) error {
	want, ok := strings.CutPrefix(checksum, "Q1")
	if !ok {
		return fmt.Errorf("unsupported index checksum %q", checksum)
	}
	sum, err := base64.StdEncoding.DecodeString(want)
	if err != nil {
		return fmt.Errorf("bad index checksum %q", checksum)
	}
	ms, err := members(blob)
	if err != nil {
		return err
	}
	// signature (optional), control, data
	if len(ms) < 2 {
		return errors.New("not an apk: too few gzip members")
	}
	control, data := ms[len(ms)-2], ms[len(ms)-1]
	got := sha1.Sum(control)
	if !bytes.Equal(got[:], sum) {
		return errors.New("control does not match the index checksum")
	}
	_, info, err := firstFile(control, func(n string) bool { return n == ".PKGINFO" })
	if err != nil {
		return fmt.Errorf(".PKGINFO: %w", err)
	}
	var datahash string
	for _, line := range strings.Split(string(info), "\n") {
		if k, v, ok := strings.Cut(line, " = "); ok && k == "datahash" {
			datahash = strings.TrimSpace(v)
		}
	}
	if datahash == "" {
		return errors.New(".PKGINFO has no datahash")
	}
	d := sha256.Sum256(data)
	if hex.EncodeToString(d[:]) != datahash {
		return errors.New("data does not match .PKGINFO's datahash")
	}
	return nil
}
