import * as assert from "./assert";
import { takeTurn } from "../src/bot";
import { clearLine, computeFov } from "../src/fov";
import {
  actBoard,
  actDescend,
  actMove,
  actTake,
  actUse,
  createGame,
  forceFloor,
  scoreOf,
} from "../src/game";
import type { Actor, Game, Item } from "../src/types";

const failures: string[] = [];

function check(name: string, fn: () => void): void {
  try {
    fn();
    console.log(`ok  ${name}`);
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    failures.push(`${name}: ${message}`);
    console.error(`FAIL ${name}: ${message}`);
  }
}

function reachable(game: Game): number {
  const width = game.w;
  const dist = new Int16Array(game.tiles.length);
  dist.fill(-1);
  const start = game.player.y * width + game.player.x;
  const goal = game.stairs.y * width + game.stairs.x;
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
    const cx = cur % width;
    const cy = (cur / width) | 0;
    for (const [dx, dy] of dirs) {
      const nx = cx + dx!;
      const ny = cy + dy!;
      if (nx < 0 || ny < 0 || nx >= game.w || ny >= game.h) continue;
      const ni = ny * width + nx;
      if (dist[ni] !== -1) continue;
      if (game.tiles[ni]?.terrain !== "floor") continue;
      dist[ni] = dist[cur]! + 1;
      queue.push(ni);
    }
  }
  return -1;
}

function openHall(game: Game): void {
  for (const tile of game.tiles) {
    tile.terrain = "floor";
    tile.decor = "none";
    tile.seen = true;
    tile.visible = true;
  }
  game.enemies = [];
  game.ground = [];
  game.player.x = 2;
  game.player.y = 2;
  game.player.hp = game.player.maxHp;
  game.player.alive = true;
  game.phase = "play";
}

function foe(partial: Partial<Actor> & Pick<Actor, "x" | "y">): Actor {
  return {
    id: 99,
    name: "Raccoon",
    logName: "raccoon",
    glyph: "r",
    color: "#d7b07a",
    hp: 30,
    maxHp: 30,
    atk: 3,
    def: 0,
    level: 0,
    xp: 0,
    xpNext: 0,
    xpReward: 6,
    ai: "chase",
    focus: 1,
    turnChance: 1,
    hurt: "The raccoon nips you for {n}.",
    defeat: "The raccoon scurries off.",
    alive: true,
    ...partial,
  };
}

function potion(x: number, y: number, power = 8): Item {
  return {
    id: 7,
    defId: "poutine",
    name: "Poutine",
    glyph: "+",
    color: "#f0c14a",
    kind: "heal",
    power,
    desc: "Hot.",
    useText: "You eat the poutine.",
    effect: null,
    x,
    y,
  };
}

check("fov sees an open square and stops at a wall", () => {
  const seen = new Set<string>();
  computeFov(5, 5, 4, 20, 20, () => false, (x, y) => seen.add(`${x},${y}`));
  assert.equal(seen.size, 81);
  const blocked = new Set<string>();
  computeFov(
    2,
    2,
    8,
    16,
    8,
    (x, y) => x === 5 && y === 2,
    (x, y) => blocked.add(`${x},${y}`),
  );
  assert.equal(blocked.has("5,2"), true);
  assert.equal(blocked.has("8,2"), false);
  assert.equal(
    clearLine(0, 0, 2, 2, (x, y) => (x === 1 && y === 0) || (x === 0 && y === 1)),
    false,
  );
});

check("same seed carves the same first street", () => {
  const left = createGame(42);
  const right = createGame(42);
  assert.deepEqual(left.stairs, right.stairs);
  assert.equal(left.player.x, right.player.x);
  assert.equal(left.player.y, right.player.y);
  assert.equal(left.themeId, "victoria");
});

check("floors stay connected, stocked, and themed", () => {
  const themes = ["victoria", "gare", "parc", "locks", "bridge", "vieux"];
  for (const seed of [1, 2, 3, 7, 11, 19, 42]) {
    const game = createGame(seed);
    for (let floor = 1; floor <= 6; floor++) {
      if (floor > 1) forceFloor(game, floor);
      assert.equal(game.floor, floor);
      assert.equal(game.themeId, themes[floor - 1]);
      assert.equal(game.tiles[game.player.y * game.w + game.player.x]?.terrain, "floor");
      assert.equal(game.tiles[game.stairs.y * game.w + game.stairs.x]?.terrain, "floor");
      assert.equal(game.tiles[game.stairs.y * game.w + game.stairs.x]?.decor, "none");
      const dist = reachable(game);
      assert.ok(dist >= 8, `seed ${seed} floor ${floor} stairs dist ${dist}`);
      const spots = new Set<string>();
      for (const enemy of game.enemies) {
        const key = `${enemy.x},${enemy.y}`;
        assert.equal(spots.has(key), false);
        spots.add(key);
        assert.notEqual(`${enemy.x},${enemy.y}`, `${game.player.x},${game.player.y}`);
        assert.equal(game.tiles[enemy.y * game.w + enemy.x]?.terrain, "floor");
      }
      const visible = game.tiles.filter((tile) => tile.visible).length;
      assert.ok(visible > 20 && visible < game.tiles.length * 0.45, `visible ${visible}`);
      if (floor === 1) assert.ok(game.ground.some((item) => item.kind === "heal"));
      if (floor === 6) assert.ok(game.ground.some((item) => item.kind === "ticket"));
    }
  }
});

check("ice slides, corners hold, and a bump is free", () => {
  const game = createGame(5);
  openHall(game);
  const width = game.w;
  game.tiles[2 * width + 3]!.decor = "ice";
  game.tiles[2 * width + 4]!.decor = "ice";
  game.tiles[2 * width + 5]!.decor = "ice";
  actMove(game, 1, 0);
  assert.equal(game.player.x, 6);
  assert.equal(game.player.y, 2);
  assert.ok(game.log.some((line) => line.text.includes("slide")));
  const turns = game.turns;
  game.tiles[2 * width + 7]!.terrain = "wall";
  actMove(game, 1, -1);
  assert.equal(game.player.x, 6);
  assert.equal(game.turns, turns);

  openHall(game);
  game.player.x = 2;
  game.player.y = 2;
  for (const x of [3, 4, 5, 6, 7]) game.tiles[2 * game.w + x]!.decor = "ice";
  game.stairs = { x: 6, y: 2 };
  actMove(game, 1, 0);
  assert.equal(game.player.x, 6, "a slide should stop on the stairs");
});

check("combat, healing, stairs, ticket, and the train", () => {
  const game = createGame(8);
  openHall(game);
  game.player.hp = 10;
  game.ground = [potion(3, 2, 8)];
  actMove(game, 1, 0);
  assert.equal(game.inventory.length, 1);
  assert.equal(game.inventory[0]?.name, "Poutine");
  actUse(game, 0);
  assert.equal(game.player.hp, 18);
  assert.equal(game.healsUsed, 1);
  assert.equal(game.inventory.length, 0);

  openHall(game);
  game.player.xp = game.player.xpNext - 1;
  const level = game.player.level;
  game.enemies = [foe({ x: 3, y: 2, hp: 1, maxHp: 1, xpReward: 4, atk: 0 })];
  actMove(game, 1, 0);
  assert.equal(game.player.level, level + 1);
  assert.equal(game.kills, 1);
  assert.equal(game.player.hp, game.player.maxHp);
  assert.ok(game.log.every((line) => !line.text.includes("{")));

  openHall(game);
  game.player.hp = 5;
  game.player.maxHp = 32;
  game.enemies = [foe({ x: 3, y: 2, hp: 80, maxHp: 80, atk: 40, def: 0 })];
  actMove(game, 1, 0);
  assert.equal(game.phase, "dead");
  assert.match(game.cause, /raccoon/);
  assert.ok(scoreOf(game) >= 0);

  const fresh = createGame(99);
  assert.equal(fresh.floor, 1);
  assert.equal(fresh.player.hp, fresh.player.maxHp);
  assert.equal(fresh.phase, "play");

  const stairs = createGame(4);
  const theme = stairs.themeId;
  stairs.enemies = [];
  stairs.player.x = stairs.stairs.x;
  stairs.player.y = stairs.stairs.y;
  actDescend(stairs);
  assert.equal(stairs.floor, 2);
  assert.notEqual(stairs.themeId, theme);
  assert.equal(stairs.phase, "play");

  forceFloor(stairs, 6, { heal: true });
  const ticket = stairs.ground.find((item) => item.kind === "ticket");
  if (!ticket) throw new Error("floor 6 did not place a return ticket");
  stairs.enemies = [];
  stairs.player.x = ticket.x;
  stairs.player.y = ticket.y;
  actTake(stairs);
  assert.equal(stairs.hasTicket, true);
  stairs.player.x = stairs.stairs.x;
  stairs.player.y = stairs.stairs.y;
  actBoard(stairs);
  assert.equal(stairs.phase, "play");
  assert.equal(stairs.confirmBoard, true);
  actBoard(stairs);
  assert.equal(stairs.phase, "won");
  assert.ok(scoreOf(stairs) >= 600);
});

check("a careful night reaches the park", () => {
  const results: string[] = [];
  let deep = 0;
  for (const seed of [1, 2, 4, 5, 8, 11, 17, 21]) {
    const game = createGame(seed);
    let steps = 0;
    while (game.phase === "play" && game.floor < 3 && steps < 2500) {
      takeTurn(game);
      steps += 1;
    }
    if (game.floor >= 3 || game.phase === "won") deep += 1;
    results.push(
      `seed ${seed} floor ${game.floor} ${game.phase} hp ${game.player.hp} lvl ${game.player.level} scattered ${game.kills} turns ${game.turns}`,
    );
  }
  console.log(results.join("\n"));
  assert.ok(deep >= 5, `only ${deep}/8 runs reached floor 3`);
});

check("deeper streets stay playable", () => {
  let best = 1;
  const notes: string[] = [];
  for (const seed of [4, 11, 21]) {
    const game = createGame(seed);
    let steps = 0;
    while (game.phase === "play" && game.floor < 6 && steps < 2000) {
      takeTurn(game);
      steps += 1;
    }
    best = Math.max(best, game.floor);
    notes.push(`seed ${seed} -> floor ${game.floor} ${game.phase} after ${steps} turns, hp ${game.player.hp}`);
  }
  console.log(notes.join("\n"));
  assert.ok(best >= 4, `deepest automated floor was ${best}`);
});

if (failures.length > 0) {
  throw new Error(`${failures.length} failed:\n${failures.join("\n")}`);
}
console.log("\nAll playthrough checks passed.");
