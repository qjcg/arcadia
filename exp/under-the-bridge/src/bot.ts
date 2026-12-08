import {
  actBoard,
  actDescend,
  actMove,
  actTake,
  actUse,
  actWait,
  foesInSight,
  meleeVector,
  onStairs,
  openNeighbors,
  pathTo,
  ticketHere,
} from "./game";
import { chebyshev } from "./map";
import type { Actor, Game, Item, Point } from "./types";

export type Suggestion =
  | { type: "move"; dx: number; dy: number }
  | { type: "wait" }
  | { type: "use"; index: number }
  | { type: "equip"; index: number }
  | { type: "descend" }
  | { type: "board" }
  | { type: "take" };

export function suggest(game: Game): Suggestion {
  if (game.phase !== "play") return { type: "wait" };
  const gear = upgradeIndex(game);
  if (gear >= 0) return { type: "equip", index: gear };
  const heal = healIndex(game);
  if (heal >= 0) return { type: "use", index: heal };
  const sight = foesInSight(game);
  if (game.player.hp / game.player.maxHp < 0.4 && sight.length > 0) {
    const card = effectIndex(game, "teleport");
    if (card >= 0) return { type: "use", index: card };
  }
  if (sight.length >= 3 && game.player.hp / game.player.maxHp < 0.8) {
    const plow = effectIndex(game, "plow");
    if (plow >= 0) return { type: "use", index: plow };
  }
  const adjacent = adjacentFoes(game);
  if (adjacent.length > 0) {
    if (game.player.hp / game.player.maxHp <= 0.3) {
      const away = stepAway(game, adjacent[0]!);
      if (away) return { type: "move", dx: away.x, dy: away.y };
    }
    const target = adjacent.slice().sort((a, b) => a.hp - b.hp)[0]!;
    const vector = meleeVector(game, target.x, target.y);
    if (vector) return { type: "move", dx: vector.x, dy: vector.y };
  }
  if (ticketHere(game)) return { type: "take" };
  const item = nearestItem(game);
  if (item) {
    const step = firstStep(game, item.x, item.y);
    if (step) return { type: "move", dx: step.x - game.player.x, dy: step.y - game.player.y };
  }
  if (onStairs(game)) {
    if (game.hasTicket) return { type: "board" };
    return { type: "descend" };
  }
  const towardStairs = firstStep(game, game.stairs.x, game.stairs.y);
  if (towardStairs) {
    return { type: "move", dx: towardStairs.x - game.player.x, dy: towardStairs.y - game.player.y };
  }
  const foe = nearestEnemy(game);
  if (foe) {
    const step = firstStep(game, foe.x, foe.y);
    if (step) return { type: "move", dx: step.x - game.player.x, dy: step.y - game.player.y };
  }
  return { type: "wait" };
}

export function applySuggestion(game: Game, suggestion: Suggestion): void {
  switch (suggestion.type) {
    case "move":
      actMove(game, suggestion.dx, suggestion.dy);
      break;
    case "wait":
      actWait(game);
      break;
    case "use":
    case "equip":
      actUse(game, suggestion.index);
      break;
    case "descend":
      actDescend(game);
      break;
    case "board":
      actBoard(game);
      break;
    case "take":
      actTake(game);
      break;
  }
}

export function takeTurn(game: Game): void {
  if (game.phase !== "play") return;
  for (let guard = 0; guard < 4; guard++) {
    const suggestion = suggest(game);
    applySuggestion(game, suggestion);
    if (suggestion.type !== "equip") return;
  }
}

function upgradeIndex(game: Game): number {
  let weaponAt = -1;
  let armorAt = -1;
  let weaponPower = game.weapon?.power ?? 0;
  let armorPower = game.armor?.power ?? 0;
  game.inventory.forEach((item, index) => {
    if (item.kind === "weapon" && item.power > weaponPower) {
      weaponPower = item.power;
      weaponAt = index;
    }
    if (item.kind === "armor" && item.power > armorPower) {
      armorPower = item.power;
      armorAt = index;
    }
  });
  if (weaponAt >= 0) return weaponAt;
  return armorAt;
}

function healIndex(game: Game): number {
  const ratio = game.player.hp / game.player.maxHp;
  if (ratio > 0.55) return -1;
  let best = -1;
  let bestPower = ratio < 0.35 ? -1 : 999;
  game.inventory.forEach((item, index) => {
    if (item.kind !== "heal") return;
    if (ratio < 0.35) {
      if (item.power > bestPower) {
        bestPower = item.power;
        best = index;
      }
    } else if (item.power < bestPower) {
      bestPower = item.power;
      best = index;
    }
  });
  return best;
}

function effectIndex(game: Game, effect: NonNullable<Item["effect"]>): number {
  return game.inventory.findIndex((item) => item.effect === effect);
}

function adjacentFoes(game: Game): Actor[] {
  return game.enemies.filter((enemy) => enemy.alive && meleeVector(game, enemy.x, enemy.y));
}

function stepAway(game: Game, foe: Actor): Point | null {
  let best: Point | null = null;
  let bestDist = chebyshev(game.player.x, game.player.y, foe.x, foe.y);
  for (const spot of openNeighbors(game)) {
    const dist = chebyshev(spot.x, spot.y, foe.x, foe.y);
    if (dist > bestDist) {
      bestDist = dist;
      best = { x: spot.x - game.player.x, y: spot.y - game.player.y };
    }
  }
  return best;
}

function nearestItem(game: Game): Item | null {
  let best: Item | null = null;
  let bestDist = 999;
  for (const item of game.ground) {
    if (item.kind === "ticket") continue;
    if (game.inventory.length >= 10 && item.kind !== "weapon" && item.kind !== "armor") continue;
    if (item.kind === "weapon" && item.power <= (game.weapon?.power ?? 0) && game.inventory.length >= 10) continue;
    if (item.kind === "armor" && item.power <= (game.armor?.power ?? 0) && game.inventory.length >= 10) continue;
    const dist = chebyshev(game.player.x, game.player.y, item.x, item.y);
    if (dist === 0) continue;
    const visible = game.tiles[item.y * game.w + item.x]?.visible;
    const score = dist + (visible ? 0 : 8);
    if (score < bestDist) {
      bestDist = score;
      best = item;
    }
  }
  if (best && bestDist > 14 && !game.tiles[best.y * game.w + best.x]?.visible) return null;
  return best;
}

function nearestEnemy(game: Game): Actor | null {
  let best: Actor | null = null;
  let bestDist = 999;
  for (const enemy of game.enemies) {
    if (!enemy.alive) continue;
    const dist = chebyshev(game.player.x, game.player.y, enemy.x, enemy.y);
    if (dist < bestDist) {
      bestDist = dist;
      best = enemy;
    }
  }
  return best;
}

function firstStep(game: Game, x: number, y: number): Point | null {
  return pathTo(game, x, y)[0] ?? null;
}
