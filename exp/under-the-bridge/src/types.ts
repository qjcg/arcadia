import type { Rng } from "./rng";

export type Point = { x: number; y: number };

export type Decor = "none" | "ice" | "water";

export type Tile = {
  terrain: "wall" | "floor";
  decor: Decor;
  /** Room index, or -1 for a corridor carved between rooms. */
  room: number;
  seen: boolean;
  visible: boolean;
};

export type Ai = "player" | "chase" | "skittish" | "lumber";

export type Actor = {
  id: number;
  name: string;
  logName: string;
  glyph: string;
  color: string;
  x: number;
  y: number;
  hp: number;
  maxHp: number;
  atk: number;
  def: number;
  level: number;
  xp: number;
  xpNext: number;
  xpReward: number;
  ai: Ai;
  focus: number;
  turnChance: number;
  hurt: string;
  defeat: string;
  alive: boolean;
};

export type ItemKind = "heal" | "weapon" | "armor" | "scroll" | "ticket";
export type ScrollEffect = "teleport" | "plow" | "map";

export type Item = {
  id: number;
  defId: string;
  name: string;
  glyph: string;
  color: string;
  kind: ItemKind;
  power: number;
  desc: string;
  useText: string;
  effect: ScrollEffect | null;
  x: number;
  y: number;
};

export type LogKind = "info" | "good" | "bad" | "warn" | "flavor";

export type LogLine = {
  text: string;
  kind: LogKind;
  count: number;
};

export type Phase = "play" | "dead" | "won";

export type ThemeColors = {
  wall: string;
  wallEdge: string;
  floorA: string;
  floorB: string;
  ice: string;
  water: string;
  fog: string;
  ink: string;
  accent: string;
};

export type LookText = {
  wall: string;
  floor: string;
  ice: string;
  water: string;
};

export type Game = {
  seed: number;
  rng: Rng;
  floor: number;
  deepest: number;
  phase: Phase;
  w: number;
  h: number;
  tiles: Tile[];
  player: Actor;
  enemies: Actor[];
  ground: Item[];
  inventory: Item[];
  weapon: Item | null;
  armor: Item | null;
  stairs: Point;
  log: LogLine[];
  turns: number;
  kills: number;
  healsUsed: number;
  cause: string;
  hasTicket: boolean;
  announceToken: number;
  announceTitle: string;
  announceSub: string;
  themeId: string;
  themeName: string;
  blurb: string;
  fovRadius: number;
  colors: ThemeColors;
  snow: boolean;
  confirmBoard: boolean;
  nextId: number;
  waits: string[];
  bump: string;
  look: LookText;
};

export const INVENTORY_CAP = 10;
