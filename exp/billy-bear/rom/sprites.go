package rom

import "math"

// CHR layout (256 KB total = 64 x 4KB banks = 256 x 1KB banks):
//   4KB Bank 0      (offset 0x00000): HUD font ($20..$5F), solid black ($01), icons ($60..$63)
//   4KB Banks 1..55 (offset 0x01000..0x37FFF): 3D Honeycomb Island tile codebook (up to 14,080 tiles)
//   4KB Banks 56..63 (1KB banks $E0..$FF, offset 0x38000..0x3FFFF):
//     $E0..$E7: Billy Bear (8 distance scales, 6 poses each, 16x32 in 8x16 sprites)
//     $E8..$EF: Sterling Fox (8 distance scales, 3 poses each, 16x32 in 8x16 sprites)
//     $F0:      Golden Honeycombs (4 scales x 2 frames), Ground Shadows (4 sizes), Sparkles
//     $F1:      Forest Critter Raccoons (4 scales x 2 frames + bonked), Frying Pan overlay

const (
	SpriteBankBillyBase = 0xE0 // $E0..$E7 (8 scales: 0=far .. 7=near)
	SpriteBankFoxBase   = 0xE8 // $E8..$EF (8 scales: 0=far .. 7=near)
	SpriteBankItems     = 0xF0 // Honeycombs, shadows, sparkles
	SpriteBankCritters  = 0xF1 // Forest critters + frying pan overlay
	SpriteBankHUD       = 0xF2 // Outlined 8x16 HUD digits (0..9, /, heart, honeycomb)
	SpriteBankBanner    = 0xF3 // Outlined 8x16 Title & Victory banner letters
)

// encodeTile writes an 8x8 grid of 2-bit palette indices (0..3) into a 16-byte NES CHR tile.
func encodeTile(dst []byte, pix [8][8]uint8) {
	for y := 0; y < 8; y++ {
		var p0, p1 byte
		for x := 0; x < 8; x++ {
			c := pix[y][x]
			if c&1 != 0 {
				p0 |= 1 << (7 - x)
			}
			if c&2 != 0 {
				p1 |= 1 << (7 - x)
			}
		}
		dst[y] = p0
		dst[8+y] = p1
	}
}

// buildHUDBank0 fills 4KB Bank 0 with solid tiles, crisp 8x8 font ($20..$5F), and HUD icons.
// Designed for BG Palette 3: [$21 sky, $0F black, $16 red, $30 white].
// Color 1 ($0F) = solid black HUD bar background, Color 3 ($30) = crisp white text, Color 2 ($16) = red heart.
func buildHUDBank0(chr []byte) {
	// Tile $00: all color 0 (sky blue)
	// Tile $01: solid black (color 1)
	var black [8][8]uint8
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			black[y][x] = 1
		}
	}
	encodeTile(chr[0x01*16:], black)

	// Tile $02: top border line (white bottom edge on black)
	var border = black
	for x := 0; x < 8; x++ {
		border[7][x] = 3
	}
	encodeTile(chr[0x02*16:], border)

	// 8x8 bold bitmap font for ASCII $20..'Z'
	font := map[byte][8]string{
		' ': {"........", "........", "........", "........", "........", "........", "........", "........"},
		'!': {"...##...", "...##...", "...##...", "...##...", "...##...", "........", "...##...", "........"},
		'/': {"......#.", ".....##.", "....##..", "...##...", "..##....", ".##.....", ".#......", "........"},
		':': {"........", "...##...", "...##...", "........", "...##...", "...##...", "........", "........"},
		'-': {"........", "........", "........", ".######.", "........", "........", "........", "........"},
		'.': {"........", "........", "........", "........", "........", "..##....", "..##....", "........"},
		'0': {".######.", "##...###", "##..####", "##.##.##", "####..##", "###...##", ".######.", "........"},
		'1': {"...##...", "..###...", "...##...", "...##...", "...##...", "...##...", ".######.", "........"},
		'2': {".######.", "##....##", ".....##.", "..####..", ".##.....", "##......", "########", "........"},
		'3': {".######.", "##....##", ".....##.", "..#####.", ".....##.", "##....##", ".######.", "........"},
		'4': {"....###.", "...####.", "..##.##.", ".##..##.", "########", ".....##.", ".....##.", "........"},
		'5': {"########", "##......", "#######.", ".....###", "......##", "##....##", ".######.", "........"},
		'6': {"..#####.", ".##.....", "#######.", "##....##", "##....##", "##....##", ".######.", "........"},
		'7': {"########", ".....##.", "....##..", "...##...", "..##....", "..##....", "..##....", "........"},
		'8': {".######.", "##....##", "##....##", ".######.", "##....##", "##....##", ".######.", "........"},
		'9': {".######.", "##....##", "##....##", ".#######", ".....##.", "....##..", ".#####..", "........"},
		'A': {"..####..", ".##..##.", "##....##", "########", "##....##", "##....##", "##....##", "........"},
		'B': {"#######.", "##....##", "##....##", "#######.", "##....##", "##....##", "#######.", "........"},
		'C': {".######.", "##....##", "##......", "##......", "##......", "##....##", ".######.", "........"},
		'D': {"######..", "##...##.", "##....##", "##....##", "##....##", "##...##.", "######..", "........"},
		'E': {"########", "##......", "##......", "######..", "##......", "##......", "########", "........"},
		'F': {"########", "##......", "##......", "######..", "##......", "##......", "##......", "........"},
		'G': {".######.", "##....##", "##......", "##..####", "##....##", "##....##", ".######.", "........"},
		'H': {"##....##", "##....##", "##....##", "########", "##....##", "##....##", "##....##", "........"},
		'I': {".######.", "...##...", "...##...", "...##...", "...##...", "...##...", ".######.", "........"},
		'J': {"..######", ".....##.", ".....##.", ".....##.", "##...##.", "##...##.", ".#####..", "........"},
		'K': {"##...##.", "##..##..", "##.##...", "####....", "##.##...", "##..##..", "##...##.", "........"},
		'L': {"##......", "##......", "##......", "##......", "##......", "##......", "########", "........"},
		'M': {"##....##", "###..###", "########", "##.##.##", "##....##", "##....##", "##....##", "........"},
		'N': {"##....##", "###...##", "####..##", "##.##.##", "##..####", "##...###", "##....##", "........"},
		'O': {".######.", "##....##", "##....##", "##....##", "##....##", "##....##", ".######.", "........"},
		'P': {"#######.", "##....##", "##....##", "#######.", "##......", "##......", "##......", "........"},
		'Q': {".######.", "##....##", "##....##", "##....##", "##.##.##", "##..###.", ".#####.#", "........"},
		'R': {"#######.", "##....##", "##....##", "#######.", "##..##..", "##...##.", "##....##", "........"},
		'S': {".######.", "##....##", "##......", ".######.", "......##", "##....##", ".######.", "........"},
		'T': {"########", "...##...", "...##...", "...##...", "...##...", "...##...", "...##...", "........"},
		'U': {"##....##", "##....##", "##....##", "##....##", "##....##", "##....##", ".######.", "........"},
		'V': {"##....##", "##....##", "##....##", "##....##", ".##..##.", "..####..", "...##...", "........"},
		'W': {"##....##", "##....##", "##....##", "##.##.##", "########", "###..###", "##....##", "........"},
		'X': {"##....##", ".##..##.", "..####..", "...##...", "..####..", ".##..##.", "##....##", "........"},
		'Y': {"##....##", "##....##", ".##..##.", "..####..", "...##...", "...##...", "...##...", "........"},
		'Z': {"########", ".....##.", "....##..", "...##...", "..##....", ".##.....", "########", "........"},
	}

	for ch, rows := range font {
		var pix [8][8]uint8
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if rows[y][x] == '#' {
					pix[y][x] = 3 // crisp white
				} else {
					pix[y][x] = 1 // solid black HUD background
				}
			}
		}
		encodeTile(chr[int(ch)*16:], pix)
	}

	// Tile $60: Filled Heart (red color 2 on black color 1)
	heartArt := [8]string{
		"........",
		".##..##.",
		"########",
		"########",
		".######.",
		"..####..",
		"...##...",
		"........",
	}
	var heartPix, emptyHeartPix [8][8]uint8
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if heartArt[y][x] == '#' {
				heartPix[y][x] = 2 // red
				emptyHeartPix[y][x] = 1
			} else {
				heartPix[y][x] = 1
				emptyHeartPix[y][x] = 1
			}
		}
	}
	// Hollow outline for empty heart
	emptyHeartArt := [8]string{
		"........",
		".##..##.",
		"#..##..#",
		"#......#",
		".#....#.",
		"..#..#..",
		"...##...",
		"........",
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if emptyHeartArt[y][x] == '#' {
				emptyHeartPix[y][x] = 3
			}
		}
	}
	encodeTile(chr[0x60*16:], heartPix)
	encodeTile(chr[0x61*16:], emptyHeartPix)

	// Tile $62: Honeycomb HUD icon (gold/white hexagon on black)
	honeyArt := [8]string{
		"..####..",
		".#@@@@#.",
		"#@@##@@#",
		"#@#@@#@#",
		"#@@##@@#",
		".#@@@@#.",
		"..####..",
		"........",
	}
	var honeyPix [8][8]uint8
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			switch honeyArt[y][x] {
			case '#':
				honeyPix[y][x] = 2 // gold/red accent
			case '@':
				honeyPix[y][x] = 3 // bright highlight
			default:
				honeyPix[y][x] = 1 // black
			}
		}
	}
	encodeTile(chr[0x62*16:], honeyPix)
}

// parseSprite16x32 converts 32 strings of 16 chars into a 16x32 grid of palette indices:
// '.' = 0 (transparent), '#' = 1 (black outline), 'B' = 2 (primary color), 'C' = 3 (highlight/cream).
func parseSprite16x32(art [32]string) [32][16]uint8 {
	var out [32][16]uint8
	for y := 0; y < 32; y++ {
		row := art[y]
		for x := 0; x < 16 && x < len(row); x++ {
			switch row[x] {
			case '#':
				out[y][x] = 1
			case 'B':
				out[y][x] = 2
			case 'C':
				out[y][x] = 3
			}
		}
	}
	return out
}

// scaleSprite16x32 scales a 16x32 sprite around its bottom-center anchor (x=8, y=31)
// by factor s in (0.42..1.0], preserving crisp black outlines.
func scaleSprite16x32(src [32][16]uint8, s float64) [32][16]uint8 {
	if s >= 0.99 {
		return src
	}
	var dst [32][16]uint8
	for y := 0; y < 32; y++ {
		sy := 31.0 - (31.0-float64(y))/s
		iy := int(math.Round(sy))
		if iy < 0 || iy >= 32 {
			continue
		}
		for x := 0; x < 16; x++ {
			sx := 7.5 + (float64(x)-7.5)/s
			ix := int(math.Round(sx))
			if ix < 0 || ix >= 16 {
				continue
			}
			dst[y][x] = src[iy][ix]
		}
	}
	return dst
}

// write16x32To8x16Bank encodes a 16x32 sprite as 4 x 8x16 sprites (8 consecutive 8x8 tiles)
// starting at tileIdx inside a 1KB sprite bank:
//   tileIdx+0, tileIdx+1: top-left 8x16
//   tileIdx+2, tileIdx+3: top-right 8x16
//   tileIdx+4, tileIdx+5: bottom-left 8x16
//   tileIdx+6, tileIdx+7: bottom-right 8x16
func write16x32To8x16Bank(bank []byte, tileIdx int, pix [32][16]uint8) {
	writeBlock := func(tOff, ox, oy int) {
		var top, bot [8][8]uint8
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				top[y][x] = pix[oy+y][ox+x]
				bot[y][x] = pix[oy+8+y][ox+x]
			}
		}
		encodeTile(bank[(tOff)*16:], top)
		encodeTile(bank[(tOff+1)*16:], bot)
	}
	writeBlock(tileIdx+0, 0, 0)
	writeBlock(tileIdx+2, 8, 0)
	writeBlock(tileIdx+4, 0, 16)
	writeBlock(tileIdx+6, 8, 16)
}

func buildSpriteBanks(chr []byte) {
	// Billy Bear master 16x32 poses (SP0: #=black, B=brown, C=cream snout/belly/hat-band)
	billyWalk1 := parseSprite16x32([32]string{
		"................",
		"................",
		".....######.....",
		"....#BBBBBB#....",
		"...#CCCCCCCC#...",
		"..############..",
		"..##BBBBBBBB##..",
		"..#BB#BBBB#BB#..",
		"..#BBBBBBBBBB#..",
		"..#BB#CCCC#BB#..",
		"..#BBC#CC#CBB#..",
		"...#BBCCCCBB#...",
		"....########....",
		"...#BBBBBBBB#...",
		"..#BBCCCCCCBB#..",
		".#BBBCCCCCCBBB#.",
		".#BBCCCCCCCCBB#.",
		".#BBCCCCCCCCBB#.",
		".#BBBCCCCCCBBB#.",
		"..#BBCCCCCCBB#..",
		"..#BBBBBBBBBB#..",
		"...#BBBBBBBB#...",
		"...#BBB##BBB#...",
		"...#BB#..#BB#...",
		"..#BBB#..#BBB#..",
		"..#BBB#...#BB#..",
		"..####....#BB#..",
		"..........####..",
		"................",
		"................",
		"................",
		"................",
	})

	billyWalk2 := parseSprite16x32([32]string{
		"................",
		"................",
		".....######.....",
		"....#BBBBBB#....",
		"...#CCCCCCCC#...",
		"..############..",
		"..##BBBBBBBB##..",
		"..#BB#BBBB#BB#..",
		"..#BBBBBBBBBB#..",
		"..#BB#CCCC#BB#..",
		"..#BBC#CC#CBB#..",
		"...#BBCCCCBB#...",
		"....########....",
		"...#BBBBBBBB#...",
		"..#BBCCCCCCBB#..",
		"..#BBCCCCCCBB#..",
		".#BBBCCCCCCBBB#.",
		".#BBCCCCCCCCBB#.",
		".#BBBCCCCCCBBB#.",
		"..#BBCCCCCCBB#..",
		"..#BBBBBBBBBB#..",
		"...#BBBBBBBB#...",
		"...#BBB##BBB#...",
		"...#BB#..#BB#...",
		"...#BB#..#BBB#..",
		"..#BB#....####..",
		"..####..........",
		"................",
		"................",
		"................",
		"................",
		"................",
	})

	// Pose 2: Jump / Belly-Bounce (arms raised, big round cream belly!)
	billyBelly := parseSprite16x32([32]string{
		"................",
		".....######.....",
		"....#BBBBBB#....",
		"...#CCCCCCCC#...",
		"..############..",
		".###BBBBBBBB###.",
		"#BB#B#BBBB#B#BB#",
		"#BB#BBBBBBBB#BB#",
		".##BB#CCCC#BB##.",
		"...#BC#CC#CB#...",
		"...#BBCCCCBB#...",
		"..##CCCCCCCC##..",
		".#BBCCCCCCCCBB#.",
		".#BCCCCCCCCCCB#.",
		"#BBCCCCCCCCCCBB#",
		"#BBCCCCCCCCCCBB#",
		"#BBCCCCCCCCCCBB#",
		".#BBCCCCCCCCBB#.",
		".#BBBCCCCCCBBB#.",
		"..#BBBBBBBBBB#..",
		"..#BBB####BBB#..",
		".#BBB#....#BBB#.",
		".####......####.",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	})

	// Pose 3: Frying-Pan Swing (leaning forward!)
	billyPan := parseSprite16x32([32]string{
		"................",
		"................",
		"......######....",
		".....#BBBBBB#...",
		"....#CCCCCCCC#..",
		"...############.",
		"...##BBBBBBBB##.",
		"...#BB#BBBB#BB#.",
		"...#BBBBBBBBBB#.",
		"...#BB#CCCC#BB#.",
		"....#BC#CC#CB#..",
		"....#BBCCCCBB#..",
		"....#########...",
		"...#BBBBBBBB##..",
		"..#BBCCCCCCBBB#.",
		"..#BBCCCCCCBBBB#",
		"..#BBCCCCCCBB##.",
		"..#BBBCCCCBBB#..",
		"...#BBBBBBBB#...",
		"...#BBBBBBBB#...",
		"...#BBB##BBB#...",
		"..#BBB#..#BBB#..",
		"..#BB#....#BB#..",
		"..####....####..",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	})

	// Pose 4: Upside-down Map Idle (holding big cream map!)
	billyMap := parseSprite16x32([32]string{
		"................",
		"................",
		".....######.....",
		"....#BBBBBB#....",
		"...#CCCCCCCC#...",
		"..############..",
		"..##BBBBBBBB##..",
		"..#BB#BBBB#BB#..",
		"..#BBBBBBBBBB#..",
		"..#BB#CCCC#BB#..",
		".##############.",
		".#CCCCCCCCCCCC#.",
		".#CC#CCC##CCCC#.",
		".#CCC#C#CC#CCC#.",
		".#CC###CCCC#CC#.",
		".#CCCCC##CCCCC#.",
		".#CCCCCCCCCCCC#.",
		".##############.",
		"..#BBCCCCCCBB#..",
		"..#BBBBBBBBBB#..",
		"...#BBBBBBBB#...",
		"...#BBB##BBB#...",
		"...#BB#..#BB#...",
		"...#BB#..#BB#...",
		"..####....####..",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	})

	// Pose 5: Hat-Pop Hurt (tiny explorer hat popped up into the air!)
	billyHurt := parseSprite16x32([32]string{
		".....######.....",
		"....#BBBBBB#....",
		"...#CCCCCCCC#...",
		"..############..",
		"................",
		"................",
		"..##........##..",
		".#BB########BB#.",
		".#BBBBBBBBBBBB#.",
		".#BB#C#BB#C#BB#.",
		".#BBBB#CC#BBBB#.",
		"..#BBC#CC#CBB#..",
		"...#BBCCCCBB#...",
		"..#BBBBBBBBBB#..",
		".#BBBCCCCCCBBB#.",
		".#BBCCCCCCCCBB#.",
		".#BBBCCCCCCBBB#.",
		"..#BBCCCCCCBB#..",
		"..#BBBBBBBBBB#..",
		"...#BBB##BBB#...",
		"..#BBB#..#BBB#..",
		"..####....####..",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	})

	// Shift Billy's poses down so feet rest at row 31!
	shiftBottom := func(src [32][16]uint8) [32][16]uint8 {
		maxY := 0
		for y := 0; y < 32; y++ {
			for x := 0; x < 16; x++ {
				if src[y][x] != 0 {
					maxY = y
				}
			}
		}
		dy := 31 - maxY
		if dy <= 0 {
			return src
		}
		var out [32][16]uint8
		for y := 0; y+dy < 32; y++ {
			out[y+dy] = src[y]
		}
		return out
	}

	billyPoses := [6][32][16]uint8{
		shiftBottom(billyWalk1),
		shiftBottom(billyWalk2),
		shiftBottom(billyBelly),
		shiftBottom(billyPan),
		shiftBottom(billyMap),
		shiftBottom(billyHurt),
	}

	scales := [8]float64{0.44, 0.52, 0.60, 0.68, 0.76, 0.84, 0.92, 1.00}
	for si, sc := range scales {
		bankOff := (SpriteBankBillyBase + si) * 1024
		bank := chr[bankOff : bankOff+1024]
		for pi, pose := range billyPoses {
			scaled := scaleSprite16x32(pose, sc)
			write16x32To8x16Bank(bank, pi*8, scaled)
		}
	}

	// Sterling Fox master 16x32 poses (SP2: #=black, B=fox red-orange, C=white cheek/ascot/tail)
	foxWalk1 := shiftBottom(parseSprite16x32([32]string{
		"................",
		"..##........##..",
		".#BB#......#BB#.",
		".#BCB#....#BCB#.",
		".#BBBB####BBBB#.",
		"..#BBBBBBBBBB#..",
		"..#BB#BBBB#BB#..",
		"..#BBBBBBBBBB#..",
		"..#CCBBBBBBCC#..",
		"...#CCCCCCCC#...",
		"....###CC###....",
		"...#BBCCCCBB#...",
		"..#BBBCCCCBBB#..",
		"..#BBBBBBBBBB#..",
		".#BB#BBBBBB#BB#.",
		".#BB#BBBBBB#BB#.",
		"..##.#BBBB#.##..",
		".....#BBBB#.....",
		"....#BB##BB#....",
		"...#BB#..#BB#...",
		"...###....###...",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}))

	foxWalk2 := shiftBottom(parseSprite16x32([32]string{
		"................",
		"..##........##..",
		".#BB#......#BB#.",
		".#BCB#....#BCB#.",
		".#BBBB####BBBB#.",
		"..#BBBBBBBBBB#..",
		"..#BB#BBBB#BB#..",
		"..#BBBBBBBBBB#..",
		"..#CCBBBBBBCC#..",
		"...#CCCCCCCC#...",
		"....###CC###....",
		"...#BBCCCCBB#...",
		"..#BBBCCCCBBB#..",
		"..#BBBBBBBBBB#..",
		"..#BBBBBBBBBB#..",
		"..#BB#BBBB#BB#..",
		"...##.#BB#.##...",
		".....#BBBB#.....",
		"....#BB##BB#....",
		"....#B#..#B#....",
		"....##....##....",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}))

	foxBonk := shiftBottom(parseSprite16x32([32]string{
		"...#..#..#..#...",
		"....CC....CC....",
		"..##........##..",
		".#BB#......#BB#.",
		".#BBBB####BBBB#.",
		"..#B#CBBBB#CB#..",
		"..#BBBBBBBBBB#..",
		"..#CCBBBBBBCC#..",
		"...#CCCCCCCC#...",
		"....########....",
		"..#BBBBBBBBBB#..",
		".#BBBCCCCCCBBB#.",
		".#BBBBBBBBBBBB#.",
		"..##BBBBBBBB##..",
		"....#BB##BB#....",
		"...#BB#..#BB#...",
		"...###....###...",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
		"................",
	}))

	foxPoses := [3][32][16]uint8{foxWalk1, foxWalk2, foxBonk}
	for si, sc := range scales {
		bankOff := (SpriteBankFoxBase + si) * 1024
		bank := chr[bankOff : bankOff+1024]
		for pi, pose := range foxPoses {
			scaled := scaleSprite16x32(pose, sc)
			write16x32To8x16Bank(bank, pi*8, scaled)
		}
	}

	// Bank $F0: Golden Honeycombs (4 scales x 2 frames = tiles $00..$0F within bank $F0, i.e., $80..$8F)
	// Ground Shadows (4 sizes = tiles $10..$17 within bank $F0, i.e., $90..$97)
	// Sparkle/Bonk Star (tiles $18..$1B within bank $F0, i.e., $98..$9B)
	itemsBank := chr[SpriteBankItems*1024 : (SpriteBankItems+1)*1024]

	write8x16 := func(bank []byte, tIdx int, art [16]string) {
		var top, bot [8][8]uint8
		for y := 0; y < 16; y++ {
			for x := 0; x < 8 && x < len(art[y]); x++ {
				var c uint8
				switch art[y][x] {
				case '#':
					c = 1
				case 'B':
					c = 2
				case 'C':
					c = 3
				}
				if y < 8 {
					top[y][x] = c
				} else {
					bot[y-8][x] = c
				}
			}
		}
		encodeTile(bank[tIdx*16:], top)
		encodeTile(bank[(tIdx+1)*16:], bot)
	}

	// Golden Honeycomb at 4 scales (far..near), frame 0 & frame 1 (bobbing + glint)
	honeySmall0 := [16]string{
		"........", "........", "........", "........",
		"........", "........", "...##...", "..#CB#..",
		".#CCBB#.", "..#BB#..", "...##...", "........",
		"........", "........", "........", "........",
	}
	honeySmall1 := [16]string{
		"........", "........", "........", "........",
		"........", "...##...", "..#CC#..", ".#CBCB#.",
		"..#BB#..", "...##...", "........", "........",
		"........", "........", "........", "........",
	}
	honeyMed0 := [16]string{
		"........", "........", "........", "........",
		"..####..", ".#CCBB#.", "#CB#CBB#", "#CCBB#B#",
		".#BBBB#.", "..####..", "........", "........",
		"........", "........", "........", "........",
	}
	honeyMed1 := [16]string{
		"........", "........", "........", "..####..",
		".#CCCB#.", "#CC#CBB#", "#CB#CBB#", ".#BBBB#.",
		"..####..", "........", "........", "........",
		"........", "........", "........", "........",
	}
	honeyBig0 := [16]string{
		"........", "........", "..####..", ".#CCCB#.",
		"#CC#CBB#", "#C#CCB#B", "#CC#CBB#", "#B#CCB#B",
		".#BBBB#.", "..####..", "........", "........",
		"........", "........", "........", "........",
	}
	honeyBig1 := [16]string{
		"........", "..####..", ".#CCCC#.", "#CC#CCB#",
		"#C#CCC#B", "#CC#CBB#", "#B#CCB#B", ".#BBBB#.",
		"..####..", "........", "........", "........",
		"........", "........", "........", "........",
	}
	write8x16(itemsBank, 0x00, honeySmall0)
	write8x16(itemsBank, 0x02, honeySmall1)
	write8x16(itemsBank, 0x04, honeyMed0)
	write8x16(itemsBank, 0x06, honeyMed1)
	write8x16(itemsBank, 0x08, honeyBig0)
	write8x16(itemsBank, 0x0A, honeyBig1)
	write8x16(itemsBank, 0x0C, honeyBig0)
	write8x16(itemsBank, 0x0E, honeyBig1)

	// Ground shadows (4 sizes, color 1 = black oval near bottom of 8x16 sprite)
	shadowArts := [4][16]string{
		{
			"........", "........", "........", "........",
			"........", "........", "........", "........",
			"........", "........", "........", "........",
			"........", "..####..", "..####..", "........",
		},
		{
			"........", "........", "........", "........",
			"........", "........", "........", "........",
			"........", "........", "........", "........",
			"..####..", ".######.", "..####..", "........",
		},
		{
			"........", "........", "........", "........",
			"........", "........", "........", "........",
			"........", "........", "........", ".######.",
			"########", "########", ".######.", "........",
		},
		{
			"........", "........", "........", "........",
			"........", "........", "........", "........",
			"........", "........", ".######.", "########",
			"########", "########", ".######.", "........",
		},
	}
	for i, sa := range shadowArts {
		write8x16(itemsBank, 0x10+i*2, sa)
	}

	// Sparkle / Bonk Star
	write8x16(itemsBank, 0x18, [16]string{
		"........", "........", "...C....", "..CCC...",
		".C#C#C..", "CC###CC.", ".C#C#C..", "..CCC...",
		"...C....", "........", "........", "........",
		"........", "........", "........", "........",
	})

	// Bank $F1: Forest Critter (cheeky raccoon in SP3: #=black, B=grey, C=white) + Frying Pan overlay!
	critBank := chr[SpriteBankCritters*1024 : (SpriteBankCritters+1)*1024]
	critter0 := [16]string{
		"........", "........", ".#....#.", "#B####B#",
		"#B#CC#B#", "#B####B#", ".#BBBB#.", "#BBBBBB#",
		"#BCBBBC#", "#BBBBBB#", ".#BBBB#.", ".#B##B#.",
		".##..##.", "........", "........", "........",
	}
	critter1 := [16]string{
		"........", "........", ".#....#.", "#B####B#",
		"#B#CC#B#", "#B####B#", ".#BBBB#.", "#BBBBBB#",
		"#BCBBBC#", "#BBBBBB#", ".#BBBB#.", "..#BB#..",
		"..####..", "........", "........", "........",
	}
	critterSmall := [16]string{
		"........", "........", "........", "........",
		"........", "..####..", ".#B##B#.", ".#BBBB#.",
		".#BBBB#.", "..####..", "..#..#..", "........",
		"........", "........", "........", "........",
	}
	write8x16(critBank, 0x00, critterSmall)
	write8x16(critBank, 0x02, critterSmall)
	write8x16(critBank, 0x04, critter0)
	write8x16(critBank, 0x06, critter1)

	// Cast-Iron Frying Pan swing overlay (SP3: #=black cast-iron, B=grey metallic, C=bright sheen!)
	panArt := [16]string{
		"........", "........", "........", "........",
		"........", "...####.", "..#BBBB#", ".#BCCBB#",
		"###BBBB#", "###BBBB#", "..#BBBB#", "...####.",
		"........", "........", "........", "........",
	}
	write8x16(critBank, 0x18, panArt)

	// Bank $F2: Outlined 8x16 HUD sprites (mapped at $5124 -> OAM tile IDs $01..$3F odd)
	// Tile slots (each 8x16 uses 2 tiles: 0x00, 0x02, ... -> OAM tile = slot | 1):
	//   0x00..0x12: digits '0'..'9' (SP3: #=black outline, C=crisp white fill)
	//   0x14: '/' slash
	//   0x16: Golden Honeycomb HUD icon (SP1: #=black, B=gold, C=yellow)
	//   0x18: Filled Red Heart HUD icon (SP2: #=black, B=red, C=white shine)
	//   0x1A: Empty Heart HUD icon (SP3: #=black, B=grey)
	//   0x1C: '!' exclamation
	hudBank := chr[SpriteBankHUD*1024 : (SpriteBankHUD+1)*1024]
	hudGlyph := func(slot int, rows [8]string) {
		var art [16]string
		// Top 4 rows empty, rows 4..11 = glyph with 1px black outline, bottom 4 rows empty
		var grid [16][8]byte
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if rows[y][x] == '#' {
					grid[4+y][x] = 'C'
				}
			}
		}
		// Add 1px black outline around every 'C' pixel
		for y := 3; y <= 12; y++ {
			for x := 0; x < 8; x++ {
				if grid[y][x] != 0 {
					continue
				}
				near := false
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						ny, nx := y+dy, x+dx
						if ny >= 0 && ny < 16 && nx >= 0 && nx < 8 && grid[ny][nx] == 'C' {
							near = true
						}
					}
				}
				if near {
					grid[y][x] = '#'
				}
			}
		}
		for y := 0; y < 16; y++ {
			row := make([]byte, 8)
			for x := 0; x < 8; x++ {
				if grid[y][x] == 0 {
					row[x] = '.'
				} else {
					row[x] = grid[y][x]
				}
			}
			art[y] = string(row)
		}
		write8x16(hudBank, slot, art)
	}

	digits := [10][8]string{
		{"..####..", ".##..##.", ".##..##.", ".##..##.", ".##..##.", ".##..##.", "..####..", "........"}, // 0
		{"...##...", "..###...", "...##...", "...##...", "...##...", "...##...", "..####..", "........"}, // 1
		{"..####..", ".##..##.", ".....##.", "...###..", "..##....", ".##.....", ".######.", "........"}, // 2
		{"..####..", ".##..##.", ".....##.", "...###..", ".....##.", ".##..##.", "..####..", "........"}, // 3
		{"....##..", "...###..", "..####..", ".##.##..", ".######.", "....##..", "....##..", "........"}, // 4
		{".######.", ".##.....", ".#####..", ".....##.", ".....##.", ".##..##.", "..####..", "........"}, // 5
		{"..####..", ".##.....", ".#####..", ".##..##.", ".##..##.", ".##..##.", "..####..", "........"}, // 6
		{".######.", ".....##.", "....##..", "...##...", "..##....", "..##....", "..##....", "........"}, // 7
		{"..####..", ".##..##.", ".##..##.", "..####..", ".##..##.", ".##..##.", "..####..", "........"}, // 8
		{"..####..", ".##..##.", ".##..##.", "..#####.", ".....##.", ".##..##.", "..####..", "........"}, // 9
	}
	for i, d := range digits {
		hudGlyph(i*2, d)
	}
	hudGlyph(0x14, [8]string{".....##.", "....##..", "...##...", "..##....", ".##.....", ".#......", "........", "........"})
	hudGlyph(0x1C, [8]string{"...##...", "...##...", "...##...", "...##...", "...##...", "........", "...##...", "........"})

	// Honeycomb HUD icon (slot 0x16)
	write8x16(hudBank, 0x16, [16]string{
		"........", "........", "........", "..####..",
		".#CCCB#.", "#CC#CBB#", "#C#CCB#B", "#CC#CBB#",
		".#BBBB#.", "..####..", "........", "........",
		"........", "........", "........", "........",
	})
	// Filled Red Heart HUD icon (slot 0x18)
	write8x16(hudBank, 0x18, [16]string{
		"........", "........", "........", ".##..##.",
		"#CB##BB#", "#BBBBBB#", "#BBBBBB#", ".#BBBB#.",
		"..#BB#..", "...##...", "........", "........",
		"........", "........", "........", "........",
	})
	// Empty Heart HUD icon (slot 0x1A)
	write8x16(hudBank, 0x1A, [16]string{
		"........", "........", "........", ".##..##.",
		"#..##..#", "#......#", "#......#", ".#....#.",
		"..#..#..", "...##...", "........", "........",
		"........", "........", "........", "........",
	})

	// Bank $F3: Outlined 8x16 Banner letters (mapped at $5125 -> OAM tile IDs $41..$7F odd)
	// Slots: 0x00=B, 0x02=I, 0x04=L, 0x06=Y, 0x08=3, 0x0A=D, 0x0C=S, 0x0E=T, 0x10=A, 0x12=R,
	//        0x14=W, 0x16=N, 0x18=O, 0x1A=U, 0x1C=!, 0x1E=P, 0x20=E
	banBank := chr[SpriteBankBanner*1024 : (SpriteBankBanner+1)*1024]
	banGlyph := func(slot int, rows [8]string) {
		var art [16]string
		var grid [16][8]byte
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if rows[y][x] == '#' {
					grid[4+y][x] = 'C'
				}
			}
		}
		for y := 3; y <= 12; y++ {
			for x := 0; x < 8; x++ {
				if grid[y][x] != 0 {
					continue
				}
				near := false
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						ny, nx := y+dy, x+dx
						if ny >= 0 && ny < 16 && nx >= 0 && nx < 8 && grid[ny][nx] == 'C' {
							near = true
						}
					}
				}
				if near {
					grid[y][x] = '#'
				}
			}
		}
		for y := 0; y < 16; y++ {
			row := make([]byte, 8)
			for x := 0; x < 8; x++ {
				if grid[y][x] == 0 {
					row[x] = '.'
				} else {
					row[x] = grid[y][x]
				}
			}
			art[y] = string(row)
		}
		write8x16(banBank, slot, art)
	}
	banLetters := map[int][8]string{
		0x00: {".#####..", ".##..##.", ".##..##.", ".#####..", ".##..##.", ".##..##.", ".#####..", "........"}, // B
		0x02: {"..####..", "...##...", "...##...", "...##...", "...##...", "...##...", "..####..", "........"}, // I
		0x04: {".##.....", ".##.....", ".##.....", ".##.....", ".##.....", ".##.....", ".######.", "........"}, // L
		0x06: {".##..##.", ".##..##.", "..####..", "...##...", "...##...", "...##...", "...##...", "........"}, // Y
		0x08: {"..####..", ".##..##.", ".....##.", "...###..", ".....##.", ".##..##.", "..####..", "........"}, // 3
		0x0A: {".#####..", ".##..##.", ".##..##.", ".##..##.", ".##..##.", ".##..##.", ".#####..", "........"}, // D
		0x0C: {"..####..", ".##..##.", ".##.....", "..####..", ".....##.", ".##..##.", "..####..", "........"}, // S
		0x0E: {".######.", "...##...", "...##...", "...##...", "...##...", "...##...", "...##...", "........"}, // T
		0x10: {"..####..", ".##..##.", ".##..##.", ".######.", ".##..##.", ".##..##.", ".##..##.", "........"}, // A
		0x12: {".#####..", ".##..##.", ".##..##.", ".#####..", ".##.##..", ".##..##.", ".##..##.", "........"}, // R
		0x14: {".##..##.", ".##..##.", ".##..##.", ".######.", ".######.", ".##..##.", ".##..##.", "........"}, // W
		0x16: {".##..##.", ".###.##.", ".######.", ".######.", ".##.###.", ".##..##.", ".##..##.", "........"}, // N
		0x18: {"..####..", ".##..##.", ".##..##.", ".##..##.", ".##..##.", ".##..##.", "..####..", "........"}, // O
		0x1A: {".##..##.", ".##..##.", ".##..##.", ".##..##.", ".##..##.", ".##..##.", "..####..", "........"}, // U
		0x1C: {"...##...", "...##...", "...##...", "...##...", "...##...", "........", "...##...", "........"}, // !
		0x1E: {".#####..", ".##..##.", ".##..##.", ".#####..", ".##.....", ".##.....", ".##.....", "........"}, // P
		0x20: {".######.", ".##.....", ".##.....", ".#####..", ".##.....", ".##.....", ".######.", "........"}, // E
	}
	for slot, rows := range banLetters {
		banGlyph(slot, rows)
	}
}
