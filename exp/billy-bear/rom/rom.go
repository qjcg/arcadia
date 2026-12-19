package rom

import "fmt"

const (
	INESHeaderSize = 16
	PRGSize        = 32768 // 2 x 16 KB (NROM-256)
	CHRSize        = 8192  // 1 x 8 KB
	TotalROMSize   = INESHeaderSize + PRGSize + CHRSize
)

// BuildROM assembles the complete iNES NROM-256 cartridge (40,976 bytes).
func BuildROM() ([]byte, error) {
	prg, err := BuildPRG()
	if err != nil {
		return nil, fmt.Errorf("assemble PRG-ROM: %w", err)
	}
	if len(prg) != PRGSize {
		return nil, fmt.Errorf("PRG-ROM size = %d, want %d", len(prg), PRGSize)
	}
	chr := BuildCHR()
	if len(chr) != CHRSize {
		return nil, fmt.Errorf("CHR-ROM size = %d, want %d", len(chr), CHRSize)
	}

	// 16-byte iNES header:
	//   "NES", 2x16KB PRG, 1x8KB CHR, Flags6=0x01 (Vertical mirroring, Mapper 0)
	header := [INESHeaderSize]byte{
		'N', 'E', 'S', 0x1A,
		2,    // 32 KB PRG-ROM
		1,    // 8 KB CHR-ROM
		0x01, // Vertical mirroring, Mapper 0 (NROM)
		0x00,
	}

	rom := make([]byte, 0, TotalROMSize)
	rom = append(rom, header[:]...)
	rom = append(rom, prg...)
	rom = append(rom, chr...)
	return rom, nil
}
