import { enemyDef, itemDef, ITEMS, themeFor, TICKET, type EnemyDef, type ItemDef } from "./content";
import { makeRng, mixSeed, type Rng } from "./rng";
import type { Actor, Item, LookText, Point, ThemeColors, Tile } from "./types";

export const MAP_W = 62;
export const MAP_H = 36;

type Room = { x: number; y: number; w: number; h: number };

export type Level = {
  w: number;
  h: number;
  tiles: Tile[];
  start: Point;
  stairs: Point;
  enemies: Actor[];
  ground: Item[];
  themeId: string;
  themeName: string;
  blurb: string;
  fovRadius: number;
  colors: ThemeColors;
  snow: boolean;
  look: LookText;
  waits: string[];
  bump: string;
  dist: number;
};

export function chebyshev(ax: number, ay: number, bx: number, by: number): number {
  return Math.max(Math.abs(ax - bx), Math.abs(ay - by));
}

export function findPath(
  w: number,
  h: number,
  start: Point,
  goal: Point,
  isFloor: (x: number, y: number) => boolean,
  blocked: (x: number, y: number) => boolean,
): Point[] {
  if (start.x === goal.x && start.y === goal.y) return [];
  const total = w * h;
  const prev = new Int16Array(total);
  prev.fill(-1);
  const startI = start.y * w + start.x;
  const goalI = goal.y * w + goal.x;
  prev[startI] = startI;
  const queue: number[] = [startI];
  let qi = 0;
  let found = false;
  const dirs = [
    [1, 0],
    [-1, 0],
    [0, 1],
    [0, -1],
    [1, 1],
    [1, -1],
    [-1, 1],
    [-1, -1],
  ];
  while (qi < queue.length) {
    const cur = queue[qi++]!;
    const cx = cur % w;
    const cy = (cur / w) | 0;
    for (const [dx, dy] of dirs) {
      const nx = cx + dx!;
      const ny = cy + dy!;
      if (nx < 0 || ny < 0 || nx >= w || ny >= h) continue;
      const ni = ny * w + nx;
      if (prev[ni] !== -1) continue;
      if (dx !== 0 && dy !== 0 && (!isFloor(cx + dx!, cy) || !isFloor(cx, cy + dy!))) continue;
      const isGoal = nx === goal.x && ny === goal.y;
      if (!isFloor(nx, ny)) continue;
      if (!isGoal && blocked(nx, ny)) continue;
      prev[ni] = cur;
      if (isGoal) {
        found = true;
        break;
      }
      queue.push(ni);
    }
    if (found) break;
  }
  if (!found) return [];
  const path: Point[] = [];
  let cur = goalI;
  while (cur !== startI) {
    path.push({ x: cur % w, y: (cur / w) | 0 });
    const parent = prev[cur]!;
    if (parent === cur) break;
    cur = parent;
  }
  path.reverse();
  return path;
}

function weighted<T extends { weight: number }>(rng: Rng, list: readonly T[]): T {
  let total = 0;
  for (const entry of list) total += entry.weight;
  let roll = rng.next() * total;
  for (const entry of list) {
    roll -= entry.weight;
    if (roll <= 0) return entry;
  }
  return list[list.length - 1]!;
}

function overlap(a: Room, b: Room, pad: number): boolean {
  return a.x - pad < b.x + b.w && a.x + a.w + pad > b.x && a.y - pad < b.y + b.h && a.y + a.h + pad > b.y;
}

function carveCorridor(tiles: Tile[], w: number, a: Point, b: Point, horizFirst: boolean): void {
  let x = a.x;
  let y = a.y;
  const dig = () => {
    const tile = tiles[y * w + x];
    if (!tile) return;
    if (tile.terrain === "wall") {
      tile.terrain = "floor";
      tile.room = -1;
    }
  };
  dig();
  const goH = () => {
    while (x !== b.x) {
      x += Math.sign(b.x - x);
      dig();
    }
  };
  const goV = () => {
    while (y !== b.y) {
      y += Math.sign(b.y - y);
      dig();
    }
  };
  if (horizFirst) {
    goH();
    goV();
  } else {
    goV();
    goH();
  }
}

function bfsDist(tiles: Tile[], w: number, h: number, a: Point, b: Point): number {
  const dist = new Int16Array(w * h);
  dist.fill(-1);
  const start = a.y * w + a.x;
  const goal = b.y * w + b.x;
  dist[start] = 0;
  const queue = [start];
  let qi = 0;
  const dirs = [
    [1, 0],
    [-1, 0],
    [0, 1],
    [0, -1],
  ];
  while (qi < queue.length) {
    const cur = queue[qi++]!;
    if (cur === goal) return dist[cur]!;
    const cx = cur % w;
    const cy = (cur / w) | 0;
    for (const [dx, dy] of dirs) {
      const nx = cx + dx!;
      const ny = cy + dy!;
      if (nx < 0 || ny < 0 || nx >= w || ny >= h) continue;
      const ni = ny * w + nx;
      if (dist[ni] !== -1) continue;
      if (tiles[ni]?.terrain !== "floor") continue;
      dist[ni] = dist[cur]! + 1;
      queue.push(ni);
    }
  }
  return -1;
}

function scaleEnemy(def: EnemyDef, floor: number, x: number, y: number): Actor {
  const steps = Math.max(0, floor - def.minFloor);
  const hp = def.hp + steps;
  return {
    id: 0,
    name: def.name,
    logName: def.logName,
    glyph: def.glyph,
    color: def.color,
    x,
    y,
    hp,
    maxHp: hp,
    atk: def.atk + Math.floor(steps / 3),
    def: def.def + Math.floor(steps / 4),
    level: 0,
    xp: 0,
    xpNext: 0,
    xpReward: def.xp + steps,
    ai: def.ai,
    focus: def.focus,
    turnChance: def.turnChance,
    hurt: def.hurt,
    defeat: def.defeat,
    alive: true,
  };
}

function makeItem(def: ItemDef, x: number, y: number): Item {
  return {
    id: 0,
    defId: def.id,
    name: def.name,
    glyph: def.glyph,
    color: def.color,
    kind: def.kind,
    power: def.power,
    desc: def.desc,
    useText: def.useText,
    effect: def.effect,
    x,
    y,
  };
}

function generateOnce(rng: Rng, floor: number, placeTicket: boolean): Level | null {
  const w = MAP_W;
  const h = MAP_H;
  const tiles: Tile[] = [];
  for (let i = 0; i < w * h; i++) {
    tiles.push({ terrain: "wall", decor: "none", room: -1, seen: false, visible: false });
  }
  const rooms: Room[] = [];
  for (let attempt = 0; attempt < 90 && rooms.length < 10; attempt++) {
    const rw = rng.int(4, 8);
    const rh = rng.int(4, 7);
    const room = { x: rng.int(1, w - rw - 2), y: rng.int(1, h - rh - 2), w: rw, h: rh };
    if (rooms.some((other) => overlap(other, room, 1))) continue;
    rooms.push(room);
    const id = rooms.length - 1;
    for (let y = room.y; y < room.y + room.h; y++) {
      for (let x = room.x; x < room.x + room.w; x++) {
        const tile = tiles[y * w + x]!;
        tile.terrain = "floor";
        tile.room = id;
      }
    }
  }
  if (rooms.length < 6) return null;
  const centers = rooms.map((room) => ({
    x: room.x + (room.w >> 1),
    y: room.y + (room.h >> 1),
  }));
  for (let i = 0; i < centers.length - 1; i++) {
    carveCorridor(tiles, w, centers[i]!, centers[i + 1]!, rng.chance(0.5));
  }
  for (let extra = 0; extra < 2; extra++) {
    const a = rng.int(0, centers.length - 1);
    const b = rng.int(0, centers.length - 1);
    if (a !== b) carveCorridor(tiles, w, centers[a]!, centers[b]!, rng.chance(0.5));
  }
  const start = centers[0]!;
  const stairs = centers[centers.length - 1]!;
  if (start.x === stairs.x && start.y === stairs.y) return null;
  const dist = bfsDist(tiles, w, h, start, stairs);
  if (dist < 0) return null;

  const theme = themeFor(floor);
  for (let y = 0; y < h; y++) {
    for (let x = 0; x < w; x++) {
      const tile = tiles[y * w + x]!;
      if (tile.terrain !== "floor") continue;
      if (tile.room === 0) continue;
      const iceChance = tile.room >= 0 ? theme.ice * 0.22 : theme.ice;
      if (theme.ice > 0 && rng.chance(iceChance)) tile.decor = "ice";
      else if (theme.water > 0 && tile.room >= 0 && rng.chance(theme.water)) tile.decor = "water";
    }
  }
  const startRoom = rooms[0]!;
  for (let y = startRoom.y; y < startRoom.y + startRoom.h; y++) {
    for (let x = startRoom.x; x < startRoom.x + startRoom.w; x++) {
      tiles[y * w + x]!.decor = "none";
    }
  }
  tiles[stairs.y * w + stairs.x]!.decor = "none";
  tiles[start.y * w + start.x]!.decor = "none";

  const occupied = new Set<string>([`${start.x},${start.y}`, `${stairs.x},${stairs.y}`]);
  const takeSpot = (prefer: (x: number, y: number) => boolean): Point | null => {
    const spots: Point[] = [];
    for (let y = 1; y < h - 1; y++) {
      for (let x = 1; x < w - 1; x++) {
        if (tiles[y * w + x]!.terrain !== "floor") continue;
        if (occupied.has(`${x},${y}`)) continue;
        if (!prefer(x, y)) continue;
        spots.push({ x, y });
      }
    }
    if (spots.length === 0) return null;
    const spot = rng.pick(spots);
    occupied.add(`${spot.x},${spot.y}`);
    return spot;
  };

  const nearStart = (x: number, y: number) =>
    tiles[y * w + x]!.room === 0 && chebyshev(x, y, start.x, start.y) > 0 && chebyshev(x, y, start.x, start.y) <= 2;
  const healSpot = takeSpot(nearStart) ?? takeSpot((x, y) => tiles[y * w + x]!.room === 0 && !(x === start.x && y === start.y));
  const ground: Item[] = [];
  const heals = ITEMS.filter((item) => item.kind === "heal" && item.minFloor <= floor && item.id !== "tire");
  if (healSpot) ground.push(makeItem(weighted(rng, heals.length ? heals : ITEMS.filter((item) => item.kind === "heal")), healSpot.x, healSpot.y));

  let pool = theme.enemies
    .map((id) => enemyDef(id))
    .filter((enemy) => enemy.minFloor <= floor);
  if (floor >= 7) {
    for (const id of ["plow", "goose", "snowbank", "raccoon"]) {
      const extra = enemyDef(id);
      if (extra.minFloor <= floor && !pool.some((enemy) => enemy.id === extra.id)) pool.push(extra);
    }
  }
  if (pool.length === 0) pool = [enemyDef("pigeon")];

  const count =
    floor === 1 ? 2 + rng.int(0, 2) : Math.min(14, 3 + Math.floor((floor - 1) * 0.85) + rng.int(0, 2));
  const enemies: Actor[] = [];
  const enemySpot = (x: number, y: number) => {
    const tile = tiles[y * w + x]!;
    if (tile.room === 0) return false;
    if (chebyshev(x, y, start.x, start.y) <= 2) return false;
    return true;
  };
  for (let i = 0; i < count; i++) {
    const spot = takeSpot(enemySpot) ?? takeSpot(() => true);
    if (!spot) break;
    const def = weighted(rng, pool);
    enemies.push(scaleEnemy(def, floor, spot.x, spot.y));
  }

  const itemPool = ITEMS.filter((item) => item.minFloor <= floor);
  const itemCount = 2 + rng.int(0, 2) + (floor >= 3 ? 1 : 0);
  for (let i = 0; i < itemCount; i++) {
    const spot = takeSpot((x, y) => tiles[y * w + x]!.room !== 0);
    if (!spot) break;
    const def = weighted(rng, itemPool);
    if (def.kind === "heal" && ground.some((item) => item.kind === "heal") && rng.chance(0.35)) {
      const gear = itemPool.filter((item) => item.kind !== "heal");
      ground.push(makeItem(gear.length ? weighted(rng, gear) : def, spot.x, spot.y));
    } else {
      ground.push(makeItem(def, spot.x, spot.y));
    }
  }

  let blurb = theme.blurb;
  let themeName = theme.name;
  if (floor > THEMES_LEN) {
    themeName = `${theme.name} · lower`;
    blurb = `The town repeats, a little meaner. ${theme.blurb}`;
  }
  if (placeTicket) {
    const last = rooms.length - 1;
    const ticketSpot =
      takeSpot(
        (x, y) =>
          tiles[y * w + x]!.room === last &&
          !(x === stairs.x && y === stairs.y) &&
          chebyshev(x, y, stairs.x, stairs.y) <= 2,
      ) ?? takeSpot((x, y) => tiles[y * w + x]!.room === last && !(x === stairs.x && y === stairs.y));
    if (ticketSpot) {
      tiles[ticketSpot.y * w + ticketSpot.x]!.decor = "none";
      ground.push(makeItem(itemDef(TICKET.id), ticketSpot.x, ticketSpot.y));
      blurb = `${blurb} A billet de retour lies near the stairs.`;
    }
  }

  return {
    w,
    h,
    tiles,
    start,
    stairs,
    enemies,
    ground,
    themeId: theme.id,
    themeName,
    blurb,
    fovRadius: theme.fov,
    colors: theme.colors,
    snow: theme.snow,
    look: theme.look,
    waits: theme.waits,
    bump: theme.bump,
    dist,
  };
}

const THEMES_LEN = 6;

export function generateLevel(seed: number, floor: number, placeTicket: boolean): Level {
  const stream = makeRng(mixSeed(seed, floor));
  let best: Level | null = null;
  for (let attempt = 0; attempt < 40; attempt++) {
    const level = generateOnce(stream, floor, placeTicket);
    if (!level) continue;
    if (level.dist >= 18) return level;
    if (!best || level.dist > best.dist) best = level;
  }
  if (!best) throw new Error(`Could not carve a street on floor ${floor}.`);
  return best;
}
