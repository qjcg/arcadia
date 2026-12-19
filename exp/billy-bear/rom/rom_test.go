package rom

import "testing"

func TestBuildMMC5ROM(t *testing.T) {
	data, stats, err := BuildROMWithStats()
	if err != nil {
		t.Fatalf("BuildROMWithStats failed: %v", err)
	}
	t.Logf("MMC5 ROM: %d bytes (%d KB PRG, %d KB CHR), %d views (%dx%d), %d/%d unique tiles (raw %d)",
		stats.TotalBytes, stats.PRGBytes/1024, stats.CHRBytes/1024,
		stats.NumViews, WorldW, WorldH, stats.CodebookSize, MaxSceneTiles, stats.RawUnique)

	wantSize := 16 + 256*1024 + 256*1024
	if len(data) != wantSize {
		t.Fatalf("ROM size = %d, want %d", len(data), wantSize)
	}
	if string(data[:4]) != "NES" {
		t.Fatalf("bad iNES magic: %q", data[:4])
	}
	if data[4] != 16 || data[5] != 32 {
		t.Fatalf("unexpected PRG/CHR banks: PRG=%d CHR=%d", data[4], data[5])
	}
	mapper := (data[6] >> 4) | (data[7] & 0xF0)
	if mapper != 5 {
		t.Fatalf("mapper = %d, want 5 (MMC5)", mapper)
	}

	// Verify NMI, RESET, IRQ vectors point into boot bank $E000-$FFFF
	prgEnd := 16 + 256*1024
	nmiVec := uint16(data[prgEnd-6]) | (uint16(data[prgEnd-5]) << 8)
	resetVec := uint16(data[prgEnd-4]) | (uint16(data[prgEnd-3]) << 8)
	irqVec := uint16(data[prgEnd-2]) | (uint16(data[prgEnd-1]) << 8)
	if resetVec < 0xE000 || nmiVec < 0xE000 || irqVec < 0xE000 {
		t.Fatalf("vectors not in boot bank $E000-$FFFF: NMI=$%04X RESET=$%04X IRQ=$%04X", nmiVec, resetVec, irqVec)
	}

	// Verify heightmap has walkable land at Billy's spawn, all 7 Honeycombs, Fox waypoints, Critters, and both Bridges!
	hm := BakeHeightmap()
	checkLand := func(name string, gx, gz byte) {
		h := hm[int(gz>>2)*HeightmapSize+int(gx>>2)]
		if h == 0 {
			t.Errorf("%s at (%d, %d) is in water (height=0)!", name, gx, gz)
		}
	}
	checkLand("Billy spawn", 132, 162)
	checkLand("South Bridge center", worldToGame(-0.09), worldToGame(0.30))
	checkLand("NE Bridge center", worldToGame(0.06), worldToGame(-0.25))

	db := buildDataBank()
	for i := 0; i < NumHoneycombs; i++ {
		checkLand("Honeycomb", db[0x1240+i], db[0x1248+i])
	}
	for i := 0; i < 4; i++ {
		checkLand("Fox waypoint", db[0x1250+i], db[0x1254+i])
	}
	for i := 0; i < 3; i++ {
		checkLand("Critter", db[0x1258+i], db[0x125C+i])
	}
}
