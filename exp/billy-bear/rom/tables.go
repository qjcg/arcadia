package rom

import "math"

// Data Bank ($90) mapped at $A000-$BFFF:
const (
	AddrHeightmap      = 0xA000 // 4096 bytes: 64x64 heightmap
	AddrCosTable       = 0xB000 // 32 bytes: signed int8 cos(theta)*127
	AddrSinTable       = 0xB020 // 32 bytes: signed int8 sin(theta)*127
	AddrInvDepthTable  = 0xB040 // 256 bytes: round(9994.24 / d) for screen offset = (v * inv) >> 6
	AddrScaleTable     = 0xB140 // 256 bytes: sprite scale index 0..7 from depth byte
	AddrHoneyInitX     = 0xB240 // 6 bytes: initial X of 6 Golden Honeycombs
	AddrHoneyInitZ     = 0xB248 // 6 bytes: initial Z of 6 Golden Honeycombs
	AddrFoxWayX        = 0xB250 // 4 bytes: Sterling Fox patrol waypoint X
	AddrFoxWayZ        = 0xB254 // 4 bytes: Sterling Fox patrol waypoint Z
	AddrCritInitX      = 0xB258 // 3 bytes: 3 Forest Critters initial X
	AddrCritInitZ      = 0xB25C // 3 bytes: 3 Forest Critters initial Z
	AddrNotePeriodLo   = 0xB280 // 21 bytes
	AddrNotePeriodHi   = 0xB2A0 // 21 bytes
	AddrMainMelody     = 0xB2C0 // 32 bytes
	AddrMainHarmony    = 0xB2E0 // 32 bytes
	AddrMainBass       = 0xB300 // 32 bytes
)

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

	// 2. cosTable ($B000) and sinTable ($B020) for 32 camera views
	for v := 0; v < NumViews; v++ {
		theta := float64(v) * (2.0 * math.Pi / float64(NumViews))
		c := int(math.Round(math.Cos(theta) * 127.0))
		s := int(math.Round(math.Sin(theta) * 127.0))
		bank[0x1000+v] = byte(int8(c))
		bank[0x1020+v] = byte(int8(s))
	}

	// 3. invDepthTable ($B040): screenOffset = (rx * invDepth[d]) >> 6
	// Exact: FocalLen * (rx/100) / (d/64) = rx * (FocalLen * 0.64 / d)
	// Multiply by 64 so >> 6 gives exact pixels: inv = round(FocalLen * 40.96 / d)
	for d := 0; d < 256; d++ {
		dd := float64(d)
		if dd < 40 {
			dd = 40
		}
		inv := int(math.Round(FocalLen * 40.96 / dd))
		if inv > 255 {
			inv = 255
		}
		bank[0x1040+d] = byte(inv)
	}

	// 4. scaleFromDepth ($B140): 0 (far) .. 7 (near)
	// Depth byte d ranges from ~75 (front edge of island) to ~185 (back edge of island)
	for d := 0; d < 256; d++ {
		// Linearly map d in [82..178] -> 7..0
		t := (178.0 - float64(d)) / (178.0 - 82.0)
		s := int(math.Round(t * 7.0))
		if s < 0 {
			s = 0
		}
		if s > 7 {
			s = 7
		}
		bank[0x1140+d] = byte(s)
	}

	// 5. Six Golden Honeycombs placed at iconic landmarks on Honeycomb Island:
	//   0: Campsite Meadow (-0.08, 0.34)
	//   1: South Meadow Trail (0.28, 0.32)
	//   2: Sandstone Temple Steps (0.42, 0.04)
	//   3: North Pine Ridge (0.14, -0.44)
	//   4: Emerald Peak Summit (-0.36, -0.34)
	//   5: West Trail Overlook (-0.48, 0.14)
	honeyCoords := [6][2]float64{
		{0.20, 0.36},
		{0.28, 0.32},
		{0.42, 0.04},
		{0.14, -0.44},
		{-0.36, -0.34},
		{-0.48, 0.14},
	}
	for i, hc := range honeyCoords {
		bank[0x1240+i] = worldToGame(hc[0])
		bank[0x1248+i] = worldToGame(hc[1])
	}

	// 6. Sterling Fox 4 patrol waypoints looping around the island trail
	foxWay := [4][2]float64{
		{0.34, 0.16},
		{0.18, -0.34},
		{-0.32, -0.22},
		{0.05, 0.38},
	}
	for i, fw := range foxWay {
		bank[0x1250+i] = worldToGame(fw[0])
		bank[0x1254+i] = worldToGame(fw[1])
	}

	// 7. Three Forest Critters initial positions
	critInit := [3][2]float64{
		{0.18, 0.28},
		{0.26, -0.28},
		{-0.42, 0.06},
	}
	for i, ci := range critInit {
		bank[0x1258+i] = worldToGame(ci[0])
		bank[0x125C+i] = worldToGame(ci[1])
	}

	// 8. Chiptune music tables
	copy(bank[0x1280:], NotePeriodLo)
	copy(bank[0x12A0:], NotePeriodHi)
	copy(bank[0x12C0:], MainMelody[:])
	copy(bank[0x12E0:], MainHarmony[:])
	copy(bank[0x1300:], MainBass[:])

	return bank
}
