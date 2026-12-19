# Billy Bear 3D

**Billy Bear 3D** is a genuine 6502 **MMC5 (Mapper 5)** Nintendo Entertainment
System ROM starring **Billy Bear, Underprepared Explorer**, on 3D **River Fork
Island**, running in the browser via a pinned WebAssembly build of FCEUX
(`em-fceux@2.2.0`, SHA-512 verified).

Inspired by Benj Edwards's [BX3D](https://www.bxfoundry.com/bx3d/) "Oblo at
River Fork" demos, the entire toolchain—3D software renderer, MMC5 ExGraph tile
codec, 6502 assembler, pixel-art sprite scaler, and browser bundler—is written
in **pure Go** (no Python, no Node/npm, no external 6502 assembler).

## How 3D works on a real NES (MMC5 ExGraph + 2D Scrolling)

- **16-angle scrollable 512×384 3D world (`rom/scene3d.go`, `rom/codec.go`):**
  A pure-Go SDF/heightfield raymarcher renders River Fork Island (checkered
  rolling green hills, winding bright-blue river fork with two walkable wooden
  plank bridges, round leafy trees with baked ground shadows, Billy's campsite
  tent, Terraced Sandstone Shrine, Emerald Peak waterfall, and boulders) at
  512×384 pixels (64×48 tiles) across 16 orbiting camera angles (22.5° steps).
- **Per-8×8-tile MMC5 ExGraph palettes:** Each 8×8 tile independently picks the
  best of 4 NES background palettes with 4×4 Bayer dithering and indexes into a
  lossless shared codebook of **11,613 unique 8×8 tiles** across 4 KB CHR banks
  0–55 via MMC5 ExRAM (`$5104 = $01`, `$5C00–$5FFF`).
- **Single-screen 2D hardware PPU scrolling (`rom/engine.go`):** The 6502 pans
  the 256×240 viewport smoothly across the 512×384 world via `$2005` and
  incremental VBlank row/column nametable + ExRAM streaming, rotating the
  entire 3D island around Billy while keeping him centered.
- **6502 3D physics, depth scaling & occlusion:** Tracks Billy Bear with smooth
  8.8 fixed-point subpixel movement, parabolic jumping, midair Belly-Bounce,
  Frying Pan swats, Sterling Fox, 7 Golden Honeycombs, and 3 patrolling forest
  critters using a 64×64 heightmap, MMC5's hardware multiplier (`$5205/$5206`),
  8 distance-scaled sprite banks (`$5120/$5121`), ground drop-shadows, an
  outlined Sprite HUD (`$5124`), and 64×24 terrain depth occlusion.
- **Cartridge specs:** 512 KB + 16-byte iNES Mapper 5 ROM (256 KB PRG-ROM +
  256 KB CHR-ROM) with 60 Hz NES APU chiptune music and SFX.

## Controls

| Action | Keyboard | NES / Touch Gamepad |
| --- | --- | --- |
| Move in 3D (camera-relative) | Arrows / WASD | D-Pad |
| Rotate 3D Camera | `Q` / `E` or `[` / `]` | `↺ CAM` / `CAM ↻` or `SELECT` |
| Jump / Midair Belly-Bounce | `Z` / `K` / `Space` | `A` (press again midair) |
| Cast-Iron Frying Pan | `X` / `J` / `Shift` | `B` |
| Start / Restart | `Enter` | `START` |

## Tasks

Run from `exp/billy-bear/` with `go tool task`:

- `go tool task rom` — assemble `dist/billy-bear.nes`
- `go tool task build` — build the MMC5 ROM and browser player into `dist/`
- `go tool task dev` — build and serve locally on `127.0.0.1:5174`
- `go tool task test` — run Go assembler, 3D codec, ROM, and browser tests
