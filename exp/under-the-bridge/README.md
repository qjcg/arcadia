# Under the Bridge

A browser roguelike set in Saint-Lambert, on the South Shore of
Montreal. You missed the last exo train. The town opens downward:
Avenue Victoria, Gare Saint-Lambert, Parc de la Voie Maritime, the
Saint-Lambert lock, the dark under Pont Victoria, and the snowy
streets of Vieux-Saint-Lambert.

It is turn-based, procedurally carved, and it does not save.
Family-friendly. Nothing phones home.

## Play

```bash
cd exp/under-the-bridge && go tool task dev
```

Open http://127.0.0.1:5173. The dev server rebuilds on every page load,
so a refresh picks up changes. Add `?seed=4` to walk the same streets
twice.

A static build:

```bash
cd exp/under-the-bridge && go tool task build
cd exp/under-the-bridge && go tool task preview
```

The built files land in `dist/`. Any static host can serve that
folder. `go tool task build:single` writes one self-contained file,
`dist-single/under-the-bridge.html`, with the script and styles
inlined.

## Build and test

The game is TypeScript that runs in the browser, but its tooling is
Go, with no Node or npm:

- `scripts/bundle` bundles `src/main.ts` and `src/style.css` with
  esbuild's Go API and writes `index.html` with relative URLs (base
  `./`), so the build works from any subpath. `-single` inlines
  everything; `-serve ADDR` is the dev server.
- `go tool tsgo --noEmit -p .` type-checks `src/` and `tests/` with
  tsgo, TypeScript's Go port, a tool in the root `go.mod`
  (`go tool task check`).
- `go test ./tests` (or `go tool task test`) runs the headless
  playthrough in `tests/playthrough.ts`: generation, combat, items,
  stairs, the train home, and a bot that plays several seeded runs
  down to the park and deeper. esbuild bundles it with the game code
  it imports, and goja, a JavaScript engine in Go, runs it.

## How to last the night

- **Move** with the arrow keys or WASD. HJKL and YUBN work too, and
  so does the number pad.
- **Attack** by walking into something. **Space** waits a turn.
- **Enter** on the stairs goes down. From the old streets downward, a
  **billet de retour** may be lying near the stairs. **G** picks it
  up. **Enter** again (twice) boards the train. **X** keeps descending
  instead.
- **1–0** use or equip whatever is in that pocket. Better sticks and
  warmer clothes equip themselves when you step on them. Poutine,
  tire d'érable, café, and a queue de castor put you back together.
- Tap a tile to walk there. The on-screen pad shows up on small
  screens.
- **?** opens the same help inside a run.

Fog covers streets you have not seen. Ice slides. The lock water is
only cold. Each floor is meaner than the last, and the same seed
builds the same streets.

Creatures you can meet: station pigeons, orange cones, rolling
suitcases, hurried commuters, hungry gulls, raccoons, bernaches, lost
shovels, snowbanks, and a municipal chasse-neige that should not be
down here.

## The places

The dungeon is fiction. The names are not: Avenue Victoria, Gare
Saint-Lambert on the exo Mont-Saint-Hilaire line, Parc de la Voie
Maritime, the Saint-Lambert lock on the St. Lawrence Seaway, Pont
Victoria, and Vieux-Saint-Lambert. The train at the end would, on a
kinder night, cross the bridge toward Gare Centrale.
