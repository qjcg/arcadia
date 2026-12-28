# gdt

Full-length instrumental recreation of "Gets Down Like
That" (B-Legit feat. A-1/Big Bone/D-Day, *The Hemp Museum*,
1996): the reference master minus the rap, rendered in
pure Blood with the first-party `pkg/audio` Score DSL at
tag v0.0.26 (toolchain 0.0.26). No Retake engine, no
samples: hybrid synth drums, Reese synth bass, FM glass
pads/stabs, and a sustained FM lead synth bounce to a
mastered 24-bit stereo WAV.

Measured from the master: tempo exactly 78 BPM (bar =
3.0769 s) and a B-major two-bar loop — Bar A plays EΔ7
into B7, Bar B plays Bsus into F#7. Kick hits step 1 and
the and-of-3, snare (Rim + Clap layered; 0.0.26 has no
Snare pad) hits beats 2 and 4 with a ghost, hats run in
16ths, and an open hat crashes each two-bar downbeat.

Form (100 bars): intro 1–4 with builds in bars 2 and 4,
verses and hooks on the same loop, a thinned breakdown at
65–68, a bass-free drum break at bar 84, quiet tail fills
at section ends, and the outro groove under a fade from
bar 93. Total length matches the reference exactly:
14,777,936 frames at 48 kHz (307.87 s), mastered to
−16.5 LUFS / −2 dBTP.

## Usage

```sh
task build            # blood build -o bin/gdt .
task render           # writes bin/gdt-full.wav + stems
task render:opus      # same, plus bin/gdt-full.opus (160k)
./bin/gdt out.wav     # full instrumental only
./bin/gdt out.wav stems
```

## Layout

- `main.blood` — score construction and WAV bounce
- `main_tests.blood` — exact-length / finite / peak guard
- `package.blood` — pins the `audio` dependency (no caps);
  locks via the workspace `package.lock` at the repo root,
  pinned to `refs/tags/v0.0.26`

Link references

- [pkg/audio README][audio-readme]

[audio-readme]:
  https://github.com/anomalyco/blood/blob/v0.0.26/pkg/audio/README.md
