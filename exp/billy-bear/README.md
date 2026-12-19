# Billy Bear 3D

**Billy Bear 3D** is a genuine 6502 **MMC5 (Mapper 5)** Nintendo Entertainment
System ROM starring **Billy Bear, Underprepared Explorer**, on 3D **Honeycomb
Island**, running in the browser via a pinned WebAssembly build of FCEUX
(`em-fceux@2.2.0`, SHA-512 verified).

Inspired by [BX3D](https://www.bxfoundry.com/bx3d/), the entire toolchain—3D
software renderer, MMC5 ExGraph tile codec, 6502 assembler, pixel-art sprite
scaler, and browser bundler—is written in **pure Go** (no Python, no Node/npm,
no external 6502 assembler).

## How 3D works on a real NES (MMC5 ExGraph)

- **32-angle 3D scene codec (`rom/scene3d.go`, `rom/codec.go`):** A pure-Go
  SDF/heightfield raymarcher renders Honeycomb Island (sunlit hills, sandy
  trail, river & waterfall, Billy's tent & campfire, Sandstone Temple ruins,
  pine trees, and boulders) from 32 orbiting camera angles (11.25° steps).
- **Per-8×8-tile MMC5 ExGraph palettes:** Each 8×8 tile independently picks the
  best of 4 NES background palettes with 4×4 Bayer dithering and indexes into a
  lossless shared codebook of **10,813 unique 8×8 tiles** across 4 KB CHR banks
  1–55 via MMC5 ExRAM (`$5104 = $01`, `$5C00–$5FFF`).
- **6502 3D projection & terrain occlusion (`rom/engine.go`):** The 6502 tracks
  Billy Bear, Sterling Fox, 6 Golden Honeycombs, and 3 forest critters in 3D
  `(x, y, z)` using a baked 64×64 heightmap, MMC5's hardware 8×8 multiplier
  (`$5205/$5206`), 8 discrete distance-scaled 8×16 sprite banks (`$5120/$5121`),
  ground shadows, and per-8×8-tile depth occlusion so sprites hide behind hills
  and pine trees.
- **Cartridge specs:** 512 KB + 16-byte iNES Mapper 5 ROM (256 KB PRG-ROM +
  256 KB CHR-ROM) with 60 Hz NES APU chiptune music and SFX.

## Controls

| Action | Keyboard | NES / Touch Gamepad |
| --- | --- | --- |
| Move in 3D (camera-relative) | Arrows / WASD | D-Pad |
| Orbit 3D Camera | `Q` / `E` or `Shift` | `↺ CAM` / `CAM ↻` or `SELECT` |
| Jump | `Z` / `K` / `Space` | `A` |
| Belly-Bounce | Hold `Down` in midair | Hold `Down` in midair |
| Cast-Iron Frying Pan | `X` / `J` | `B` |
| Start / Restart | `Enter` | `START` |

## Tasks

Run from `exp/billy-bear/` with `go tool task`:

- `go tool task rom` — assemble `dist/billy-bear.nes`
- `go tool task build` — build the MMC5 ROM and browser player into `dist/`
- `go tool task dev` — build and serve locally on `127.0.0.1:5174`
- `go tool task test` — run Go assembler, 3D codec, ROM, and browser tests
