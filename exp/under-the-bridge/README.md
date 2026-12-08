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
cd exp/under-the-bridge && npm install && npm run dev
```

Open the URL Vite prints (usually http://127.0.0.1:5173). Add
`?seed=4` to walk the same streets twice.

A static build:

```bash
cd exp/under-the-bridge && npm run build
cd exp/under-the-bridge && npm run preview
```

The built files land in `dist/`. Any static host can serve that
folder. `npm test` (from `exp/under-the-bridge`) runs a headless
playthrough of generation, combat, items, stairs, and the train
home.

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
