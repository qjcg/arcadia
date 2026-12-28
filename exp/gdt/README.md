# gdt

Groove recreation of "Gets Down Like That" (B-Legit feat.
A-1/Big Bone/D-Day, *The Hemp Museum*, 1996), rendered in pure
Blood with the first-party `pkg/audio` Score DSL at tag
v0.0.25 (toolchain 0.0.25). No Retake engine, no samples:
hybrid synth drums, warm analog sub bass, and FM glass
pads/stabs bounce to a mastered 24-bit stereo WAV.

Measured from the reference master: tempo exactly 78 BPM
(bar = 3.0769 s) and a B-major two-bar loop — Bar A plays
EΔ7 into B7, Bar B plays Bsus into F#7. Kick hits step 1
and the and-of-3, snare (Rim + Clap layered; 0.0.25 has no
Snare pad) hits beats 2 and 4 with a ghost, hats run in
16ths, and an open hat crashes each two-bar downbeat.

## Usage

```sh
task build            # blood build -o bin/gdt .
task render           # writes gdt-loop.wav + stems
./bin/gdt out.wav     # proof loop only (8 bars)
./bin/gdt out.wav stems
```

The current render is the two-bar loop repeated four times
(8 bars, about 24.6 s, mastered to −16.5 LUFS / −2 dBTP).
The full 100-bar arrangement (intro, verses, hooks,
breakdown, outro fade) builds on this loop.

## Layout

- `main.blood` — score construction and WAV bounce
- `package.blood` — pins the `audio` dependency (`.Fs` cap)
- `package.lock` — locked to `refs/tags/v0.0.25`

Link references

- [pkg/audio README][audio-readme]

[audio-readme]:
  https://github.com/anomalyco/blood/blob/v0.0.25/pkg/audio/README.md
