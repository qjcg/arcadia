package rom

import (
	"math"
	"runtime"
	"sync"
)

const (
	NumViews       = 32
	ScreenW        = 256
	ScreenH        = 240
	HUDRows        = 2
	PlayfieldY0    = HUDRows * 8 // 16
	PlayfieldH     = ScreenH - PlayfieldY0 // 224
	PlayfieldTiles = 32 * 28     // 896
	HeightmapSize  = 64          // 64x64 grid covering [-1, 1] x [-1, 1]

	// Shared camera constants (must match 6502 projection tables)
	CamOrbitR = 1.88
	CamY      = 0.96
	LookAtY   = 0.17
	FocalLen  = 244.0
)

// CameraPitch constants derived from CamOrbitR, CamY, LookAtY.
var (
	CamDist   = math.Hypot(CamOrbitR, CamY-LookAtY) // ~2.2269
	CamCosP   = CamOrbitR / CamDist                 // ~0.9206
	CamSinP   = (CamY - LookAtY) / CamDist          // ~0.3907
)

type vec3 struct{ x, y, z float64 }

func (a vec3) add(b vec3) vec3      { return vec3{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec3) sub(b vec3) vec3      { return vec3{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec3) mul(s float64) vec3   { return vec3{a.x * s, a.y * s, a.z * s} }
func (a vec3) dot(b vec3) float64   { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec3) len() float64         { return math.Sqrt(a.x*a.x + a.y*a.y + a.z*a.z) }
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

// PineTree defines a 3D pine tree on Honeycomb Island.
type PineTree struct {
	X, Z   float64
	Scale  float64
	BaseY  float64
}

// Boulder defines a 3D boulder on Honeycomb Island.
type Boulder struct {
	X, Z  float64
	R     float64
	BaseY float64
}

// IslandTrees are placed around the island perimeter, hills, and trail edges.
var IslandTrees = []PineTree{
	{X: -0.60, Z: -0.20, Scale: 0.95},
	{X: -0.52, Z: 0.42, Scale: 0.85},
	{X: -0.15, Z: 0.62, Scale: 0.90},
	{X: 0.30, Z: 0.58, Scale: 0.88},
	{X: 0.64, Z: 0.25, Scale: 0.92},
	{X: 0.58, Z: -0.45, Scale: 0.95},
	{X: 0.12, Z: -0.66, Scale: 1.00},
	{X: -0.35, Z: -0.62, Scale: 0.85},
	{X: -0.05, Z: -0.18, Scale: 0.78},
}

var IslandBoulders = []Boulder{
	{X: -0.38, Z: -0.02, R: 0.08},
	{X: -0.25, Z: -0.35, R: 0.075},
	{X: 0.20, Z: 0.25, R: 0.07},
	{X: 0.48, Z: -0.18, R: 0.085},
	{X: -0.10, Z: 0.38, R: 0.065},
}

func init() {
	for i := range IslandTrees {
		IslandTrees[i].BaseY = TerrainHeight(IslandTrees[i].X, IslandTrees[i].Z)
	}
	for i := range IslandBoulders {
		IslandBoulders[i].BaseY = TerrainHeight(IslandBoulders[i].X, IslandBoulders[i].Z)
	}
}

// RiverCenterX returns the river centerline X coordinate for a given Z.
func RiverCenterX(z float64) float64 {
	return -0.20 + 0.14*math.Sin(z*3.6+0.4)
}

// TrailDist returns approximate distance to the winding sandy trail.
func TrailDist(x, z float64) float64 {
	// Ring trail around the island center plus spur to temple plateau and campsite
	r := math.Hypot(x-0.05, z-0.05)
	ring := math.Abs(r - 0.38)
	// Spur toward campsite (-0.28, 0.36)
	dCamp := segDist2D(x, z, -0.28, 0.36, -0.05, 0.28)
	// Spur toward temple (0.42, 0.02)
	dTemple := segDist2D(x, z, 0.20, 0.05, 0.44, 0.02)
	d := ring
	if dCamp < d {
		d = dCamp
	}
	if dTemple < d {
		d = dTemple
	}
	return d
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

// TerrainHeight returns the elevation y(x, z) of Honeycomb Island.
// y = 0.0 is sea level; y > 0 is walkable island land.
func TerrainHeight(x, z float64) float64 {
	// Organic island radius modulation
	ang := math.Atan2(z, x)
	radMod := 0.86 + 0.07*math.Sin(ang*3.0+0.6) + 0.05*math.Cos(ang*2.0-0.4)
	r := math.Hypot(x, z) / radMod
	if r >= 1.15 {
		return -0.08
	}

	// Base dome with crisp beach slope
	base := 0.16 * (1.0 - smoothstep(0.68, 1.0, r))
	if r > 0.96 {
		base -= 0.08 * smoothstep(0.96, 1.12, r)
	}

	// Emerald Peak (northwest hill, rises to ~0.48)
	dPeak := math.Hypot(x+0.36, z+0.34)
	peak := 0.34 * math.Exp(-dPeak*dPeak*6.2)

	// Sandstone Temple Plateau (east side, flat-topped mesa at ~0.30)
	dPlat := math.Hypot(x-0.42, z-0.02)
	plateau := 0.17 * (1.0 - smoothstep(0.18, 0.30, dPlat))

	// Gentle south meadow knoll
	dKnoll := math.Hypot(x+0.18, z-0.36)
	knoll := 0.06 * math.Exp(-dKnoll*dKnoll*9.0)

	// Subtle organic rolling undulation
	undul := 0.015 * math.Sin(x*6.5) * math.Cos(z*6.5)

	h := base + peak + plateau + knoll + undul

	// Carve river channel flowing from Emerald Peak waterfall (-0.28, -0.22) down to south bay
	if z > -0.28 && z < 0.92 {
		rcx := RiverCenterX(z)
		dr := math.Abs(x - rcx)
		riverW := 0.075 + 0.025*smoothstep(-0.2, 0.7, z)
		carve := 1.0 - smoothstep(riverW*0.45, riverW*1.35, dr)
		// Don't carve above the waterfall lip
		if z < -0.14 {
			carve *= smoothstep(-0.28, -0.14, z)
		}
		h -= carve * (h + 0.02)
		if carve > 0.5 && h < -0.015 {
			h = -0.015
		}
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
	matTemple
	matTentRed
	matTentCream
	matCampfire
	matPine
	matTrunk
	matWaterfall
)

// sdBox returns signed distance to an axis-aligned box centered at c with half-extents b.
func sdBox(p, c, b vec3) float64 {
	dx := math.Abs(p.x-c.x) - b.x
	dy := math.Abs(p.y-c.y) - b.y
	dz := math.Abs(p.z-c.z) - b.z
	out := math.Hypot(math.Hypot(math.Max(dx, 0), math.Max(dy, 0)), math.Max(dz, 0))
	in := math.Min(math.Max(dx, math.Max(dy, dz)), 0)
	return out + in
}

// sdTriPrismZ returns signed distance to a triangular prism (tent!) along Z axis.
func sdTent(p vec3) (float64, int) {
	// Tent centered at (-0.30, baseY, 0.36)
	cx, cz := -0.30, 0.36
	by := TerrainHeight(cx, cz)
	q := vec3{p.x - cx, p.y - (by + 0.055), p.z - cz}
	// Rotate tent slightly for charm
	c, s := 0.866, 0.5
	rx := q.x*c - q.z*s
	rz := q.x*s + q.z*c
	q.x, q.z = rx, rz

	// Triangular cross section in (x, y), extruded along z
	h := 0.085
	w := 0.095
	dTri := math.Max(math.Abs(q.x)*0.88+q.y*0.62-w*0.58, -q.y-h*0.65)
	d := math.Max(dTri, math.Abs(q.z)-0.105)
	mat := matTentRed
	// Cream stripe & doorway opening accent
	if math.Abs(q.x) < 0.025 || (q.z > 0.08 && math.Abs(q.x) < 0.045 && q.y < 0.02) {
		mat = matTentCream
	}
	return d, mat
}

// sdTemple returns signed distance to the Sandstone Temple ruins on the east plateau.
func sdTemple(p vec3) (float64, int) {
	cx, cz := 0.42, 0.02
	by := TerrainHeight(cx, cz)
	best := 1e9

	// Two stepped stone bases
	d1 := sdBox(p, vec3{cx, by + 0.022, cz}, vec3{0.15, 0.025, 0.15})
	if d1 < best {
		best = d1
	}
	d2 := sdBox(p, vec3{cx, by + 0.052, cz}, vec3{0.115, 0.018, 0.115})
	if d2 < best {
		best = d2
	}

	// 4 corner pillars (one slightly broken for ruin charm!)
	pillars := [4][3]float64{
		{-0.085, -0.085, 0.14},
		{0.085, -0.085, 0.14},
		{-0.085, 0.085, 0.10}, // broken pillar
		{0.085, 0.085, 0.14},
	}
	for _, pl := range pillars {
		px, pz, ph := cx+pl[0], cz+pl[1], pl[2]
		dp := sdBox(p, vec3{px, by + 0.06 + ph*0.5, pz}, vec3{0.022, ph * 0.5, 0.022})
		if dp < best {
			best = dp
		}
	}

	// Back stone lintel across the two back pillars
	dLint := sdBox(p, vec3{cx, by + 0.21, cz - 0.085}, vec3{0.115, 0.022, 0.028})
	if dLint < best {
		best = dLint
	}

	// Center honeycomb pedestal
	dPed := sdBox(p, vec3{cx, by + 0.095, cz}, vec3{0.032, 0.035, 0.032})
	if dPed < best {
		best = dPed
	}

	return best, matTemple
}

// sdPineTree returns signed distance to a 2-tier conical pine tree with trunk.
func sdPineTree(p vec3, t PineTree) (float64, int) {
	dx, dz := p.x-t.X, p.z-t.Z
	r := math.Hypot(dx, dz)
	s := t.Scale
	// Fast bounding cylinder reject
	if r > 0.14*s || p.y < t.BaseY-0.02 || p.y > t.BaseY+0.32*s {
		return math.Max(r-0.13*s, math.Max(t.BaseY-p.y, p.y-(t.BaseY+0.31*s))), matPine
	}

	y := p.y - t.BaseY
	// Trunk
	dTrunk := math.Max(r-0.018*s, math.Max(-y, y-0.09*s))
	// Lower cone: y in [0.05s, 0.20s], radius 0.105s -> 0
	t1 := clampf((y-0.05*s)/(0.15*s), 0, 1)
	dCone1 := math.Max((r-(1-t1)*0.105*s)*0.78, math.Max(0.05*s-y, y-0.20*s))
	// Upper cone: y in [0.13s, 0.28s], radius 0.082s -> 0
	t2 := clampf((y-0.13*s)/(0.15*s), 0, 1)
	dCone2 := math.Max((r-(1-t2)*0.082*s)*0.78, math.Max(0.13*s-y, y-0.28*s))

	dCone := math.Min(dCone1, dCone2)
	if dTrunk < dCone {
		return dTrunk, matTrunk
	}
	return dCone, matPine
}

// mapScene evaluates the full 3D SDF of Honeycomb Island at point p.
func mapScene(p vec3) (float64, int) {
	// 1. Water plane at y = 0.008
	bestD := p.y - 0.008
	bestMat := matWater

	// 2. Terrain heightfield (scaled by 0.65 for safe Lipschitz stepping)
	th := TerrainHeight(p.x, p.z)
	dTerr := (p.y - th) * 0.68
	if dTerr < bestD {
		bestD = dTerr
		// Pick terrain material
		if th < 0.032 {
			bestMat = matSand
		} else if TrailDist(p.x, p.z) < 0.058 && th < 0.34 {
			bestMat = matTrail
		} else if math.Abs(p.x+0.26) < 0.065 && p.z > -0.32 && p.z < -0.10 && th > 0.08 && th < 0.36 {
			bestMat = matWaterfall
		} else if th > 0.36 {
			bestMat = matRock
		} else {
			bestMat = matGrass
		}
	}

	// 3. Billy's tent
	if d, m := sdTent(p); d < bestD {
		bestD, bestMat = d, m
	}

	// 4. Campfire (next to tent at -0.14, 0.38)
	cfY := TerrainHeight(-0.14, 0.38)
	dFire := vec3{p.x + 0.14, p.y - (cfY + 0.025), p.z - 0.38}.len() - 0.032
	if dFire < bestD {
		bestD, bestMat = dFire, matCampfire
	}

	// 5. Sandstone Temple ruins
	if d, m := sdTemple(p); d < bestD {
		bestD, bestMat = d, m
	}

	// 6. Pine trees
	for _, tr := range IslandTrees {
		if d, m := sdPineTree(p, tr); d < bestD {
			bestD, bestMat = d, m
		}
	}

	// 7. Boulders
	for _, b := range IslandBoulders {
		dB := vec3{p.x - b.X, (p.y - (b.BaseY + b.R*0.45)) * 1.25, p.z - b.Z}.len() - b.R
		if dB < bestD {
			bestD, bestMat = dB, matRock
		}
	}

	return bestD, bestMat
}

func calcNormal(p vec3) vec3 {
	const eps = 0.004
	d1, _ := mapScene(vec3{p.x + eps, p.y, p.z})
	d2, _ := mapScene(vec3{p.x - eps, p.y, p.z})
	d3, _ := mapScene(vec3{p.x, p.y + eps, p.z})
	d4, _ := mapScene(vec3{p.x, p.y - eps, p.z})
	d5, _ := mapScene(vec3{p.x, p.y, p.z + eps})
	d6, _ := mapScene(vec3{p.x, p.y, p.z - eps})
	return vec3{d1 - d2, d3 - d4, d5 - d6}.norm()
}

func softShadow(ro, rd vec3) float64 {
	res := 1.0
	t := 0.03
	for i := 0; i < 16; i++ {
		d, _ := mapScene(ro.add(rd.mul(t)))
		if d < 0.002 {
			return 0.35
		}
		if k := 6.0 * d / t; k < res {
			res = k
		}
		t += clampf(d, 0.025, 0.14)
		if t > 1.4 {
			break
		}
	}
	return clampf(res, 0.35, 1.0)
}

// RenderedView holds a rendered 256x224 RGB image and per-8x8-tile depth buffer.
type RenderedView struct {
	ViewIdx int
	RGB     []uint8 // 256 * 224 * 3
	Depth   []uint8 // 32 * 28 per-8x8-tile depth (0=nearest, 255=sky)
}

// RenderAllViews renders all NumViews camera angles in parallel.
func RenderAllViews() []RenderedView {
	views := make([]RenderedView, NumViews)
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	ch := make(chan int, NumViews)
	for i := 0; i < NumViews; i++ {
		ch <- i
	}
	close(ch)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range ch {
				views[idx] = renderView(idx)
			}
		}()
	}
	wg.Wait()
	return views
}

func renderView(viewIdx int) RenderedView {
	theta := float64(viewIdx) * (2.0 * math.Pi / float64(NumViews))
	sinT, cosT := math.Sin(theta), math.Cos(theta)

	camPos := vec3{CamOrbitR * sinT, CamY, CamOrbitR * cosT}
	target := vec3{0, LookAtY, 0}
	forward := target.sub(camPos).norm()
	right := forward.cross(vec3{0, 1, 0}).norm()
	up := right.cross(forward).norm()

	// Warm sunlight fixed in world space (gives clear 3D orientation cues as you orbit!)
	sunDir := vec3{0.58, 0.72, 0.38}.norm()

	rgb := make([]uint8, ScreenW*PlayfieldH*3)
	pixelDepth := make([]float64, ScreenW*PlayfieldH)

	for py := 0; py < PlayfieldH; py++ {
		screenY := float64(py + PlayfieldY0)
		ny := (128.0 - screenY) / FocalLen
		for px := 0; px < ScreenW; px++ {
			nx := (float64(px) - 128.0) / FocalLen
			rd := forward.add(right.mul(nx)).add(up.mul(ny)).norm()

			// Raymarch
			t := 0.55
			hit := false
			hitMat := matWater
			const maxT = 4.6
			for step := 0; step < 56; step++ {
				p := camPos.add(rd.mul(t))
				d, m := mapScene(p)
				if d < 0.0035 {
					hit = true
					hitMat = m
					break
				}
				t += math.Max(d, 0.012)
				if t > maxT {
					break
				}
			}

			var col vec3
			var camDepth float64
			if !hit {
				camDepth = 4.5
				// Bright NES sky with subtle cloud bands
				skyT := clampf((rd.y+0.12)*2.6, 0, 1)
				col = mix3(vec3{0.56, 0.80, 1.0}, vec3{0.24, 0.58, 1.0}, skyT)
				// Fluffy clouds
				if rd.y > 0.01 {
					cu := math.Atan2(rd.x, rd.z) * 3.0
					cv := rd.y * 9.0
					cloud := math.Sin(cu*1.6+0.3)*math.Cos(cv*1.4) + 0.5*math.Sin(cu*2.9-cv*1.8)
					if cloud > 0.55 {
						col = mix3(col, vec3{0.98, 0.98, 1.0}, smoothstep(0.62, 0.90, cloud))
					}
				}
			} else {
				p := camPos.add(rd.mul(t))
				// Project depth along camera forward axis (matches 6502 depth!)
				camDepth = p.sub(camPos).dot(forward)
				n := calcNormal(p)
				ndotl := clampf(n.dot(sunDir), 0, 1)
				sh := 1.0
				if hitMat != matWater && hitMat != matCampfire && hitMat != matWaterfall {
					sh = softShadow(p.add(n.mul(0.01)), sunDir)
				}
				diff := ndotl * sh

				switch hitMat {
				case matWater:
					// Ocean & river with shoreline foam
					th := TerrainHeight(p.x, p.z)
					shore := smoothstep(-0.045, 0.008, th)
					ripple := 0.5 + 0.5*math.Sin(p.x*32.0+p.z*26.0)
					col = mix3(vec3{0.05, 0.24, 0.72}, vec3{0.18, 0.56, 0.96}, 0.35+0.45*shore+0.2*ripple)
					if shore > 0.72 {
						col = mix3(col, vec3{0.95, 0.98, 1.0}, smoothstep(0.72, 0.95, shore))
					}
				case matWaterfall:
					foam := 0.5 + 0.5*math.Sin(p.y*55.0+p.x*30.0)
					col = mix3(vec3{0.22, 0.62, 1.0}, vec3{1.0, 1.0, 1.0}, 0.55+0.45*foam)
				case matSand:
					col = vec3{0.96, 0.84, 0.58}.mul(0.55 + 0.50*diff)
				case matTrail:
					col = vec3{0.88, 0.66, 0.38}.mul(0.52 + 0.52*diff)
				case matGrass:
					// Steep slopes shift slightly darker; tops bright sunlit lime
					slope := clampf(n.y, 0, 1)
					baseG := mix3(vec3{0.08, 0.42, 0.14}, vec3{0.26, 0.76, 0.20}, slope)
					col = baseG.mul(0.45 + 0.65*diff)
				case matRock:
					col = vec3{0.58, 0.54, 0.52}.mul(0.38 + 0.68*diff)
				case matTemple:
					// Warm golden sandstone blocks
					brick := 0.92 + 0.08*math.Sin(p.y*60.0)
					col = vec3{0.96, 0.76, 0.44}.mul((0.48 + 0.56*diff) * brick)
				case matTentRed:
					col = vec3{0.88, 0.18, 0.14}.mul(0.50 + 0.55*diff)
				case matTentCream:
					col = vec3{0.98, 0.90, 0.72}.mul(0.55 + 0.48*diff)
				case matCampfire:
					col = vec3{1.0, 0.74, 0.18}
				case matPine:
					col = vec3{0.06, 0.46, 0.16}.mul(0.42 + 0.68*diff)
				case matTrunk:
					col = vec3{0.48, 0.24, 0.10}.mul(0.45 + 0.58*diff)
				}

				// Subtle horizon distance fade
				fog := smoothstep(3.2, 4.5, t)
				col = mix3(col, vec3{0.35, 0.68, 1.0}, fog*0.55)
			}

			idx := (py*ScreenW + px) * 3
			rgb[idx+0] = uint8(clampf(col.x*255.0, 0, 255))
			rgb[idx+1] = uint8(clampf(col.y*255.0, 0, 255))
			rgb[idx+2] = uint8(clampf(col.z*255.0, 0, 255))
			pixelDepth[py*ScreenW+px] = camDepth
		}
	}

	// Bake per-8x8-tile depth buffer (use 25th percentile / near-min so solid hills/trees reliably occlude sprites behind them)
	tileDepth := make([]uint8, PlayfieldTiles)
	for ty := 0; ty < 28; ty++ {
		for tx := 0; tx < 32; tx++ {
			sum := 0.0
			minD := 4.5
			for dy := 0; dy < 8; dy++ {
				for dx := 0; dx < 8; dx++ {
					d := pixelDepth[(ty*8+dy)*ScreenW+(tx*8+dx)]
					sum += d
					if d < minD {
						minD = d
					}
				}
			}
			avgD := sum / 64.0
			// Blend min and avg so edges don't leak through hills
			d := avgD*0.65 + minD*0.35
			q := int(math.Round(d * 64.0))
			if q < 1 {
				q = 1
			}
			if q > 255 {
				q = 255
			}
			tileDepth[ty*32+tx] = uint8(q)
		}
	}

	return RenderedView{ViewIdx: viewIdx, RGB: rgb, Depth: tileDepth}
}

// BakeHeightmap creates the 64x64 uint8 terrain heightmap for the 6502.
// Index = (zIdx << 6) | xIdx where xIdx = (objX >> 2), zIdx = (objZ >> 2).
// Value = 0 for water/impassable, or height in game units (1..80) for walkable land.
func BakeHeightmap() []byte {
	hm := make([]byte, HeightmapSize*HeightmapSize)
	for zi := 0; zi < HeightmapSize; zi++ {
		// Match 6502: objZ in [0..255], zIdx = objZ >> 2 -> center of cell is zi*4 + 2
		wz := (float64(zi*4+2) - 128.0) / 100.0
		for xi := 0; xi < HeightmapSize; xi++ {
			wx := (float64(xi*4+2) - 128.0) / 100.0
			h := TerrainHeight(wx, wz)
			if h <= 0.012 {
				hm[zi*HeightmapSize+xi] = 0 // water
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
