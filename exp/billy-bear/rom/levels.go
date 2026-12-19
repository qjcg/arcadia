package rom

import "fmt"

const (
	StageWidth  = 64 // metatile columns (1024 px = 4 NES screens)
	StageHeight = 15 // metatile rows (240 px)
	NumStages   = 4
	MaxEnemies  = 6
	MaxPickups  = 6
)

// Metatile IDs
const (
	MT_EMPTY    = 0
	MT_GROUND   = 1 // solid top
	MT_FILL     = 2 // solid fill
	MT_PLATFORM = 3 // solid ledge
	MT_CRATE    = 4 // solid crate/block
	MT_SPIKE    = 5 // hazard (belly-bounceable!)
	MT_TREE     = 6 // decorative tree/pillar
	MT_CLOUD    = 7 // decorative cloud
	MT_BUSH     = 8 // decorative bush
	MT_DRIP     = 9 // decorative waterfall/honey drip
	MT_GOAL     = 10 // stage goal flag / honeycomb altar
)

// Enemy types
const (
	EN_NONE     = 0
	EN_SQUIRREL = 1 // patrols + throws acorns
	EN_BADGER   = 2 // brisk ground patrol
	EN_BEE      = 3 // hovering sine-wave flyer
	EN_STERLING = 4 // Sterling Fox rival/boss (3 HP)
)

// Pickup types
const (
	PK_NONE      = 0
	PK_HONEYCOMB = 1
	PK_HEART     = 2
)

type EnemySpawn struct {
	Type byte
	X    uint16 // pixel X (0..1008)
	Y    byte   // pixel Y (0..224)
}

type PickupSpawn struct {
	Type byte
	X    uint16
	Y    byte
}

type StageDef struct {
	Name    string
	Icy     byte
	Palette [32]byte // 16 BG + 16 Sprite
	Grid    [StageHeight]string
	Enemies [MaxEnemies]EnemySpawn
	Pickups [MaxPickups]PickupSpawn
}

// Common sprite palettes shared across all stages:
// Pal 0: Billy Bear (dark brown $07, warm brown $17, tan/hat $37)
// Pal 1: Frying pan & Gold Honeycomb (black $0F, gold $28, white $30)
// Pal 2: Enemies (black $0F, rusty orange $16, amber $27)
// Pal 3: Sterling Fox & Hearts (black $0F, crimson $16, white $30)
func makePalette(bg [16]byte) [32]byte {
	var p [32]byte
	copy(p[0:16], bg[:])
	spr := [16]byte{
		bg[0], 0x07, 0x17, 0x37, // Pal 0: Billy Bear
		bg[0], 0x0F, 0x28, 0x30, // Pal 1: Pan / Gold
		bg[0], 0x0F, 0x16, 0x27, // Pal 2: Squirrels / Badgers / Bees
		bg[0], 0x0F, 0x16, 0x30, // Pal 3: Sterling Fox / Hearts
	}
	copy(p[16:32], spr[:])
	return p
}

// Stages defines all 4 stages of Billy Bear's quest for the Golden Honeycomb.
// Legend:
//   . = sky/empty, G = ground top, # = ground fill, = = platform, B = crate
//   ^ = spikes/thorns (belly-bounce!), T = tree/pillar, C = cloud, w = bush
//   W = waterfall/honey drip, F = goal flag
var Stages = [NumStages]StageDef{
	// =========================================================================
	// STAGE 1: TRAILHEAD WOODS
	// =========================================================================
	{
		Name: "STAGE 1: TRAILHEAD WOODS",
		Icy:  0,
		Palette: makePalette([16]byte{
			0x21, 0x09, 0x1A, 0x2A, // BG0: lush forest green
			0x21, 0x07, 0x17, 0x27, // BG1: warm wood platforms & crates
			0x21, 0x0F, 0x16, 0x38, // BG2: thorns & golden goal flag
			0x21, 0x11, 0x21, 0x30, // BG3: crisp clouds & text
		}),
		Grid: [StageHeight]string{
			"................................................................",
			"................................................................",
			"....C..........C............C..............C.............C......",
			"................................................................",
			"................................................................",
			"................................................................",
			"................................................................",
			"......................===......................===..............",
			"................................................................",
			"...........===..................===.............................",
			"..........................................===.............B.....",
			".....T...........T.........T...................T.........BB..F..",
			"..w..T..B....w...T....w....T...B.....w.........T....w...BBB..F..",
			"GGGGGGGGGGG..GGGGGGGGGGGG..GGGGGGGG..GGGGGGGGGGGGGGGGGGGGGGGGGGG",
			"###########..############..########..###########################",
		},
		Enemies: [MaxEnemies]EnemySpawn{
			{Type: EN_SQUIRREL, X: 220, Y: 192},
			{Type: EN_BADGER, X: 400, Y: 192},
			{Type: EN_SQUIRREL, X: 560, Y: 192},
			{Type: EN_BADGER, X: 700, Y: 192},
			{Type: EN_SQUIRREL, X: 820, Y: 192},
			{Type: EN_NONE},
		},
		Pickups: [MaxPickups]PickupSpawn{
			{Type: PK_HONEYCOMB, X: 184, Y: 128},
			{Type: PK_HONEYCOMB, X: 360, Y: 96},
			{Type: PK_HEART, X: 520, Y: 128},
			{Type: PK_HONEYCOMB, X: 688, Y: 144},
			{Type: PK_HONEYCOMB, X: 760, Y: 96},
			{Type: PK_HONEYCOMB, X: 904, Y: 144},
		},
	},
	// =========================================================================
	// STAGE 2: SUNKEN TEMPLE
	// =========================================================================
	{
		Name: "STAGE 2: SUNKEN TEMPLE",
		Icy:  0,
		Palette: makePalette([16]byte{
			0x02, 0x07, 0x17, 0x27, // BG0: sandstone temple blocks
			0x02, 0x09, 0x19, 0x29, // BG1: mossy stone ledges
			0x02, 0x0F, 0x28, 0x38, // BG2: spikes & golden altar
			0x02, 0x12, 0x22, 0x30, // BG3: temple water & text
		}),
		Grid: [StageHeight]string{
			"................................................................",
			"................................................................",
			".......W...........W..............W.............W...............",
			".......W...........W..............W.............W...............",
			"................................................................",
			"................................................................",
			"................................................................",
			"..................====...................====...................",
			"................................................................",
			"..........===.................===...............................",
			"..................................................===...........",
			"....T.........B........T.............T.......B............T..F..",
			"....T.........B..^^^...T....^^^......T.......B..^^^.......T..F..",
			"GGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG..GGGGGGGGGGGGGGGGGGGGGGGGGGGGGG",
			"################################..##############################",
		},
		Enemies: [MaxEnemies]EnemySpawn{
			{Type: EN_BADGER, X: 200, Y: 192},
			{Type: EN_SQUIRREL, X: 360, Y: 192},
			{Type: EN_BEE, X: 490, Y: 140},
			{Type: EN_BADGER, X: 640, Y: 192},
			{Type: EN_SQUIRREL, X: 810, Y: 192},
			{Type: EN_NONE},
		},
		Pickups: [MaxPickups]PickupSpawn{
			{Type: PK_HONEYCOMB, X: 176, Y: 128},
			{Type: PK_HONEYCOMB, X: 296, Y: 144},
			{Type: PK_HEART, X: 488, Y: 128},
			{Type: PK_HONEYCOMB, X: 688, Y: 96},
			{Type: PK_HONEYCOMB, X: 776, Y: 144},
			{Type: PK_HONEYCOMB, X: 880, Y: 144},
		},
	},
	// =========================================================================
	// STAGE 3: MT. SLIPPERY (Icy physics!)
	// =========================================================================
	{
		Name: "STAGE 3: MT. SLIPPERY",
		Icy:  1,
		Palette: makePalette([16]byte{
			0x2C, 0x11, 0x21, 0x30, // BG0: frosty snow & ice ground
			0x2C, 0x0C, 0x1C, 0x3C, // BG1: crystal ice platforms
			0x2C, 0x0F, 0x16, 0x38, // BG2: icicles & golden flag
			0x2C, 0x11, 0x2C, 0x30, // BG3: alpine clouds & text
		}),
		Grid: [StageHeight]string{
			"................................................................",
			"................................................................",
			"...C...........C...........C.............C.............C........",
			"................................................................",
			"................................................................",
			"................................................................",
			"................................................................",
			".........................====.................====..............",
			"................................................................",
			"............====....................====........................",
			".........................................................===....",
			"......T............T.........T................T..............F..",
			"......T....^^......T....B....T......^^........T....^^........F..",
			"GGGGGGGGGGGGGGGG..GGGGGGGGG..GGGGGGGGGGGGGG..GGGGGGGGGGGGGGGGGGG",
			"################..#########..##############..###################",
		},
		Enemies: [MaxEnemies]EnemySpawn{
			{Type: EN_BADGER, X: 230, Y: 192},
			{Type: EN_BEE, X: 360, Y: 136},
			{Type: EN_BADGER, X: 520, Y: 192},
			{Type: EN_BEE, X: 670, Y: 132},
			{Type: EN_SQUIRREL, X: 810, Y: 192},
			{Type: EN_NONE},
		},
		Pickups: [MaxPickups]PickupSpawn{
			{Type: PK_HONEYCOMB, X: 208, Y: 128},
			{Type: PK_HONEYCOMB, X: 416, Y: 96},
			{Type: PK_HEART, X: 592, Y: 128},
			{Type: PK_HONEYCOMB, X: 736, Y: 96},
			{Type: PK_HONEYCOMB, X: 856, Y: 144},
			{Type: PK_HONEYCOMB, X: 912, Y: 128},
		},
	},
	// =========================================================================
	// STAGE 4: THE HIVE CITADEL (+ Sterling Fox showdown!)
	// =========================================================================
	{
		Name: "STAGE 4: HIVE CITADEL",
		Icy:  0,
		Palette: makePalette([16]byte{
			0x08, 0x18, 0x28, 0x38, // BG0: golden honeycomb walls
			0x08, 0x07, 0x17, 0x27, // BG1: amber honey ledges
			0x08, 0x0F, 0x16, 0x30, // BG2: stingers & white trim
			0x08, 0x18, 0x28, 0x30, // BG3: honey waterfalls & text
		}),
		Grid: [StageHeight]string{
			"................................................................",
			"................................................................",
			"......W............W..............W..............W..............",
			"......W............W..............W..............W..............",
			"......W............W..............W..............W..............",
			"................................................................",
			"................................................................",
			"..................===..................===......................",
			"................................................................",
			"..........===.................===.................===...........",
			"................................................................",
			".............................................................F..",
			"....B.....^^......B....^^.........B.......................B..F..",
			"GGGGGGGGGGGGGGG..GGGGGGGGGGGGGGG..GGGGGGGGGGGGGGGGGGGGGGGGGGGGGG",
			"###############..###############..##############################",
		},
		Enemies: [MaxEnemies]EnemySpawn{
			{Type: EN_BEE, X: 220, Y: 140},
			{Type: EN_BEE, X: 380, Y: 132},
			{Type: EN_SQUIRREL, X: 520, Y: 192},
			{Type: EN_BEE, X: 640, Y: 140},
			{Type: EN_STERLING, X: 860, Y: 192}, // Sterling Fox final showdown!
			{Type: EN_NONE},
		},
		Pickups: [MaxPickups]PickupSpawn{
			{Type: PK_HONEYCOMB, X: 176, Y: 128},
			{Type: PK_HONEYCOMB, X: 304, Y: 96},
			{Type: PK_HEART, X: 496, Y: 128},
			{Type: PK_HONEYCOMB, X: 624, Y: 96},
			{Type: PK_HEART, X: 744, Y: 144},
			{Type: PK_HONEYCOMB, X: 816, Y: 128},
		},
	},
}

// EncodeStageColumns encodes a stage grid into column-major order (64 * 15 = 960 bytes).
func EncodeStageColumns(s StageDef) []byte {
	out := make([]byte, StageWidth*StageHeight)
	for row := range StageHeight {
		line := s.Grid[row]
		if len(line) != StageWidth {
			panic(fmt.Sprintf("stage %q row %d has len %d, want %d", s.Name, row, len(line), StageWidth))
		}
		for col := range StageWidth {
			var mt byte
			switch line[col] {
			case '.':
				mt = MT_EMPTY
			case 'G':
				mt = MT_GROUND
			case '#':
				mt = MT_FILL
			case '=':
				mt = MT_PLATFORM
			case 'B':
				mt = MT_CRATE
			case '^':
				mt = MT_SPIKE
			case 'T':
				mt = MT_TREE
			case 'C':
				mt = MT_CLOUD
			case 'w':
				mt = MT_BUSH
			case 'W':
				mt = MT_DRIP
			case 'F':
				mt = MT_GOAL
			default:
				panic(fmt.Sprintf("stage %q unknown tile %q at (%d,%d)", s.Name, line[col], col, row))
			}
			out[col*StageHeight+row] = mt
		}
	}
	return out
}
