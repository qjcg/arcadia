package rom

import (
	"fmt"
	"math"
	"sort"
)

// Standard 2C02 NTSC NES RGB palette (64 entries).
var nesRGB = [64][3]uint8{
	{84, 84, 84}, {0, 30, 116}, {8, 16, 144}, {48, 0, 136},
	{68, 0, 100}, {92, 0, 48}, {84, 4, 0}, {60, 24, 0},
	{32, 42, 0}, {8, 58, 0}, {0, 64, 0}, {0, 60, 0},
	{0, 50, 60}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0},

	{152, 150, 152}, {8, 76, 196}, {48, 50, 236}, {92, 30, 228},
	{136, 20, 176}, {160, 20, 100}, {152, 34, 32}, {120, 60, 0},
	{84, 90, 0}, {40, 114, 0}, {8, 124, 0}, {0, 118, 40},
	{0, 102, 120}, {0, 0, 0}, {0, 0, 0}, {0, 0, 0},

	{236, 238, 236}, {76, 154, 236}, {120, 124, 236}, {176, 98, 236},
	{228, 84, 236}, {236, 88, 180}, {236, 106, 100}, {212, 136, 32},
	{160, 170, 0}, {116, 196, 0}, {76, 208, 32}, {56, 204, 108},
	{56, 180, 204}, {60, 60, 60}, {0, 0, 0}, {0, 0, 0},

	{236, 238, 236}, {168, 204, 236}, {188, 188, 236}, {212, 178, 236},
	{236, 174, 236}, {236, 174, 212}, {236, 180, 176}, {228, 196, 144},
	{204, 210, 120}, {180, 222, 120}, {168, 226, 144}, {152, 226, 180},
	{160, 214, 228}, {160, 162, 160}, {0, 0, 0}, {0, 0, 0},
}

// Four MMC5 ExGraph background palettes for Honeycomb Island.
// Color 0 ($21) is shared bright sky blue; each 8x8 tile picks the best of these 4!
var BGPalettes = [4][4]uint8{
	{0x21, 0x0A, 0x1A, 0x2A}, // Pal 0: Lush Grass & Pine (deep green, vivid green, sunlit lime)
	{0x21, 0x07, 0x27, 0x37}, // Pal 1: Trail, Temple & Wood (rich brown, golden sandstone, warm cream)
	{0x21, 0x01, 0x11, 0x30}, // Pal 2: Ocean, Waterfall & Clouds (deep blue, bright blue, crisp white)
	{0x21, 0x0F, 0x16, 0x30}, // Pal 3: Tent, Rocks & HUD (black, brick red, crisp white)
}

// Four sprite palettes ($3F10-$3F1F).
var SpritePalettes = [4][4]uint8{
	{0x21, 0x0F, 0x17, 0x37}, // SP0: Billy Bear (black outline, warm bear brown, cream belly/snout)
	{0x21, 0x0F, 0x27, 0x38}, // SP1: Golden Honeycomb & Sparkle (black, amber gold, bright yellow)
	{0x21, 0x0F, 0x16, 0x30}, // SP2: Sterling Fox (black, bright fox red-orange, crisp white)
	{0x21, 0x0F, 0x00, 0x20}, // SP3: Raccoon Critter, Cast-Iron Pan & Shadow (black, dark grey, white)
}

// 4x4 Bayer ordered dithering matrix in [-0.5, +0.5].
var bayer4x4 = [4][4]float64{
	{-0.46875, 0.03125, -0.34375, 0.15625},
	{0.28125, -0.21875, 0.40625, -0.09375},
	{-0.28125, 0.21875, -0.40625, 0.09375},
	{0.46875, -0.03125, 0.34375, -0.15625},
}

// tile2bpp is an 8x8 NES 2bpp tile (16 bytes).
type tile2bpp [16]byte

// EncodedView stores the compressed nametable, ExRAM, and depth bytes for one camera angle.
type EncodedView struct {
	Tiles [PlayfieldTiles]byte // nametable tile low byte (0..255)
	ExRAM [PlayfieldTiles]byte // bits 6-7 = palette (0..3), bits 0-5 = 4KB CHR bank (1..55)
	Depth [PlayfieldTiles]byte // per-8x8-tile depth (0=nearest, 255=sky)
}

// EncodedScene holds all compressed views and the shared 2bpp CHR tile codebook.
type EncodedScene struct {
	Views     []EncodedView
	Codebook  []tile2bpp // stored starting at 4KB CHR bank 1 (max 55*256 = 14080 tiles)
	RawUnique int
}

const MaxSceneTiles = 55 * 256 // 14,080 unique tiles across 4KB banks 1..55

func colorDistSq(r1, g1, b1, r2, g2, b2 int) int {
	dr := r1 - r2
	dg := g1 - g2
	db := b1 - b2
	// Perceptual weighting (green weighted slightly higher)
	return dr*dr*2 + dg*dg*4 + db*db
}

// EncodeScene quantizes all rendered 3D views to MMC5 ExGraph tiles + shared codebook.
func EncodeScene(views []RenderedView) (*EncodedScene, error) {
	// Precompute RGB tables for the 4 BG palettes
	var palRGB [4][4][3]int
	for p := 0; p < 4; p++ {
		for c := 0; c < 4; c++ {
			rgb := nesRGB[BGPalettes[p][c]]
			palRGB[p][c] = [3]int{int(rgb[0]), int(rgb[1]), int(rgb[2])}
		}
	}

	type tileKey struct {
		bits tile2bpp
	}
	type tileRef struct {
		view int
		pos  int
		pal  uint8
	}

	// Step 1: For every 8x8 tile in every view, try all 4 BG palettes with Bayer dithering
	// and pick the palette with the lowest perceptual RGB error!
	uniqueMap := make(map[tile2bpp]int, 16384)
	var uniqueTiles []tile2bpp
	var uniqueCount []int
	var uniquePal []uint8 // representative palette for distance merging if needed

	encViews := make([]EncodedView, len(views))
	// Temporary global tile index per view position
	viewTileID := make([][]int, len(views))
	viewPal := make([][]uint8, len(views))

	const ditherAmp = 26.0

	for vi, v := range views {
		viewTileID[vi] = make([]int, PlayfieldTiles)
		viewPal[vi] = make([]uint8, PlayfieldTiles)
		copy(encViews[vi].Depth[:], v.Depth)

		for ty := 0; ty < 28; ty++ {
			for tx := 0; tx < 32; tx++ {
				bestPal := uint8(0)
				bestErr := math.MaxInt32
				var bestBits tile2bpp

				for p := uint8(0); p < 4; p++ {
					var bits tile2bpp
					errSum := 0
					for y := 0; y < 8; y++ {
						var p0, p1 byte
						py := ty*8 + y
						for x := 0; x < 8; x++ {
							px := tx*8 + x
							off := (py*ScreenW + px) * 3
							dith := int(bayer4x4[y&3][x&3] * ditherAmp)
							rr := int(v.RGB[off+0]) + dith
							gg := int(v.RGB[off+1]) + dith
							bb := int(v.RGB[off+2]) + dith

							// Find nearest color in palette p
							bestC := 0
							bestD := math.MaxInt32
							for c := 0; c < 4; c++ {
								pr := palRGB[p][c]
								d := colorDistSq(rr, gg, bb, pr[0], pr[1], pr[2])
								if d < bestD {
									bestD = d
									bestC = c
								}
							}
							// Error measured against undithered target for fair palette selection
							pr := palRGB[p][bestC]
							errSum += colorDistSq(int(v.RGB[off+0]), int(v.RGB[off+1]), int(v.RGB[off+2]), pr[0], pr[1], pr[2])
							if bestC&1 != 0 {
								p0 |= 1 << (7 - x)
							}
							if bestC&2 != 0 {
								p1 |= 1 << (7 - x)
							}
						}
						bits[y] = p0
						bits[8+y] = p1
					}
					if errSum < bestErr {
						bestErr = errSum
						bestPal = p
						bestBits = bits
					}
				}

				id, ok := uniqueMap[bestBits]
				if !ok {
					id = len(uniqueTiles)
					uniqueMap[bestBits] = id
					uniqueTiles = append(uniqueTiles, bestBits)
					uniqueCount = append(uniqueCount, 1)
					uniquePal = append(uniquePal, bestPal)
				} else {
					uniqueCount[id]++
				}
				pos := ty*32 + tx
				viewTileID[vi][pos] = id
				viewPal[vi][pos] = bestPal
			}
		}
	}

	rawUnique := len(uniqueTiles)

	// Step 2: If uniqueTiles > MaxSceneTiles, merge least-frequent tiles into nearest kept tile
	// using a fast 4x4 quadrant signature bucket to keep compression <200ms.
	remap := make([]int, rawUnique)
	for i := range remap {
		remap[i] = i
	}
	finalTiles := uniqueTiles

	if rawUnique > MaxSceneTiles {
		// Sort tile IDs by frequency descending
		order := make([]int, rawUnique)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool {
			return uniqueCount[order[i]] > uniqueCount[order[j]]
		})

		kept := order[:MaxSceneTiles]
		dropped := order[MaxSceneTiles:]

		// Build coarse 2x2-quadrant color histogram buckets for fast nearest-neighbor lookup
		buckets := make(map[uint16][]int, 2048)
		keptIdx := make([]int, rawUnique)
		finalTiles = make([]tile2bpp, MaxSceneTiles)
		for newID, oldID := range kept {
			finalTiles[newID] = uniqueTiles[oldID]
			remap[oldID] = newID
			keptIdx[oldID] = newID
			sig := tileSignature(uniqueTiles[oldID])
			buckets[sig] = append(buckets[sig], newID)
		}

		// Map each dropped tile to its closest kept tile in the same bucket (or fallback scan)
		for _, oldID := range dropped {
			t := uniqueTiles[oldID]
			sig := tileSignature(t)
			cands := buckets[sig]
			bestNew := 0
			bestD := math.MaxInt32
			if len(cands) > 0 {
				for _, nid := range cands {
					d := tileHamming(t, finalTiles[nid])
					if d < bestD {
						bestD = d
						bestNew = nid
					}
				}
			} else {
				// Sample 256 kept tiles for fast fallback
				step := MaxSceneTiles / 256
				if step < 1 {
					step = 1
				}
				for nid := 0; nid < MaxSceneTiles; nid += step {
					d := tileHamming(t, finalTiles[nid])
					if d < bestD {
						bestD = d
						bestNew = nid
					}
				}
			}
			remap[oldID] = bestNew
		}
	}

	if len(finalTiles) > MaxSceneTiles {
		return nil, fmt.Errorf("tile codebook overflow: %d > %d", len(finalTiles), MaxSceneTiles)
	}

	// Step 3: Populate EncodedView nametable and ExRAM arrays.
	// Codebook starts at 4KB CHR bank 1 (bank 0 is HUD font + UI).
	for vi := range encViews {
		for pos := 0; pos < PlayfieldTiles; pos++ {
			tid := remap[viewTileID[vi][pos]]
			bank4k := 1 + (tid >> 8) // 1..55
			tileLo := byte(tid & 0xFF)
			pal := viewPal[vi][pos] & 0x03
			encViews[vi].Tiles[pos] = tileLo
			encViews[vi].ExRAM[pos] = (pal << 6) | byte(bank4k&0x3F)
		}
	}

	return &EncodedScene{
		Views:     encViews,
		Codebook:  finalTiles,
		RawUnique: rawUnique,
	}, nil
}

// tileSignature computes a 12-bit coarse 2x2 quadrant average signature for fast bucketing.
func tileSignature(t tile2bpp) uint16 {
	var sig uint16
	for qy := 0; qy < 2; qy++ {
		for qx := 0; qx < 2; qx++ {
			sum := 0
			for y := qy * 4; y < qy*4+4; y++ {
				p0, p1 := t[y], t[8+y]
				for x := qx * 4; x < qx*4+4; x++ {
					bit := byte(1 << (7 - x))
					c := 0
					if p0&bit != 0 {
						c |= 1
					}
					if p1&bit != 0 {
						c |= 2
					}
					sum += c
				}
			}
			avg := uint16((sum + 8) / 16) // 0..3
			if avg > 3 {
				avg = 3
			}
			sig = (sig << 2) | avg
		}
	}
	return sig
}

// tileHamming computes pixel mismatch count between two 2bpp tiles.
func tileHamming(a, b tile2bpp) int {
	d := 0
	for y := 0; y < 8; y++ {
		x0 := a[y] ^ b[y]
		x1 := a[8+y] ^ b[8+y]
		diff := x0 | x1
		// popcount
		for diff != 0 {
			diff &= diff - 1
			d++
		}
	}
	return d
}
