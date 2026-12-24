package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
)

const (
	// headerSize is the length of unkernel's KWDISTRO header, which sits in
	// the unused first sectors of the erofs image (the superblock starts at
	// byte 1024).
	headerSize = 128
	// prefetch is how much of the image the page reads up front.
	prefetch = 8 * 1024 * 1024
	// buildTime is the fixed timestamp mkfs.erofs gives every file, so the
	// same inputs give the same image.
	buildTime = "1762334364"
)

var erofsMagic = []byte{0xe2, 0xe1, 0xf5, 0xe0}

// erofsTools names the erofs-utils programs to run.
type erofsTools struct {
	mkfs, fsck string
}

// extract unpacks an erofs image into the directory tree.
func (t erofsTools) extract(image, tree string) error {
	return t.run(t.extractArgs(tree, image)...)
}

// extractArgs is the fsck.erofs command line that unpacks image into tree.
//
// erofs-utils 1.9.0-1.9.1 (Ubuntu 26.04) has a bug: when the image uses
// fragments, a bare --extract also extracts the packed inode, and it does so
// onto the extract path itself, leaving a regular file where the root
// directory belongs ("path is not a directory"). Naming the root with
// --path=/ skips that step. --path only exists from 1.9, so older tools
// (1.8.x) get the plain form, which works there.
func (t erofsTools) extractArgs(tree, image string) []string {
	help, _ := exec.Command(t.fsck, "--help").CombinedOutput()
	args := []string{t.fsck, "--extract=" + tree, "--overwrite"}
	if bytes.Contains(help, []byte("--path")) {
		args = append(args, "--path=/")
	}
	return append(args, image)
}

// pack builds an erofs image of tree, compressed with zstd.
//
// Level 7, not 15: on a 161MB tree at 4 CPUs, level 15 took 52s for a
// 42.4MB image where level 7 took 11s for 44.8MB (+5.6%). The image is
// served to browsers, so the size cost is real, but a 5x CI saving on
// every stage is worth it; decode speed is unaffected by level.
func (t erofsTools) pack(tree, image string) error {
	return t.run(t.mkfs, "-L", "kwroot", "-z", "zstd,7", "-C131072", "-Efragments",
		"-T", buildTime, image, tree)
}

func (t erofsTools) run(argv ...string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", argv[0], err)
	}
	return nil
}

// writeHeader stamps the KWDISTRO header onto image, taking the distro id
// and name from the header of the base image and naming the new image
// "<base name>+<suffix>".
func writeHeader(base, image, suffix string) error {
	baseData, err := os.ReadFile(base)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(image)
	if err != nil {
		return err
	}
	if len(data) < 1028 || !bytes.Equal(data[1024:1028], erofsMagic) {
		return fmt.Errorf("%s: not an erofs superblock", image)
	}
	header, err := kwdistroHeader(baseData, len(data), suffix)
	if err != nil {
		return err
	}
	copy(data, header)
	return os.WriteFile(image, data, 0o644)
}

// kwdistroHeader builds the header for an image of the given size.
func kwdistroHeader(baseData []byte, size int, suffix string) ([]byte, error) {
	if len(baseData) < headerSize {
		return nil, fmt.Errorf("base image is shorter than its %d byte header", headerSize)
	}
	baseHeader := baseData[:headerSize]
	header := make([]byte, headerSize)
	copy(header, "KWDISTRO")
	binary.LittleEndian.PutUint32(header[8:], 1)
	binary.LittleEndian.PutUint32(header[12:], headerSize)
	binary.LittleEndian.PutUint64(header[16:], uint64(size))
	binary.LittleEndian.PutUint64(header[24:], uint64(min(size, prefetch)))
	copy(header[32:64], baseHeader[32:64]) // distro id, e.g. "alpine"
	name := string(bytes.TrimRight(baseHeader[64:96], "\x00"))
	if name == "" {
		name = "alpine"
	}
	label := []byte(name + "+" + suffix)
	if len(label) > 63 {
		label = label[:63]
	}
	copy(header[64:], label)
	return header, nil
}
