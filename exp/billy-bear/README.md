# Billy Bear

**Billy Bear, Underprepared Explorer** is a genuine 6502 NES ROM
(`billy-bear.nes`, NROM-256 Mapper 0: 32 KB PRG-ROM + 8 KB CHR-ROM)
playable right in your browser or on any NES emulator or flashcart.

Billy packed a cast-iron frying pan instead of real survival gear and
set out to find the legendary **Golden Honeycomb** across four stages:

1. **Trailhead Woods** — acorns, squirrels, badgers, and forest trails.
2. **Sunken Temple** — sandstone ruins, spike pits, and temple traps.
3. **Mt. Slippery** — icy momentum physics and alpine cliffs.
4. **The Hive Citadel** — guard bees, honey waterfalls, and a showdown
   with rival explorer **Sterling Fox**.

## Controls

- **D-Pad (Arrows / WASD):** Run & aim
- **A (Z / K / Space):** Jump (variable height)
- **Down in midair:** **Belly-Bounce** off enemies and spikes
- **B (X / J):** Swing Billy's **cast-iron frying pan** (bonks enemies
  and bats thrown acorns right back!)
- **Start (Enter):** Start / Pause
- **M:** Mute / unmute NES APU chiptune audio

On phones and tablets, an on-screen NES gamepad sits below the screen.
You can also download `billy-bear.nes` directly from the top bar.

## Build and test

Everything builds with Go only — no Python, no Node, no npm, and no
external 6502 assembler required:

```bash
cd exp/billy-bear && go tool task build
cd exp/billy-bear && go tool task test
cd exp/billy-bear && go tool task dev
```

- `rom/` is a pure-Go two-pass 6502 assembler, 2bpp CHR pixel-art
  encoder, 4-stage metatile level compiler, APU chiptune sequencer, and
  iNES ROM packager.
- `scripts/bundle` builds `billy-bear.nes`, fetches pinned
  `jsnes@3.1.0` over HTTPS with SHA-512 verification, and bundles the
  browser player with esbuild's Go API into `dist/`.
