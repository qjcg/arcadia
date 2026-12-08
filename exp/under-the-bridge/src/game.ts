import { computeFov, clearLine } from "./fov";
import { chebyshev, findPath, generateLevel } from "./map";
import { makeRng } from "./rng";
import type { Actor, Game, Item, LogKind, Point, ThemeColors } from "./types";
import { INVENTORY_CAP } from "./types";

const DIRS: Point[] = [
  { x: 1, y: 0 },
  { x: -1, y: 0 },
  { x: 0, y: 1 },
  { x: 0, y: -1 },
  { x: 1, y: 1 },
  { x: 1, y: -1 },
  { x: -1, y: 1 },
  { x: -1, y: -1 },
];

const INK: ThemeColors = {
  wall: "#2a2420",
  wallEdge: "#d7b56d",
  floorA: "#241e1a",
  floorB: "#1c1814",
  ice: "#d5e6ee",
  water: "#245868",
  fog: "#100e0c",
  ink: "#14110e",
  accent: "#d7b56d",
};

export function createGame(seed?: number): Game {
  const resolved = (seed ?? Math.floor(Math.random() * 1_000_000_000)) >>> 0 || 1;
  const player: Actor = {
    id: 1,
    name: "You",
    logName: "you",
    glyph: "@",
    color: "#f6e7c1",
    x: 1,
    y: 1,
    hp: 32,
    maxHp: 32,
    atk: 4,
    def: 0,
    level: 1,
    xp: 0,
    xpNext: 18,
    xpReward: 0,
    ai: "player",
    focus: 1,
    turnChance: 1,
    hurt: "",
    defeat: "",
    alive: true,
  };
  const game: Game = {
    seed: resolved,
    rng: makeRng(resolved),
    floor: 1,
    deepest: 1,
    phase: "play",
    w: 0,
    h: 0,
    tiles: [],
    player,
    enemies: [],
    ground: [],
    inventory: [],
    weapon: null,
    armor: null,
    stairs: { x: 1, y: 1 },
    log: [],
    turns: 0,
    kills: 0,
    healsUsed: 0,
    cause: "",
    hasTicket: false,
    announceToken: 0,
    announceTitle: "",
    announceSub: "",
    themeId: "",
    themeName: "",
    blurb: "",
    fovRadius: 8,
    colors: INK,
    snow: false,
    confirmBoard: false,
    nextId: 2,
    waits: [],
    bump: "",
    look: { wall: "", floor: "", ice: "", water: "" },
  };
  buildFloor(game);
  return game;
}

export function attackPower(game: Game): number {
  return game.player.atk + (game.weapon?.power ?? 0);
}

export function defensePower(game: Game): number {
  return game.player.def + (game.armor?.power ?? 0);
}

export function scoreOf(game: Game): number {
  const depth = Math.max(game.floor, game.deepest);
  return (depth - 1) * 150 + game.kills * 12 + game.player.level * 20 + (game.phase === "won" ? 600 : 0);
}

export function onStairs(game: Game): boolean {
  return game.player.x === game.stairs.x && game.player.y === game.stairs.y;
}

export function ticketHere(game: Game): boolean {
  return game.ground.some((item) => item.kind === "ticket" && item.x === game.player.x && item.y === game.player.y);
}

export function foesInSight(game: Game): Actor[] {
  return game.enemies.filter((enemy) => enemy.alive && tileAt(game, enemy.x, enemy.y).visible);
}

export function meleeVector(game: Game, x: number, y: number): Point | null {
  const dx = Math.sign(x - game.player.x);
  const dy = Math.sign(y - game.player.y);
  if (dx === 0 && dy === 0) return null;
  if (Math.abs(x - game.player.x) > 1 || Math.abs(y - game.player.y) > 1) return null;
  if (!canStep(game, game.player.x, game.player.y, dx, dy)) return null;
  return { x: dx, y: dy };
}

export function openNeighbors(game: Game): Point[] {
  const spots: Point[] = [];
  for (const dir of DIRS) {
    const nx = game.player.x + dir.x;
    const ny = game.player.y + dir.y;
    if (!canStep(game, game.player.x, game.player.y, dir.x, dir.y)) continue;
    if (enemyAt(game, nx, ny)) continue;
    spots.push({ x: nx, y: ny });
  }
  return spots;
}

export function pathTo(game: Game, x: number, y: number): Point[] {
  return findPath(
    game.w,
    game.h,
    { x: game.player.x, y: game.player.y },
    { x, y },
    (tx, ty) => isFloor(game, tx, ty),
    (tx, ty) => occupied(game, tx, ty),
  );
}

export function describe(game: Game, x: number, y: number): string {
  if (!inBounds(game, x, y)) return "Past the edge of the night.";
  const tile = tileAt(game, x, y);
  if (!tile.seen) return "Unseen. Fog, and whatever the fog is for.";
  if (tile.terrain === "wall") return game.look.wall;
  const bits = [tile.decor === "ice" ? game.look.ice : tile.decor === "water" ? game.look.water : game.look.floor];
  if (game.stairs.x === x && game.stairs.y === y) bits.push("Stairs down (>)");
  for (const item of game.ground) {
    if (item.x === x && item.y === y) bits.push(`${item.name}. ${item.desc}`);
  }
  if (tile.visible) {
    for (const enemy of game.enemies) {
      if (enemy.alive && enemy.x === x && enemy.y === y) bits.push(`${enemy.name} ${enemy.hp}/${enemy.maxHp}`);
    }
    if (game.player.x === x && game.player.y === y) bits.push("You");
  }
  return bits.join(" · ");
}

export function actMove(game: Game, dx: number, dy: number): void {
  if (game.phase !== "play") return;
  if (dx === 0 && dy === 0) {
    actWait(game);
    return;
  }
  game.confirmBoard = false;
  const first = tryStep(game, dx, dy);
  if (first === "block") return;
  if (first === "move" && game.phase === "play") {
    let slid = false;
    let guard = 0;
    while (guard < 16 && game.phase === "play" && decorAt(game) === "ice" && !onStairs(game)) {
      guard += 1;
      const next = tryStep(game, dx, dy);
      slid = true;
      if (next !== "move") break;
    }
    if (slid) say(game, "You slide on the ice!", "warn");
  }
  endTurn(game);
}

export function actWait(game: Game): void {
  if (game.phase !== "play") return;
  game.confirmBoard = false;
  const seenFoes = foesInSight(game);
  if (seenFoes.length === 0 && game.waits.length > 0 && game.rng.chance(0.75)) {
    say(game, game.rng.pick(game.waits), "flavor");
  } else {
    say(game, "You hold still.", "info");
  }
  endTurn(game);
}

export function actDescend(game: Game): void {
  if (game.phase !== "play") return;
  if (!onStairs(game)) {
    say(game, "No stairs here. Look for the >.", "warn");
    return;
  }
  game.confirmBoard = false;
  game.turns += 1;
  game.floor += 1;
  say(game, "You take the stairs. Prochain arrêt: plus bas.", "info");
  buildFloor(game);
}

export function actBoard(game: Game): void {
  if (game.phase !== "play") return;
  if (!onStairs(game)) {
    say(game, "The train is not here. Find the stairs.", "warn");
    return;
  }
  if (!game.hasTicket) {
    say(game, "You need a billet de retour. It turns up in the old streets, and below.", "warn");
    return;
  }
  if (!game.confirmBoard) {
    game.confirmBoard = true;
    say(game, "The exo train is waiting. Press Enter again to board, or X to go deeper.", "warn");
    return;
  }
  game.phase = "won";
  game.cause = "You caught the last train.";
  say(game, "You climb into the night air. The train sighs. Bonne nuit, Saint-Lambert.", "good");
}

export function actTake(game: Game): void {
  if (game.phase !== "play") return;
  game.confirmBoard = false;
  const ticket = game.ground.find((item) => item.kind === "ticket" && item.x === game.player.x && item.y === game.player.y);
  if (!ticket) {
    say(game, game.hasTicket ? "The billet de retour is already in your mitt." : "Nothing here to take.", "info");
    return;
  }
  game.ground = game.ground.filter((item) => item !== ticket);
  game.hasTicket = true;
  say(game, "You take the billet de retour. Enter on the stairs boards the train. X goes deeper.", "good");
  endTurn(game);
}

export function actUse(game: Game, index: number): void {
  if (game.phase !== "play") return;
  const item = game.inventory[index];
  if (!item) return;
  game.confirmBoard = false;
  if (item.kind === "weapon" || item.kind === "armor") {
    equipFromInventory(game, index);
    return;
  }
  if (item.kind === "heal") {
    if (game.player.hp >= game.player.maxHp) {
      say(game, "You're already topped up.", "info");
      return;
    }
    game.inventory.splice(index, 1);
    const before = game.player.hp;
    game.player.hp = Math.min(game.player.maxHp, game.player.hp + item.power);
    game.healsUsed += 1;
    say(game, `${item.useText} (+${game.player.hp - before} HP)`, "good");
    endTurn(game);
    return;
  }
  if (item.kind !== "scroll" || !item.effect) return;
  if (item.effect === "plow") {
    const visible = game.enemies.filter((enemy) => enemy.alive && tileAt(game, enemy.x, enemy.y).visible);
    if (visible.length === 0) {
      say(game, "The street is empty. Save the déneigement.", "info");
      return;
    }
    game.inventory.splice(index, 1);
    say(game, item.useText, "warn");
    for (const enemy of visible) {
      const dmg = item.power + Math.floor(game.floor / 2) + game.rng.int(0, 2);
      enemy.hp -= dmg;
      say(game, `The plow catches the ${enemy.logName} for ${dmg}.`, "info");
      if (enemy.hp <= 0) scatter(game, enemy);
    }
    game.enemies = game.enemies.filter((enemy) => enemy.alive);
    endTurn(game);
    return;
  }
  if (item.effect === "teleport" && !canTeleport(game)) {
    say(game, "The carte OPUS beeps, apologetic. Nowhere to fold to.", "warn");
    return;
  }
  game.inventory.splice(index, 1);
  if (item.effect === "teleport") teleport(game);
  else {
    for (const tile of game.tiles) tile.seen = true;
    say(game, item.useText, "good");
  }
  endTurn(game);
}

export function actUnequip(game: Game, slot: "weapon" | "armor"): void {
  if (game.phase !== "play") return;
  const item = slot === "weapon" ? game.weapon : game.armor;
  if (!item) return;
  if (game.inventory.length >= INVENTORY_CAP) {
    say(game, "Your pockets are full.", "warn");
    return;
  }
  if (slot === "weapon") game.weapon = null;
  else game.armor = null;
  game.inventory.push(item);
  say(game, `You put away the ${item.name}.`, "info");
}

export function forceFloor(game: Game, floor: number, opts?: { heal?: boolean }): void {
  game.floor = Math.max(1, floor);
  game.phase = "play";
  game.player.alive = true;
  if (opts?.heal) game.player.hp = game.player.maxHp;
  buildFloor(game);
}

function buildFloor(game: Game): void {
  const level = generateLevel(game.seed, game.floor, game.floor >= 6 && !game.hasTicket);
  game.w = level.w;
  game.h = level.h;
  game.tiles = level.tiles;
  game.player.x = level.start.x;
  game.player.y = level.start.y;
  game.player.alive = true;
  game.stairs = level.stairs;
  game.enemies = level.enemies;
  game.ground = level.ground;
  for (const enemy of game.enemies) enemy.id = game.nextId++;
  for (const item of game.ground) item.id = game.nextId++;
  game.themeId = level.themeId;
  game.themeName = level.themeName;
  game.blurb = level.blurb;
  game.fovRadius = level.fovRadius;
  game.colors = level.colors;
  game.snow = level.snow;
  game.look = level.look;
  game.waits = level.waits;
  game.bump = level.bump;
  game.confirmBoard = false;
  if (game.floor > game.deepest) game.deepest = game.floor;
  game.announceToken += 1;
  game.announceTitle = `Floor ${game.floor} — ${level.themeName}`;
  game.announceSub = level.blurb;
  recomputeFov(game);
  say(game, `Floor ${game.floor} — ${level.themeName}.`, "info");
  say(game, level.blurb, "flavor");
}

function endTurn(game: Game): void {
  if (game.phase !== "play") return;
  game.turns += 1;
  const dist = distanceFromPlayer(game);
  for (const enemy of game.enemies) {
    if (game.phase !== "play") break;
    if (!enemy.alive) continue;
    enemyAct(game, enemy, dist);
  }
  game.enemies = game.enemies.filter((enemy) => enemy.alive);
  if (game.phase !== "play") return;
  recomputeFov(game);
}

function enemyAct(game: Game, enemy: Actor, dist: Int16Array): void {
  if (!game.rng.chance(enemy.turnChance)) return;
  const see =
    chebyshev(enemy.x, enemy.y, game.player.x, game.player.y) <= game.fovRadius + 1 &&
    clearLine(enemy.x, enemy.y, game.player.x, game.player.y, (x, y) => tileAt(game, x, y).terrain === "wall");
  const wounded = enemy.ai === "skittish" && enemy.hp * 2 <= enemy.maxHp && see;
  if (canHitPlayer(game, enemy)) {
    if (wounded && flee(game, enemy, dist)) return;
    bite(game, enemy);
    return;
  }
  if (wounded) {
    flee(game, enemy, dist);
    return;
  }
  const myDist = dist[enemy.y * game.w + enemy.x] ?? -1;
  if (see && myDist > 0 && game.rng.chance(enemy.focus)) {
    const step = stepByDistance(game, enemy, dist, myDist, "closer");
    if (step) {
      enemy.x = step.x;
      enemy.y = step.y;
      return;
    }
  }
  if (!game.rng.chance(0.55)) return;
  const options = freeNeighbors(game, enemy);
  if (options.length === 0) return;
  const pick = game.rng.pick(options);
  enemy.x = pick.x;
  enemy.y = pick.y;
}

function canHitPlayer(game: Game, enemy: Actor): boolean {
  const dx = game.player.x - enemy.x;
  const dy = game.player.y - enemy.y;
  if (Math.abs(dx) > 1 || Math.abs(dy) > 1 || (dx === 0 && dy === 0)) return false;
  return canStep(game, enemy.x, enemy.y, dx, dy);
}

function flee(game: Game, enemy: Actor, dist: Int16Array): boolean {
  const step = stepByDistance(game, enemy, dist, dist[enemy.y * game.w + enemy.x] ?? 0, "farther");
  if (!step) return false;
  enemy.x = step.x;
  enemy.y = step.y;
  return true;
}

function stepByDistance(
  game: Game,
  enemy: Actor,
  dist: Int16Array,
  myDist: number,
  mode: "closer" | "farther",
): Point | null {
  let best: Point | null = null;
  let bestDist = myDist;
  for (const dir of DIRS) {
    const nx = enemy.x + dir.x;
    const ny = enemy.y + dir.y;
    if (!canStep(game, enemy.x, enemy.y, dir.x, dir.y)) continue;
    if (occupied(game, nx, ny, enemy)) continue;
    const value = dist[ny * game.w + nx] ?? -1;
    if (value < 0) continue;
    if (mode === "closer" ? value < bestDist : value > bestDist) {
      bestDist = value;
      best = { x: nx, y: ny };
    }
  }
  return best;
}

function freeNeighbors(game: Game, enemy: Actor): Point[] {
  const spots: Point[] = [];
  for (const dir of DIRS) {
    const nx = enemy.x + dir.x;
    const ny = enemy.y + dir.y;
    if (!canStep(game, enemy.x, enemy.y, dir.x, dir.y)) continue;
    if (occupied(game, nx, ny, enemy)) continue;
    spots.push({ x: nx, y: ny });
  }
  return spots;
}

function bite(game: Game, enemy: Actor): void {
  const dmg = rollDamage(game, enemy.atk, defensePower(game));
  if (dmg <= 0) {
    say(game, `The ${enemy.logName} brushes your coat. Nothing.`, "info");
    return;
  }
  game.player.hp -= dmg;
  say(game, enemy.hurt.replaceAll("{n}", String(dmg)), "bad");
  if (game.player.hp <= 0) {
    game.player.hp = 0;
    game.player.alive = false;
    game.phase = "dead";
    game.cause = `A ${enemy.logName} on floor ${game.floor}, ${game.themeName}.`;
    say(game, "You sit down in the cold. The last train does not wait.", "bad");
  }
}

function tryStep(game: Game, dx: number, dy: number): "block" | "move" | "attack" {
  if (!canStep(game, game.player.x, game.player.y, dx, dy)) {
    say(game, game.bump, "warn");
    return "block";
  }
  const nx = game.player.x + dx;
  const ny = game.player.y + dy;
  const foe = enemyAt(game, nx, ny);
  if (foe) {
    strike(game, foe);
    game.enemies = game.enemies.filter((enemy) => enemy.alive);
    return "attack";
  }
  game.player.x = nx;
  game.player.y = ny;
  if (decorAt(game) === "water") say(game, "Cold seaway water fills your shoes.", "flavor");
  pickup(game);
  if (ticketHere(game)) say(game, "A billet de retour lies here. Press G to take it.", "warn");
  return "move";
}

function strike(game: Game, enemy: Actor): void {
  const dmg = rollDamage(game, attackPower(game), enemy.def);
  if (dmg <= 0) {
    say(game, `You glance off the ${enemy.logName}.`, "info");
    return;
  }
  enemy.hp -= dmg;
  say(game, `You strike the ${enemy.logName} for ${dmg}.`, "info");
  if (enemy.hp <= 0) scatter(game, enemy);
}

function scatter(game: Game, enemy: Actor): void {
  enemy.alive = false;
  enemy.hp = 0;
  game.kills += 1;
  say(game, enemy.defeat, "good");
  grantXp(game, enemy.xpReward);
}

function grantXp(game: Game, amount: number): void {
  game.player.xp += amount;
  let leveled = false;
  while (game.player.xp >= game.player.xpNext) {
    game.player.xp -= game.player.xpNext;
    game.player.level += 1;
    game.player.xpNext = 12 + game.player.level * 6;
    game.player.maxHp += 4;
    game.player.hp = game.player.maxHp;
    game.player.atk += 1;
    if (game.player.level % 2 === 0) game.player.def += 1;
    leveled = true;
  }
  if (leveled) say(game, `Niveau ${game.player.level}. The cold gets a little less personal.`, "good");
}

function pickup(game: Game): void {
  const kept: Item[] = [];
  for (const item of game.ground) {
    if (item.x === game.player.x && item.y === game.player.y && item.kind !== "ticket") {
      if (!tryPocket(game, item)) kept.push(item);
    } else {
      kept.push(item);
    }
  }
  game.ground = kept;
}

function tryPocket(game: Game, item: Item): boolean {
  if (item.kind === "weapon" && (!game.weapon || item.power > game.weapon.power)) {
    const previous = game.weapon;
    game.weapon = item;
    if (previous) stashOrDrop(game, previous);
    say(game, `You wield ${item.name} (+${item.power} ATK). ${item.useText}`, "good");
    return true;
  }
  if (item.kind === "armor" && (!game.armor || item.power > game.armor.power)) {
    const previous = game.armor;
    game.armor = item;
    if (previous) stashOrDrop(game, previous);
    say(game, `You pull on ${item.name} (+${item.power} DEF). ${item.useText}`, "good");
    return true;
  }
  if (game.inventory.length >= INVENTORY_CAP) {
    say(game, `Your pockets are full. ${item.name} stays on the ground.`, "warn");
    return false;
  }
  game.inventory.push(item);
  say(game, `You pick up ${item.name}. ${item.desc}`, "good");
  return true;
}

function stashOrDrop(game: Game, item: Item): void {
  if (game.inventory.length < INVENTORY_CAP) {
    game.inventory.push(item);
    return;
  }
  item.x = game.player.x;
  item.y = game.player.y;
  game.ground.push(item);
  say(game, `No room for the old ${item.name}. It drops at your feet.`, "warn");
}

function equipFromInventory(game: Game, index: number): void {
  const item = game.inventory[index];
  if (!item) return;
  game.inventory.splice(index, 1);
  if (item.kind === "weapon") {
    if (game.weapon) game.inventory.push(game.weapon);
    game.weapon = item;
    say(game, `You wield ${item.name} (+${item.power} ATK). ${item.useText}`, "good");
    return;
  }
  if (item.kind === "armor") {
    if (game.armor) game.inventory.push(game.armor);
    game.armor = item;
    say(game, `You pull on ${item.name} (+${item.power} DEF). ${item.useText}`, "good");
  }
}

function canTeleport(game: Game): boolean {
  return teleportSpots(game).length > 0;
}

function teleport(game: Game): void {
  const spots = teleportSpots(game);
  const far = spots.filter((spot) => chebyshev(spot.x, spot.y, game.player.x, game.player.y) > 8);
  const pool = far.length > 0 ? far : spots;
  const spot = game.rng.pick(pool);
  game.player.x = spot.x;
  game.player.y = spot.y;
  say(game, "You tap the carte OPUS. The concourse folds.", "good");
  pickup(game);
}

function teleportSpots(game: Game): Point[] {
  const spots: Point[] = [];
  for (let y = 0; y < game.h; y++) {
    for (let x = 0; x < game.w; x++) {
      if (!isFloor(game, x, y)) continue;
      if (occupied(game, x, y)) continue;
      if (tileAt(game, x, y).decor === "ice") continue;
      spots.push({ x, y });
    }
  }
  return spots;
}

function distanceFromPlayer(game: Game): Int16Array {
  const dist = new Int16Array(game.w * game.h);
  dist.fill(-1);
  const start = game.player.y * game.w + game.player.x;
  dist[start] = 0;
  const queue = [start];
  let qi = 0;
  while (qi < queue.length) {
    const cur = queue[qi++]!;
    const cx = cur % game.w;
    const cy = (cur / game.w) | 0;
    for (const dir of DIRS) {
      const nx = cx + dir.x;
      const ny = cy + dir.y;
      if (!inBounds(game, nx, ny)) continue;
      const ni = ny * game.w + nx;
      if (dist[ni] !== -1) continue;
      if (!canStep(game, cx, cy, dir.x, dir.y)) continue;
      dist[ni] = (dist[cur] ?? 0) + 1;
      queue.push(ni);
    }
  }
  return dist;
}

function recomputeFov(game: Game): void {
  for (const tile of game.tiles) tile.visible = false;
  computeFov(
    game.player.x,
    game.player.y,
    game.fovRadius,
    game.w,
    game.h,
    (x, y) => tileAt(game, x, y).terrain === "wall",
    (x, y) => {
      const tile = tileAt(game, x, y);
      tile.visible = true;
      tile.seen = true;
    },
  );
}

function rollDamage(game: Game, atk: number, def: number): number {
  return Math.max(0, atk + game.rng.int(0, 2) - def);
}

function say(game: Game, text: string, kind: LogKind): void {
  const last = game.log[game.log.length - 1];
  if (last && last.text === text && last.kind === kind) {
    last.count += 1;
    return;
  }
  game.log.push({ text, kind, count: 1 });
  if (game.log.length > 80) game.log.shift();
}

function enemyAt(game: Game, x: number, y: number): Actor | undefined {
  return game.enemies.find((enemy) => enemy.alive && enemy.x === x && enemy.y === y);
}

function occupied(game: Game, x: number, y: number, ignore?: Actor): boolean {
  if (game.player.alive && game.player.x === x && game.player.y === y && game.player !== ignore) return true;
  return game.enemies.some((enemy) => enemy.alive && enemy !== ignore && enemy.x === x && enemy.y === y);
}

function canStep(game: Game, x: number, y: number, dx: number, dy: number): boolean {
  const nx = x + dx;
  const ny = y + dy;
  if (!inBounds(game, nx, ny) || !isFloor(game, nx, ny)) return false;
  if (dx !== 0 && dy !== 0 && (!isFloor(game, x + dx, y) || !isFloor(game, x, y + dy))) return false;
  return true;
}

function isFloor(game: Game, x: number, y: number): boolean {
  return inBounds(game, x, y) && tileAt(game, x, y).terrain === "floor";
}

function decorAt(game: Game): Game["tiles"][number]["decor"] {
  return tileAt(game, game.player.x, game.player.y).decor;
}

function tileAt(game: Game, x: number, y: number): Game["tiles"][number] {
  const tile = game.tiles[y * game.w + x];
  if (!tile) throw new Error(`No tile at ${x},${y}`);
  return tile;
}

function inBounds(game: Game, x: number, y: number): boolean {
  return x >= 0 && y >= 0 && x < game.w && y < game.h;
}
