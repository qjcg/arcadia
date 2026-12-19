package rom

import "math"

// Data Bank ($90) mapped at $A000-$BFFF:
const (
	AddrHeightmap     = 0xA000 // 4096 bytes: 64x64 heightmap
	AddrCosTable      = 0xB000 // 16 bytes: signed int8 cos(theta)*127
	AddrSinTable      = 0xB020 // 16 bytes: signed int8 sin(theta)*127
	AddrInvDepthTable = 0xB040 // 256 bytes: round(FocalLen * 40.96 / d) for 16-bit screen offset = (v * inv) >> 6
	AddrScaleTable    = 0xB140 // 256 bytes: sprite scale index 0..7 from depth byte
	AddrHoneyInitX    = 0xB240 // 7 bytes: initial X of 7 Golden Honeycombs
	AddrHoneyInitZ    = 0xB248 // 7 bytes: initial Z of 7 Golden Honeycombs
	AddrFoxWayX       = 0xB250 // 4 bytes: Sterling Fox patrol waypoint X
	AddrFoxWayZ       = 0xB254 // 4 bytes: Sterling Fox patrol waypoint Z
	AddrCritInitX     = 0xB258 // 3 bytes: 3 Forest Critters initial X
	AddrCritInitZ     = 0xB25C // 3 bytes: 3 Forest Critters initial Z
	AddrMod30         = 0xB260 // 64 bytes: i % 30 (for single-screen vertical scroll wrapping)
	AddrNotePeriodLo  = 0xB2A0 // 21 bytes
	AddrNotePeriodHi  = 0xB2C0 // 21 bytes
	AddrMainMelody    = 0xB2E0 // 32 bytes
	AddrMainHarmony   = 0xB300 // 32 bytes
	AddrMainBass      = 0xB320 // 32 bytes
	AddrWorldRowLo    = 0xB340 // 48 bytes: low byte of (row * 64)
	AddrWorldRowHi    = 0xB380 // 48 bytes: high byte of (row * 64)
	AddrNTRowLo       = 0xB3C0 // 30 bytes: low byte of (ntRow * 32)
	AddrNTRowHi       = 0xB3E0 // 30 bytes: high byte of (ntRow * 32)
)

const NumHoneycombs = 7

// worldToGame converts world coordinate in [-1.0, +1.0] to 6502 uint8 (128 = 0.0, 100 units = 1.0).
func worldToGame(w float64) byte {
	v := int(math.Round(w*100.0 + 128.0))
	if v < 16 {
		v = 16
	}
	if v > 240 {
		v = 240
	}
	return byte(v)
}

// buildDataBank constructs the 8KB fixed data bank ($90, mapped at $A000-$BFFF).
func buildDataBank() []byte {
	bank := make([]byte, 8192)

	// 1. 64x64 Heightmap at $A000 (offset 0x0000)
	hm := BakeHeightmap()
	copy(bank[0x0000:], hm)

	// 2. cosTable ($B000) and sinTable ($B020) for 16 camera views
	for v := 0; v < NumViews; v++ {
		theta := float64(v) * (2.0 * math.Pi / float64(NumViews))
		c := int(math.Round(math.Cos(theta) * 127.0))
		s := int(math.Round(math.Sin(theta) * 127.0))
		bank[0x1000+v] = byte(int8(c))
		bank[0x1020+v] = byte(int8(s))
	}

	// 3. invDepthTable ($B040): 16-bit screen offset = (v * invDepth[d]) >> 6
	for d := 0; d < 256; d++ {
		dd := float64(d)
		if dd < 68 {
			dd = 68
		}
		inv := int(math.Round(FocalLen * 40.96 / dd))
		if inv > 255 {
			inv = 255
		}
		bank[0x1040+d] = byte(inv)
	}

	// 4. scaleFromDepth ($B140): 0 (far) .. 7 (near)
	// Depth byte d ranges from ~90 (front edge) to ~195 (back edge)
	for d := 0; d < 256; d++ {
		t := (190.0 - float64(d)) / (190.0 - 92.0)
		s := int(math.Round(t * 7.0))
		if s < 0 {
			s = 0
		}
		if s > 7 {
			s = 7
		}
		bank[0x1140+d] = byte(s)
	}

	// 5. Seven Golden Honeycombs placed across iconic River Fork Island landmarks:
	//   0: South Meadow (right near Billy's spawn for instant discovery!)
	//   1: East Meadow past South Bridge
	//   2: Terraced Sandstone Shrine Summit
	//   3: North-East Bridge Overlook
	//   4: North Ridge Summit
	//   5: Emerald Peak Summit
	//   6: West Pine Grove
	honeyCoords := [NumHoneycombs][2]float64{
		{0.24, 0.34},
		{0.34, 0.36},
		{0.46, 0.02},
		{0.12, -0.25},
		{-0.06, -0.54},
		{-0.38, -0.34},
		{-0.46, 0.16},
	}
	for i, hc := range honeyCoords {
		bank[0x1240+i] = worldToGame(hc[0])
		bank[0x1248+i] = worldToGame(hc[1])
	}

	// 6. Sterling Fox 4 patrol waypoints looping across the hills and bridges
	foxWay := [4][2]float64{
		{0.28, 0.24},
		{0.34, -0.18},
		{-0.22, -0.26},
		{-0.26, 0.26},
	}
	for i, fw := range foxWay {
		bank[0x1250+i] = worldToGame(fw[0])
		bank[0x1254+i] = worldToGame(fw[1])
	}

	// 7. Three Forest Critters initial positions
	critInit := [3][2]float64{
		{0.30, 0.22},
		{-0.36, -0.18},
		{-0.44, 0.24},
	}
	for i, ci := range critInit {
		bank[0x1258+i] = worldToGame(ci[0])
		bank[0x125C+i] = worldToGame(ci[1])
	}

	// 8. Mod-30 table ($B260, 64 bytes)
	for i := 0; i < 64; i++ {
		bank[0x1260+i] = byte(i % 30)
	}

	// 9. Chiptune music tables
	copy(bank[0x12A0:], NotePeriodLo)
	copy(bank[0x12C0:], NotePeriodHi)
	copy(bank[0x12E0:], MainMelody[:])
	copy(bank[0x1300:], MainHarmony[:])
	copy(bank[0x1320:], MainBass[:])

	// 10. Row offset tables for fast VBlank streaming
	for r := 0; r < WorldRows; r++ {
		off := r * WorldCols
		bank[0x1340+r] = byte(off & 0xFF)
		bank[0x1380+r] = byte(off >> 8)
	}
	for r := 0; r < 30; r++ {
		off := r * 32
		bank[0x13C0+r] = byte(off & 0xFF)
		bank[0x13E0+r] = byte(off >> 8)
	}

	return bank
}
