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

// BuildROM builds the genuine MMC5 (Mapper 5) Oblo-style scrollable 3D Billy Bear iNES ROM:
//   - 16-byte iNES header (Mapper 5 = MMC5, 256 KB PRG-ROM, 256 KB CHR-ROM)
//   - 256 KB PRG-ROM (32 x 8 KB banks $80..$9F):
//       $80..$8F: 16 scrollable 512x384 (64x48 tile) 3D River Fork Island views (1 view per 8 KB bank)
//                 +$0000: Tiles (3072B), +$0C00: ExRAM (3072B), +$1800: 64x24 Depth (1536B)
//       $90:      64x64 terrain heightmap, trig/projection tables, entity data, scroll tables, music
//       $9E..$9F: 6502 MMC5 3D scrolling engine + NMI + Scanline IRQ + vectors ($C000-$FFFF)
//   - 256 KB CHR-ROM (64 x 4 KB banks):
//       Banks 0..55:  Shared 3D scene tile codebook (up to 14,336 unique 8x8 tiles)
//       Banks 56..63 (1KB banks $E0..$FF): 8-scale Billy Bear, 8-scale Sterling Fox,
//                                         Honeycombs, Critters, Shadows, Pan, Outlined HUD & Banners
func BuildROM() ([]byte, error) {
	romBytes, _, err := BuildROMWithStats()
	return romBytes, err
}

// BuildROMWithStats builds the MMC5 ROM and returns codec/ROM statistics.
func BuildROMWithStats() ([]byte, ROMStats, error) {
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

	// Pack 16 views into PRG banks $80..$8F (1 full 64x48 view per 8KB bank)
	for vi, ev := range scene.Views {
		base := vi * 8192
		copy(prg[base+0x0000:], ev.Tiles[:])
		copy(prg[base+0x0C00:], ev.ExRAM[:])
		copy(prg[base+0x1800:], ev.Depth[:])
	}

	// Fixed Data Bank in PRG bank $90 (bank index 16)
	dataBank := buildDataBank()
	copy(prg[16*8192:], dataBank)

	// 6502 MMC5 game engine in PRG banks $9E..$9F ($C000-$FFFF, bank indices 30..31)
	engineCode, err := buildEngine()
	if err != nil {
		return nil, ROMStats{}, fmt.Errorf("assemble 6502 engine: %w", err)
	}
	if len(engineCode) != 16384 {
		return nil, ROMStats{}, fmt.Errorf("engine code size %d != 16384", len(engineCode))
	}
	copy(prg[30*8192:], engineCode)

	// CHR Banks 0..55: 3D scene tile codebook
	for i, tile := range scene.Codebook {
		off := i * 16
		copy(chr[off:off+16], tile[:])
	}

	// CHR Banks 56..63 (1KB banks $E0..$FF): Scaled sprites + HUD + Banners
	buildSpriteBanks(chr)

	// iNES header (Mapper 5 = MMC5)
	hdr := []byte{
		'N', 'E', 'S', 0x1a,
		byte(prg16kCount),
		byte(chr8kCount),
		0x50,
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
