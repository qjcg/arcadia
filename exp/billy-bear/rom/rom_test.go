package rom

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestBuildROM(t *testing.T) {
	data, err := BuildROM()
	if err != nil {
		t.Fatalf("BuildROM failed: %v", err)
	}
	if len(data) != TotalROMSize {
		t.Fatalf("ROM size = %d, want %d", len(data), TotalROMSize)
	}
	if !bytes.Equal(data[0:4], []byte{'N', 'E', 'S', 0x1A}) {
		t.Fatalf("bad iNES magic: % X", data[0:4])
	}
	if data[4] != 2 || data[5] != 1 || data[6] != 0x01 {
		t.Fatalf("unexpected header flags: PRG=%d CHR=%d F6=%02X", data[4], data[5], data[6])
	}

	// Verify 6502 hardware vectors ($FFFA-$FFFF -> offsets 16+32762..16+32767)
	vecOff := INESHeaderSize + PRGSize - 6
	nmi := binary.LittleEndian.Uint16(data[vecOff:])
	reset := binary.LittleEndian.Uint16(data[vecOff+2:])
	irq := binary.LittleEndian.Uint16(data[vecOff+4:])

	for name, addr := range map[string]uint16{"NMI": nmi, "RESET": reset, "IRQ": irq} {
		if addr < 0x8000 || addr >= 0xFFFA {
			t.Errorf("%s vector = $%04X, out of PRG-ROM code range", name, addr)
		}
	}
	t.Logf("billy-bear.nes valid: %d bytes, NMI=$%04X RESET=$%04X IRQ=$%04X", len(data), nmi, reset, irq)
}
