package rom

import (
	"math"
	"runtime"
	"sync"
)

const (
	NumViews      = 16
	ScreenW       = 256
	ScreenH       = 240
	WorldW        = 512
	WorldH        = 384
	WorldCols     = WorldW / 8          // 64
	WorldRows     = WorldH / 8          // 48
	WorldTiles    = WorldCols * WorldRows // 3072
	DepthCols     = WorldW / 8          // 64
	DepthRows     = WorldH / 16         // 24 (matches 8x16 OAM sprites)
	DepthBytes    = DepthCols * DepthRows // 1536
	HeightmapSize = 64                  // 64x64 grid covering [-1, 1] x [-1, 1]

	// Shared camera constants (must match 6502 projection tables)
	CamOrbitR = 2.05
	CamY      = 1.12
	LookAtY   = 0.16
	FocalLen  = 420.0
)

// CameraPitch constants derived from CamOrbitR, CamY, LookAtY.
var (
	CamDist = math.Hypot(CamOrbitR, CamY-LookAtY) // ~2.2636
	CamCosP = CamOrbitR / CamDist                 // ~0.9056
	CamSinP = (CamY - LookAtY) / CamDist          // ~0.4241
)

type vec3 struct{ x, y, z float64 }

func (a vec3) add(b vec3) vec3    { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec3) sub(b vec3) vec3    { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec3) mul(s float64) vec3 { return vec3{a.x * s, a.y * s, a.z * s} }
func (a vec3) dot(b vec3) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec3) len() float64       { return math.Sqrt(a.x*a.x + a.y*a.y + a.z*a.z) }
func (a vec3) norm() vec3 {
	l := a.len()
	if l < 1e-9 {
		return vec3{0, 1, 0}
	}
	return vec3{a.x / l, a.y / l, a.z / l}
}
func (a vec3) cross(b vec3) vec3 {
	return vec3{
		a.y*b.z - a.z*b.y,
		a.z*b.x - a.x*b.z,
		a.x*b.y - a.y*b.x,
	}
}

func clampf(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func smoothstep(e0, e1, x float64) float64 {
	t := clampf((x-e0)/(e1-e0), 0, 1)
	return t * t * (3 - 2*t)
}

func mixf(a, b, t float64) float64 { return a*(1-t) + b*t }

func mix3(a, b vec3, t float64) vec3 {
	return vec3{mixf(a.x, b.x, t), mixf(a.y, b.y, t), mixf(a.z, b.z, t)}
}

// IslandTree defines a round Oblo-style leafy tree or pine tree on River Fork Island.
type IslandTree struct {
	X, Z  float64
	Scale float64
	Round bool // true = round leafy Oblo tree, false = tiered pine
	BaseY float64
}

// Boulder defines a 3D boulder.
type Boulder struct {
	X, Z  float64
	R     float64
	BaseY float64
}

// IslandTrees are placed around the grove, riverbanks, and hilltops with baked ground shadows.
var IslandTrees = []IslandTree{
	{X: -0.58, Z: -0.18, Scale: 0.95, Round: true},
	{X: -0.52, Z: 0.34, Scale: 0.90, Round: true},
	{X: -0.34, Z: 0.52, Scale: 0.85, Round: true},
	{X: 0.30, Z: 0.56, Scale: 0.92, Round: true},
	{X: 0.62, Z: 0.28, Scale: 0.95, Round: false},
	{X: 0.58, Z: -0.40, Scale: 0.96, Round: true},
	{X: 0.26, Z: -0.60, Scale: 0.92, Round: false},
	{X: -0.16, Z: -0.58, Scale: 0.88, Round: true},
	{X: -0.46, Z: -0.52, Scale: 0.90, Round: false},
	{X: 0.14, Z: 0.10, Scale: 0.80, Round: true},
}

var IslandBoulders = []Boulder{
	{X: -0.42, Z: 0.04, R: 0.075},
	{X: -0.22, Z: -0.36, R: 0.070},
	{X: 0.28, Z: 0.24, R: 0.068},
	{X: 0.50, Z: -0.20, R: 0.080},
}

func init() {
	for i := range IslandTrees {
		IslandTrees[i].BaseY = rawGroundHeight(IslandTrees[i].X, IslandTrees[i].Z)
	}
	for i := range IslandBoulders {
		IslandBoulders[i].BaseY = rawGroundHeight(IslandBoulders[i].X, IslandBoulders[i].Z)
	}
}

// MainRiverX returns the main river centerline X for z >= 0.02 (south bay to fork).
func MainRiverX(z float64) float64 {
	return -0.10 + 0.08*math.Sin(z*3.5+0.2)
}

// EastForkX returns the northeast river fork centerline X for z <= 0.04.
func EastForkX(z float64) float64 {
	t := clampf((0.04-z)/0.86, 0, 1)
	return -0.10 + 0.30*t + 0.06*math.Sin(z*5.0)
}

// WestForkX returns the northwest river fork centerline X for z in [-0.30, 0.04].
func WestForkX(z float64) float64 {
	t := clampf((0.04-z)/0.34, 0, 1)
	return -0.10 - 0.20*t
}

// BridgeInfo describes a walkable wooden plank bridge crossing the river fork.
type BridgeInfo struct {
	X0, X1 float64
	Z0, Z1 float64
	DeckY  float64
}

// IslandBridges are two wide, inviting wooden bridges connecting all sides of the river fork.
var IslandBridges = []BridgeInfo{
	// South Bridge across main river (connects South Meadow Campsite to East Meadow)
	{X0: -0.25, X1: 0.07, Z0: 0.23, Z1: 0.37, DeckY: 0.115},
	// North-East Bridge across the northeast fork (connects Central/West hills to East Shrine & North Ridge)
	{X0: -0.10, X1: 0.22, Z0: -0.32, Z1: -0.18, DeckY: 0.125},
}

// OnBridge returns (true, deckY) if (x, z) lies on a wooden bridge.
func OnBridge(x, z float64) (bool, float64) {
	for _, b := range IslandBridges {
		if x >= b.X0 && x <= b.X1 && z >= b.Z0 && z <= b.Z1 {
			return true, b.DeckY
		}
	}
	return false, 0
}

func segDist2D(px, pz, ax, az, bx, bz float64) float64 {
	vx, vz := bx-ax, bz-az
	wx, wz := px-ax, pz-az
	l2 := vx*vx + vz*vz
	if l2 < 1e-9 {
		return math.Hypot(wx, wz)
	}
	t := clampf((wx*vx+wz*vz)/l2, 0, 1)
	return math.Hypot(px-(ax+t*vx), pz-(az+t*vz))
}

// TrailDist returns approximate distance to the sandy footpaths leading to bridges and landmarks.
func TrailDist(x, z float64) float64 {
	d1 := segDist2D(x, z, -0.30, 0.30, 0.24, 0.30)  // South bridge path
	d2 := segDist2D(x, z, 0.24, 0.30, 0.44, 0.02)   // East path to terraced shrine
	d3 := segDist2D(x, z, 0.44, 0.02, 0.22, -0.25)  // Shrine to NE bridge
	d4 := segDist2D(x, z, -0.12, -0.25, 0.22, -0.25) // NE bridge path
	d5 := segDist2D(x, z, -0.12, -0.25, -0.36, -0.34) // Path up to Emerald Peak
	best := d1
	for _, d := range []float64{d2, d3, d4, d5} {
		if d < best {
			best = d
		}
	}
	return best
}

// riverCarve returns [0..1] how deeply the winding river fork carves at (x, z).
func riverCarve(x, z float64) float64 {
	carve := 0.0
	// 1. Main river from south bay (z=+0.95) up to the fork (z=+0.02)
	if z > -0.02 && z < 0.95 {
		dr := math.Abs(x - MainRiverX(z))
		w := 0.072 + 0.022*smoothstep(0.0, 0.8, z)
		c := 1.0 - smoothstep(w*0.42, w*1.32, dr)
		if z < 0.04 {
			c *= smoothstep(-0.02, 0.04, z)
		}
		if c > carve {
			carve = c
		}
	}
	// 2. Northeast fork from fork (z=+0.04) to north bay (z=-0.88)
	if z > -0.88 && z < 0.08 {
		dr := math.Abs(x - EastForkX(z))
		w := 0.062 + 0.015*smoothstep(0.0, -0.75, z)
		c := 1.0 - smoothstep(w*0.42, w*1.32, dr)
		if z > 0.02 {
			c *= 1.0 - smoothstep(0.02, 0.08, z)
		}
		if c > carve {
			carve = c
		}
	}
	// 3. Northwest fork from fork (z=+0.04) to Emerald Peak waterfall (-0.30, -0.24)
	if z > -0.28 && z < 0.08 {
		dr := math.Abs(x - WestForkX(z))
		w := 0.056
		c := 1.0 - smoothstep(w*0.40, w*1.30, dr)
		if z < -0.18 {
			c *= smoothstep(-0.28, -0.18, z)
		}
		if z > 0.02 {
			c *= 1.0 - smoothstep(0.02, 0.08, z)
		}
		if c > carve {
			carve = c
		}
	}
	return carve
}

// rawGroundHeight returns terrain elevation without wooden bridges.
func rawGroundHeight(x, z float64) float64 {
	ang := math.Atan2(z, x)
	radMod := 0.88 + 0.06*math.Sin(ang*3.0+0.5) + 0.04*math.Cos(ang*2.0-0.3)
	r := math.Hypot(x, z) / radMod
	if r >= 1.15 {
		return -0.08
	}

	// Base rolling island dome with gentle beach slope
	base := 0.155 * (1.0 - smoothstep(0.70, 1.0, r))
	if r > 0.96 {
		base -= 0.08 * smoothstep(0.96, 1.12, r)
	}

	// Emerald Peak (northwest rolling hill, rises to ~0.46)
	dPeak := math.Hypot(x+0.38, z+0.34)
	peak := 0.32 * math.Exp(-dPeak*dPeak*5.8)

	// Terraced Sandstone Shrine Plateau (east side, stepped 2-tier mesa)
	dPlat := math.Hypot(x-0.46, z-0.02)
	tier1 := 0.10 * (1.0 - smoothstep(0.24, 0.32, dPlat))
	tier2 := 0.10 * (1.0 - smoothstep(0.14, 0.20, dPlat))

	// North Ridge Overlook (northeast hill)
	dNorth := math.Hypot(x-0.08, z+0.54)
	northHill := 0.16 * math.Exp(-dNorth*dNorth*7.5)

	// Gentle South Meadow knoll
	dSouth := math.Hypot(x-0.22, z-0.38)
	southKnoll := 0.07 * math.Exp(-dSouth*dSouth*8.0)

	// Soft rolling hill undulation
	undul := 0.018 * math.Sin(x*5.5) * math.Cos(z*5.5)

	h := base + peak + tier1 + tier2 + northHill + southKnoll + undul

	// Carve the bright-blue River Fork
	carve := riverCarve(x, z)
	if carve > 0 {
		h -= carve * (h + 0.025)
		if carve > 0.5 && h < -0.018 {
			h = -0.018
		}
	}
	return h
}

// TerrainHeight returns walkable elevation y(x, z) including the two wooden bridges.
func TerrainHeight(x, z float64) float64 {
	h := rawGroundHeight(x, z)
	if ok, deckY := OnBridge(x, z); ok && deckY > h {
		return deckY
	}
	return h
}

// Material IDs for shading.
const (
	matWater = iota
	matSand
	matGrass
	matRock
	matTrail
	matBridge
	matTemple
	matTentRed
	matTentCream
	matTreeLeaf
	matTrunk
	matWaterfall
)

func sdBox(p, c, b vec3) float64 {
	dx := math.Abs(p.x-c.x) - b.x
	dy := math.Abs(p.y-c.y) - b.y
	dz := math.Abs(p.z-c.z) - b.z
	out := math.Hypot(math.Hypot(math.Max(dx, 0), math.Max(dy, 0)), math.Max(dz, 0))
	in := math.Min(math.Max(dx, math.Max(dy, dz)), 0)
	return out + in
}

func sdBridge(p vec3, b BridgeInfo) (float64, int) {
	cx := (b.X0 + b.X1) * 0.5
	cz := (b.Z0 + b.Z1) * 0.5
	hx := (b.X1 - b.X0) * 0.5
	hz := (b.Z1 - b.Z0) * 0.5
	// Slight arch in the middle of the bridge
	u := clampf((p.x-cx)/hx, -1, 1)
	arch := 0.012 * (1.0 - u*u)
	deck := sdBox(p, vec3{cx, b.DeckY - 0.012 + arch, cz}, vec3{hx, 0.014, hz})
	// Low wooden side rails
	r1 := sdBox(p, vec3{cx, b.DeckY + 0.018 + arch, b.Z0 + 0.008}, vec3{hx, 0.018, 0.008})
	r2 := sdBox(p, vec3{cx, b.DeckY + 0.018 + arch, b.Z1 - 0.008}, vec3{hx, 0.018, 0.008})
	d := math.Min(deck, math.Min(r1, r2))
	return d, matBridge
}

func sdTent(p vec3) (float64, int) {
	cx, cz := -0.34, 0.34
	by := rawGroundHeight(cx, cz)
	q := vec3{p.x - cx, p.y - (by + 0.052), p.z - cz}
	c, s := 0.866, 0.5
	rx := q.x*c - q.z*s
	rz := q.x*s + q.z*c
	q.x, q.z = rx, rz

	h := 0.082
	w := 0.092
	dTri := math.Max(math.Abs(q.x)*0.88+q.y*0.62-w*0.58, -q.y-h*0.65)
	d := math.Max(dTri, math.Abs(q.z)-0.100)
	mat := matTentRed
	if math.Abs(q.x) < 0.024 || (q.z > 0.075 && math.Abs(q.x) < 0.042 && q.y < 0.02) {
		mat = matTentCream
	}
	return d, mat
}

func sdTemple(p vec3) (float64, int) {
	cx, cz := 0.46, 0.02
	by := rawGroundHeight(cx, cz)
	best := 1e9

	// Stepped sandstone pedestal
	d1 := sdBox(p, vec3{cx, by + 0.018, cz}, vec3{0.125, 0.020, 0.125})
	if d1 < best {
		best = d1
	}
	// 4 corner pillars
	pillars := [4][3]float64{
		{-0.080, -0.080, 0.13},
		{0.080, -0.080, 0.13},
		{-0.080, 0.080, 0.09},
		{0.080, 0.080, 0.13},
	}
	for _, pl := range pillars {
		px, pz, ph := cx+pl[0], cz+pl[1], pl[2]
		dp := sdBox(p, vec3{px, by + 0.036 + ph*0.5, pz}, vec3{0.020, ph * 0.5, 0.020})
		if dp < best {
			best = dp
		}
	}
	// Back lintel
	dLint := sdBox(p, vec3{cx, by + 0.175, cz - 0.080}, vec3{0.105, 0.020, 0.025})
	if dLint < best {
		best = dLint
	}
	return best, matTemple
}

func sdTree(p vec3, t IslandTree) (float64, int) {
	dx, dz := p.x-t.X, p.z-t.Z
	r := math.Hypot(dx, dz)
	s := t.Scale
	if r > 0.15*s || p.y < t.BaseY-0.02 || p.y > t.BaseY+0.32*s {
		return math.Max(r-0.14*s, math.Max(t.BaseY-p.y, p.y-(t.BaseY+0.31*s))), matTreeLeaf
	}
	y := p.y - t.BaseY
	dTrunk := math.Max(r-0.020*s, math.Max(-y, y-0.10*s))
	var dLeaf float64
	if t.Round {
		// Oblo-style lush round leafy canopy (2 overlapping spheres)
		s1 := p.sub(vec3{t.X, t.BaseY + 0.15*s, t.Z}).len() - 0.095*s
		s2 := p.sub(vec3{t.X + 0.02*s, t.BaseY + 0.21*s, t.Z - 0.01*s}).len() - 0.072*s
		dLeaf = math.Min(s1, s2)
	} else {
		// 2-tier pine
		t1 := clampf((y-0.05*s)/(0.15*s), 0, 1)
		dCone1 := math.Max((r-(1-t1)*0.105*s)*0.78, math.Max(0.05*s-y, y-0.20*s))
		t2 := clampf((y-0.13*s)/(0.15*s), 0, 1)
		dCone2 := math.Max((r-(1-t2)*0.082*s)*0.78, math.Max(0.13*s-y, y-0.28*s))
		dLeaf = math.Min(dCone1, dCone2)
	}
	if dTrunk < dLeaf {
		return dTrunk, matTrunk
	}
	return dLeaf, matTreeLeaf
}

func mapScene(p vec3) (float64, int) {
	// 1. Water plane at y = 0.008
	bestD := p.y - 0.008
	bestMat := matWater

	// 2. Terrain heightfield
	th := rawGroundHeight(p.x, p.z)
	dTerr := (p.y - th) * 0.65
	if dTerr < bestD {
		bestD = dTerr
		if th < 0.032 {
			bestMat = matSand
		} else if TrailDist(p.x, p.z) < 0.048 {
			bestMat = matTrail
		} else {
			bestMat = matGrass
		}
	}

	// 3. Wooden Bridges over the River Fork
	for _, br := range IslandBridges {
		if math.Abs(p.x-(br.X0+br.X1)*0.5) < 0.24 && math.Abs(p.z-(br.Z0+br.Z1)*0.5) < 0.16 {
			db, mb := sdBridge(p, br)
			if db < bestD {
				bestD = db
				bestMat = mb
			}
		}
	}

	// 4. Waterfall cascade off Emerald Peak into NW fork
	if p.x > -0.39 && p.x < -0.21 && p.z > -0.30 && p.z < -0.14 {
		dw := sdBox(p, vec3{-0.30, 0.12, -0.22}, vec3{0.036, 0.12, 0.022})
		if dw < bestD {
			bestD = dw
			bestMat = matWaterfall
		}
	}

	// 5. Billy's Campsite Tent
	if math.Abs(p.x+0.34) < 0.18 && math.Abs(p.z-0.34) < 0.18 {
		dt, mt := sdTent(p)
		if dt < bestD {
			bestD = dt
			bestMat = mt
		}
	}

	// 6. Terraced Sandstone Shrine Ruins
	if math.Abs(p.x-0.46) < 0.20 && math.Abs(p.z-0.02) < 0.20 {
		dt, mt := sdTemple(p)
		if dt < bestD {
			bestD = dt
			bestMat = mt
		}
	}

	// 7. Trees
	for i := range IslandTrees {
		dt, mt := sdTree(p, IslandTrees[i])
		if dt < bestD {
			bestD = dt
			bestMat = mt
		}
	}

	// 8. Boulders
	for _, b := range IslandBoulders {
		db := p.sub(vec3{b.X, b.BaseY + b.R*0.42, b.Z}).len() - b.R
		if db < bestD {
			bestD = db
			bestMat = matRock
		}
	}

	return bestD, bestMat
}

func calcNormal(p vec3) vec3 {
	const e = 0.004
	d1, _ := mapScene(vec3{p.x + e, p.y, p.z})
	d2, _ := mapScene(vec3{p.x - e, p.y, p.z})
	d3, _ := mapScene(vec3{p.x, p.y + e, p.z})
	d4, _ := mapScene(vec3{p.x, p.y - e, p.z})
	d5, _ := mapScene(vec3{p.x, p.y, p.z + e})
	d6, _ := mapScene(vec3{p.x, p.y, p.z - e})
	return vec3{d1 - d2, d3 - d4, d5 - d6}.norm()
}

// treeGroundShadow returns darkness factor [0.45..1.0] for baked Oblo-style shadows under trees.
func treeGroundShadow(x, z float64) float64 {
	sh := 1.0
	for _, t := range IslandTrees {
		d := math.Hypot(x-(t.X-0.025*t.Scale), z-(t.Z-0.020*t.Scale))
		rad := 0.105 * t.Scale
		if d < rad {
			f := 0.48 + 0.52*smoothstep(rad*0.45, rad, d)
			if f < sh {
				sh = f
			}
		}
	}
	return sh
}

// RenderedView holds the raw 512x384 RGB frame and 64x24 depth buffer for one camera angle.
type RenderedView struct {
	ViewIdx int
	RGB     []uint8 // WorldW * WorldH * 3
	Depth   []uint8 // DepthBytes (64x24, quantized camDepth*64; 255=sky)
}

// RenderAllViews raymarches all 16 512x384 3D views in parallel.
func RenderAllViews() []RenderedView {
	views := make([]RenderedView, NumViews)
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())

	for v := 0; v < NumViews; v++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(vi int) {
			defer wg.Done()
			defer func() { <-sem }()
			views[vi] = renderView(vi)
		}(v)
	}
	wg.Wait()
	return views
}

func renderView(viewIdx int) RenderedView {
	theta := float64(viewIdx) * (2.0 * math.Pi / float64(NumViews))
	sinT, cosT := math.Sin(theta), math.Cos(theta)

	camPos := vec3{CamOrbitR * sinT, CamY, CamOrbitR * cosT}
	target := vec3{0, LookAtY, 0}
	fwd := target.sub(camPos).norm()
	right := vec3{cosT, 0, -sinT}
	up := right.cross(fwd).norm()

	sunDir := vec3{0.58, 0.78, 0.36}.norm()

	rgb := make([]uint8, WorldW*WorldH*3)
	pixelDepth := make([]float64, WorldW*WorldH)

	for py := 0; py < WorldH; py++ {
		sy := float64(WorldH/2 - py)
		for px := 0; px < WorldW; px++ {
			sx := float64(px - WorldW/2)
			rd := fwd.mul(FocalLen).add(right.mul(sx)).add(up.mul(sy)).norm()

			t := 0.55
			hit := false
			mat := matWater
			for step := 0; step < 68; step++ {
				p := camPos.add(rd.mul(t))
				d, m := mapScene(p)
				if d < 0.003 {
					hit = true
					mat = m
					break
				}
				t += d * 0.92
				if t > 4.6 {
					break
				}
			}

			var col vec3
			camDepth := 4.5
			if !hit {
				// Clean solid Oblo-style bright sky blue ($21: 76, 154, 236)
				col = vec3{76.0 / 255.0, 154.0 / 255.0, 236.0 / 255.0}
			} else {
				p := camPos.add(rd.mul(t))
				camDepth = p.sub(camPos).dot(fwd)
				n := calcNormal(p)
				ndotl := clampf(n.dot(sunDir), 0, 1)
				lit := 0.36 + 0.68*ndotl

				switch mat {
				case matWater:
					// Bright cerulean river fork vs rich ocean perimeter
					r := math.Hypot(p.x, p.z)
					if r < 0.86 {
						// Bright sparkling Oblo river blue
						shimmer := 0.06 * math.Sin(p.x*26.0+p.z*22.0)
						col = vec3{0.08, 0.42 + shimmer, 0.92 + shimmer}
					} else {
						// Deep blue ocean ring with shoreline foam
						foam := smoothstep(0.95, 0.84, r)
						wave := 0.05 * math.Sin(p.x*22.0+p.z*18.0)
						col = vec3{0.04 + foam*0.55, 0.24 + foam*0.50 + wave, 0.72 + foam*0.24 + wave}
					}
				case matSand:
					col = vec3{0.90, 0.74, 0.42}.mul(lit)
				case matTrail:
					col = vec3{0.82, 0.60, 0.26}.mul(lit)
				case matBridge:
					// Warm wooden planks with plank-line seams
					plank := math.Floor(p.x * 48.0)
					seam := 1.0
					if int(plank)&1 == 0 {
						seam = 0.86
					}
					col = vec3{0.78, 0.48, 0.16}.mul(lit * seam)
				case matGrass:
					// Iconic BX3D Oblo 3D checkered rolling green hills!
					cx := int(math.Floor((p.x + 2.0) * 6.5))
					cz := int(math.Floor((p.z + 2.0) * 6.5))
					check := (cx + cz) & 1
					var baseCol vec3
					if check == 0 {
						baseCol = vec3{0.10, 0.56, 0.08} // deep emerald square
					} else {
						baseCol = vec3{0.34, 0.84, 0.16} // bright sunlit lime square
					}
					// Steep cliff faces turn rocky
					if n.y < 0.72 {
						baseCol = vec3{0.58, 0.44, 0.26}
					}
					sh := treeGroundShadow(p.x, p.z)
					col = baseCol.mul(lit * sh)
				case matRock:
					col = vec3{0.52, 0.52, 0.54}.mul(lit)
				case matTemple:
					col = vec3{0.92, 0.78, 0.52}.mul(lit)
				case matTentRed:
					col = vec3{0.84, 0.18, 0.16}.mul(lit)
				case matTentCream:
					col = vec3{0.96, 0.94, 0.88}.mul(lit)
				case matTreeLeaf:
					// Vibrant sunlit green round canopy
					shade := 0.72 + 0.35*clampf(n.y, 0, 1)
					col = vec3{0.08, 0.62, 0.10}.mul(lit * shade)
				case matTrunk:
					col = vec3{0.46, 0.24, 0.06}.mul(lit)
				case matWaterfall:
					streak := 0.82 + 0.18*math.Sin(p.x*90.0+p.y*35.0)
					col = vec3{0.82 * streak, 0.92 * streak, 1.0}
				}
			}

			idx := (py*WorldW + px) * 3
			rgb[idx+0] = uint8(clampf(col.x*255.0, 0, 255))
			rgb[idx+1] = uint8(clampf(col.y*255.0, 0, 255))
			rgb[idx+2] = uint8(clampf(col.z*255.0, 0, 255))
			pixelDepth[py*WorldW+px] = camDepth
		}
	}

	// Bake 64x24 depth buffer (8x16 cells matching 8x16 OAM sprites)
	tileDepth := make([]uint8, DepthBytes)
	for dyCell := 0; dyCell < DepthRows; dyCell++ {
		for dxCell := 0; dxCell < DepthCols; dxCell++ {
			sum := 0.0
			minD := 4.5
			for py := 0; py < 16; py++ {
				rowOff := (dyCell*16+py)*WorldW + dxCell*8
				for px := 0; px < 8; px++ {
					d := pixelDepth[rowOff+px]
					sum += d
					if d < minD {
						minD = d
					}
				}
			}
			avgD := sum / 128.0
			d := avgD*0.65 + minD*0.35
			q := int(math.Round(d * 64.0))
			if q < 1 {
				q = 1
			}
			if q > 255 {
				q = 255
			}
			tileDepth[dyCell*DepthCols+dxCell] = uint8(q)
		}
	}

	return RenderedView{ViewIdx: viewIdx, RGB: rgb, Depth: tileDepth}
}

// BakeHeightmap creates the 64x64 uint8 terrain heightmap for the 6502.
// Index = (zIdx << 6) | xIdx where xIdx = (objX >> 2), zIdx = (objZ >> 2).
// Value = 0 for water/impassable, or height in game units (2..80) for walkable land/bridges.
func BakeHeightmap() []byte {
	hm := make([]byte, HeightmapSize*HeightmapSize)
	for zi := 0; zi < HeightmapSize; zi++ {
		wz := (float64(zi*4+2) - 128.0) / 100.0
		for xi := 0; xi < HeightmapSize; xi++ {
			wx := (float64(xi*4+2) - 128.0) / 100.0
			h := TerrainHeight(wx, wz)
			if h <= 0.014 {
				hm[zi*HeightmapSize+xi] = 0
			} else {
				v := int(math.Round(h * 100.0))
				if v < 2 {
					v = 2
				}
				if v > 80 {
					v = 80
				}
				hm[zi*HeightmapSize+xi] = byte(v)
			}
		}
	}
	return hm
}
