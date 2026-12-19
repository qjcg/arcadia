package rom

import "fmt"

// ROMStats reports details about the compiled MMC5 3D NES ROM.
type ROMStats struct {
	TotalBytes   int
	PRGBytes     int
	CHRBytes     int
	NumViews     int
	CodebookSize int
	RawUnique    int
}

// BuildROM builds the genuine MMC5 (Mapper 5) 3D Billy Bear iNES ROM:
//   - 16-byte iNES header (Mapper 5 = MMC5, 256 KB PRG-ROM, 256 KB CHR-ROM)
//   - 256 KB PRG-ROM (32 x 8 KB banks $80..$9F):
//       $80..$8F: 32 compressed 3D Honeycomb Island views (2 views per 8 KB bank: tiles, ExRAM, depth)
//       $90:      64x64 terrain heightmap, trig/projection tables, entity data, chiptune music
//       $9E..$9F: 6502 MMC5 3D game engine + NMI + vectors ($C000-$FFFF)
//   - 256 KB CHR-ROM (64 x 4 KB banks):
//       Bank 0:      HUD font & icons
//       Banks 1..55: Shared 3D scene tile codebook (up to 14,080 unique 8x8 tiles)
//       Banks 56..63 (1KB banks $E0..$FF): 8-scale Billy Bear, 8-scale Sterling Fox, Honeycombs, Critters, Shadows, Pan
func BuildROM() ([]byte, error) {
	romBytes, _, err := BuildROMWithStats()
	return romBytes, err
}

// BuildROMWithStats builds the MMC5 ROM and returns codec/ROM statistics.
func BuildROMWithStats() ([]byte, ROMStats, error) {
	// 1. Render all 32 3D views of Honeycomb Island and encode to MMC5 ExGraph tiles
	views := RenderAllViews()
	scene, err := EncodeScene(views)
	if err != nil {
		return nil, ROMStats{}, fmt.Errorf("encode 3D scene: %w", err)
	}

	const (
		prg16kCount = 16 // 256 KB PRG-ROM (32 x 8KB banks)
		chr8kCount  = 32 // 256 KB CHR-ROM (64 x 4KB banks)
	)

	prg := make([]byte, prg16kCount*16384)
	chr := make([]byte, chr8kCount*8192)

	// 2. Pack 32 views into PRG banks $80..$8F (2 views per 8KB bank, 4KB per view)
	// Even view: $0000 Tiles (896B), $0400 ExRAM (896B), $0800 Depth (896B)
	// Odd view:  $1000 Tiles (896B), $1400 ExRAM (896B), $1800 Depth (896B)
	for vi, ev := range scene.Views {
		bankIdx := vi >> 1
		halfOff := (vi & 1) * 0x1000
		base := bankIdx*8192 + halfOff
		copy(prg[base+0x0000:], ev.Tiles[:])
		copy(prg[base+0x0400:], ev.ExRAM[:])
		copy(prg[base+0x0800:], ev.Depth[:])
	}

	// 3. Pack fixed Data Bank into PRG bank $90 (bank index 16)
	dataBank := buildDataBank()
	copy(prg[16*8192:], dataBank)

	// 4. Assemble 6502 MMC5 game engine into PRG banks $9E..$9F ($C000-$FFFF, bank indices 30..31)
	engineCode, err := buildEngine()
	if err != nil {
		return nil, ROMStats{}, fmt.Errorf("assemble 6502 engine: %w", err)
	}
	if len(engineCode) != 16384 {
		return nil, ROMStats{}, fmt.Errorf("engine code size %d != 16384", len(engineCode))
	}
	copy(prg[30*8192:], engineCode)

	// 5. Populate CHR-ROM:
	// Bank 0: HUD font & icons
	buildHUDBank0(chr[0:4096])

	// Banks 1..55: 3D scene tile codebook
	for i, tile := range scene.Codebook {
		off := 4096 + i*16
		copy(chr[off:off+16], tile[:])
	}

	// Banks 56..63 (1KB banks $E0..$FF): Scaled sprites
	buildSpriteBanks(chr)

	// 6. iNES header (Mapper 5 = MMC5: byte 6 = 0x50, byte 7 = 0x00)
	hdr := []byte{
		'N', 'E', 'S', 0x1a,
		byte(prg16kCount),
		byte(chr8kCount),
		0x50, // Mapper 5 (MMC5), mirroring controlled by $5105
		0x00,
		0, 0, 0, 0, 0, 0, 0, 0,
	}

	out := make([]byte, 0, 16+len(prg)+len(chr))
	out = append(out, hdr...)
	out = append(out, prg...)
	out = append(out, chr...)

	stats := ROMStats{
		TotalBytes:   len(out),
		PRGBytes:     len(prg),
		CHRBytes:     len(chr),
		NumViews:     len(scene.Views),
		CodebookSize: len(scene.Codebook),
		RawUnique:    scene.RawUnique,
	}
	return out, stats, nil
}
