import type { Ai, ItemKind, ScrollEffect, ThemeColors } from "./types";

export type EnemyDef = {
  id: string;
  name: string;
  logName: string;
  glyph: string;
  color: string;
  hp: number;
  atk: number;
  def: number;
  xp: number;
  ai: Ai;
  focus: number;
  turnChance: number;
  minFloor: number;
  weight: number;
  hurt: string;
  defeat: string;
};

export type ItemDef = {
  id: string;
  name: string;
  glyph: string;
  color: string;
  kind: ItemKind;
  power: number;
  weight: number;
  minFloor: number;
  desc: string;
  useText: string;
  effect: ScrollEffect | null;
};

export type ThemeDef = {
  id: string;
  name: string;
  guide: string;
  blurb: string;
  enemies: string[];
  fov: number;
  ice: number;
  water: number;
  snow: boolean;
  colors: ThemeColors;
  look: { wall: string; floor: string; ice: string; water: string };
  bump: string;
  waits: string[];
};

export const ENEMIES: EnemyDef[] = [
  {
    id: "pigeon",
    name: "Station pigeon",
    logName: "station pigeon",
    glyph: "p",
    color: "#d5dde4",
    hp: 4,
    atk: 2,
    def: 0,
    xp: 3,
    ai: "skittish",
    focus: 0.55,
    turnChance: 1,
    minFloor: 1,
    weight: 3,
    hurt: "The pigeon flaps into your face for {n}.",
    defeat: "The pigeon evacuates to a rafter.",
  },
  {
    id: "cone",
    name: "Orange cone",
    logName: "orange cone",
    glyph: "c",
    color: "#ff8a2a",
    hp: 9,
    atk: 2,
    def: 2,
    xp: 5,
    ai: "lumber",
    focus: 0.85,
    turnChance: 0.55,
    minFloor: 1,
    weight: 3,
    hurt: "The cone rocks into your shin for {n}.",
    defeat: "The cone topples and goes still.",
  },
  {
    id: "suitcase",
    name: "Rolling suitcase",
    logName: "rolling suitcase",
    glyph: "v",
    color: "#c49262",
    hp: 6,
    atk: 2,
    def: 0,
    xp: 4,
    ai: "chase",
    focus: 0.8,
    turnChance: 1,
    minFloor: 1,
    weight: 2,
    hurt: "The suitcase wheels over your foot for {n}.",
    defeat: "The suitcase pops a wheel and gives up.",
  },
  {
    id: "commuter",
    name: "Late commuter",
    logName: "late commuter",
    glyph: "h",
    color: "#7eb6d8",
    hp: 8,
    atk: 3,
    def: 1,
    xp: 6,
    ai: "chase",
    focus: 0.9,
    turnChance: 1,
    minFloor: 1,
    weight: 2,
    hurt: "Pardon — the commuter's bag clips you for {n}.",
    defeat: "The commuter remembers a meeting and hurries off.",
  },
  {
    id: "gull",
    name: "Hungry gull",
    logName: "hungry gull",
    glyph: "g",
    color: "#f7f7f2",
    hp: 5,
    atk: 3,
    def: 0,
    xp: 4,
    ai: "skittish",
    focus: 0.7,
    turnChance: 1,
    minFloor: 2,
    weight: 3,
    hurt: "A goéland dives. Peck for {n}.",
    defeat: "The gull peels away toward the river.",
  },
  {
    id: "raccoon",
    name: "Raccoon",
    logName: "raccoon",
    glyph: "r",
    color: "#d7b07a",
    hp: 10,
    atk: 4,
    def: 0,
    xp: 7,
    ai: "chase",
    focus: 0.95,
    turnChance: 1,
    minFloor: 2,
    weight: 3,
    hurt: "The raton laveur chitters and claws you for {n}.",
    defeat: "The raccoon scurries into a drain.",
  },
  {
    id: "goose",
    name: "Bernache",
    logName: "bernache",
    glyph: "G",
    color: "#e2c56a",
    hp: 12,
    atk: 5,
    def: 1,
    xp: 9,
    ai: "chase",
    focus: 1,
    turnChance: 1,
    minFloor: 3,
    weight: 3,
    hurt: "The bernache hisses and wings you for {n}.",
    defeat: "The bernache honks off, dignity intact.",
  },
  {
    id: "shovel",
    name: "Lost shovel",
    logName: "lost shovel",
    glyph: "s",
    color: "#c5d4de",
    hp: 8,
    atk: 4,
    def: 0,
    xp: 7,
    ai: "chase",
    focus: 0.85,
    turnChance: 0.9,
    minFloor: 5,
    weight: 2,
    hurt: "The shovel clangs you for {n}.",
    defeat: "The shovel clatters flat.",
  },
  {
    id: "snowbank",
    name: "Snowbank",
    logName: "snowbank",
    glyph: "b",
    color: "#e7f1f6",
    hp: 14,
    atk: 3,
    def: 3,
    xp: 8,
    ai: "lumber",
    focus: 0.75,
    turnChance: 0.5,
    minFloor: 5,
    weight: 3,
    hurt: "The banc de neige slumps onto you for {n}.",
    defeat: "The snowbank collapses into ordinary snow.",
  },
  {
    id: "plow",
    name: "Rogue snowplow",
    logName: "rogue snowplow",
    glyph: "P",
    color: "#f0c14a",
    hp: 18,
    atk: 7,
    def: 2,
    xp: 16,
    ai: "lumber",
    focus: 1,
    turnChance: 0.8,
    minFloor: 5,
    weight: 1,
    hurt: "The chasse-neige revs and bumps you for {n}.",
    defeat: "The chasse-neige stalls and goes quiet.",
  },
];

export const ITEMS: ItemDef[] = [
  {
    id: "cafe",
    name: "Café",
    glyph: "+",
    color: "#e0a15a",
    kind: "heal",
    power: 8,
    weight: 4,
    minFloor: 1,
    desc: "A café from an Avenue Victoria counter. Small, hot, serious.",
    useText: "You drink the café. The night gets a little sharper.",
    effect: null,
  },
  {
    id: "beaver",
    name: "Queue de castor",
    glyph: "+",
    color: "#e7b98a",
    kind: "heal",
    power: 8,
    weight: 3,
    minFloor: 1,
    desc: "A beaver tail, cinnamon sugar still stuck to the paper.",
    useText: "Cinnamon sugar everywhere. Worth it.",
    effect: null,
  },
  {
    id: "poutine",
    name: "Poutine",
    glyph: "+",
    color: "#f0c14a",
    kind: "heal",
    power: 14,
    weight: 3,
    minFloor: 1,
    desc: "Fries, curds, gravy. A whole argument, settled.",
    useText: "Hot poutine. Tabarnouche, that's better.",
    effect: null,
  },
  {
    id: "tire",
    name: "Tire d'érable",
    glyph: "+",
    color: "#f6e2b0",
    kind: "heal",
    power: 20,
    weight: 2,
    minFloor: 3,
    desc: "Maple taffy on snow. Sweet, stubborn, local.",
    useText: "Tire d'érable, snow still in the paper.",
    effect: null,
  },
  {
    id: "baguette",
    name: "Baguette",
    glyph: ")",
    color: "#f0ddb0",
    kind: "weapon",
    power: 1,
    weight: 2,
    minFloor: 1,
    desc: "Crusty. Somehow a weapon. +1 ATK.",
    useText: "You hold it like you mean it.",
    effect: null,
  },
  {
    id: "pelle",
    name: "Pelle",
    glyph: ")",
    color: "#d5e0e8",
    kind: "weapon",
    power: 3,
    weight: 2,
    minFloor: 1,
    desc: "A snow shovel with a good edge. +3 ATK.",
    useText: "Practical, like February.",
    effect: null,
  },
  {
    id: "hockey",
    name: "Bâton de hockey",
    glyph: ")",
    color: "#f4f7fb",
    kind: "weapon",
    power: 4,
    weight: 2,
    minFloor: 2,
    desc: "A well-taped hockey stick. +4 ATK.",
    useText: "Tape on the blade, winter in the hands.",
    effect: null,
  },
  {
    id: "mitaines",
    name: "Mitaines",
    glyph: "[",
    color: "#e07a8a",
    kind: "armor",
    power: 1,
    weight: 2,
    minFloor: 1,
    desc: "Wool mittens, one thumb already thin. +1 DEF.",
    useText: "Fingers found.",
    effect: null,
  },
  {
    id: "tuque",
    name: "Tuque",
    glyph: "[",
    color: "#e23d4a",
    kind: "armor",
    power: 2,
    weight: 3,
    minFloor: 1,
    desc: "A red tuque. Ears saved. +2 DEF.",
    useText: "The pompon means business.",
    effect: null,
  },
  {
    id: "manteau",
    name: "Manteau",
    glyph: "[",
    color: "#8eafd4",
    kind: "armor",
    power: 3,
    weight: 1,
    minFloor: 3,
    desc: "A proper winter coat. +3 DEF.",
    useText: "The wind has to work for it now.",
    effect: null,
  },
  {
    id: "opus",
    name: "Carte OPUS",
    glyph: "?",
    color: "#f0d56a",
    kind: "scroll",
    power: 0,
    weight: 2,
    minFloor: 1,
    desc: "A regional transit card. It still beeps down here.",
    useText: "You tap the carte OPUS. The concourse folds.",
    effect: "teleport",
  },
  {
    id: "deneige",
    name: "Ordre de déneigement",
    glyph: "?",
    color: "#9fd4e4",
    kind: "scroll",
    power: 4,
    weight: 1,
    minFloor: 2,
    desc: "A municipal snow-clearing order. It works on things that aren't snow.",
    useText: "Salt and steel roar down the lane.",
    effect: "plow",
  },
  {
    id: "carte",
    name: "Carte du quartier",
    glyph: "?",
    color: "#e6d7b0",
    kind: "scroll",
    power: 0,
    weight: 1,
    minFloor: 1,
    desc: "A tourist map of Saint-Lambert. The streets are still on it.",
    useText: "You unfold the map. The town remembers itself.",
    effect: "map",
  },
];

export const TICKET: ItemDef = {
  id: "ticket",
  name: "Billet de retour",
  glyph: "=",
  color: "#ffe08a",
  kind: "ticket",
  power: 0,
  weight: 0,
  minFloor: 6,
  desc: "A return ticket for the exo train. Still warm.",
  useText: "The last train home.",
  effect: null,
};

export const THEMES: ThemeDef[] = [
  {
    id: "victoria",
    name: "Avenue Victoria",
    guide: "Shops, sidewalks, orange cones",
    blurb: "The shop windows are still lit. Something in a cone vest has the sidewalk.",
    enemies: ["pigeon", "cone", "suitcase", "commuter"],
    fov: 8,
    ice: 0.05,
    water: 0,
    snow: false,
    colors: {
      wall: "#6e3c34",
      wallEdge: "#c4846a",
      floorA: "#3c342c",
      floorB: "#332c26",
      ice: "#b7cdd8",
      water: "#245868",
      fog: "#120e0c",
      ink: "#1a1412",
      accent: "#e08a4a",
    },
    look: {
      wall: "A shuttered shopfront on Avenue Victoria.",
      floor: "Wet sidewalk, salt and old gum.",
      ice: "A polished patch of sidewalk ice.",
      water: "A puddle with a receipt floating in it.",
    },
    bump: "A shuttered shopfront. Closed, like it means it.",
    waits: [
      "A neon sign ticks. OUVERT, then not.",
      "Somewhere a dishwasher finishes its cycle.",
      "Salt crunches under a boot that isn't yours.",
      "The smell of coffee leaks out of a dark café.",
    ],
  },
  {
    id: "gare",
    name: "Gare Saint-Lambert",
    guide: "Platforms, pigeons, the late train",
    blurb: "The departure board flickers: RETARDÉ. It has been flickering for a long time.",
    enemies: ["pigeon", "suitcase", "commuter", "gull"],
    fov: 9,
    ice: 0.08,
    water: 0,
    snow: false,
    colors: {
      wall: "#3c4652",
      wallEdge: "#93a4b4",
      floorA: "#2a313a",
      floorB: "#242b33",
      ice: "#c5d7e2",
      water: "#245868",
      fog: "#0e1216",
      ink: "#14181e",
      accent: "#8eb4d4",
    },
    look: {
      wall: "Station concrete, posters peeled at the corners.",
      floor: "Platform tile, a yellow line worn thin.",
      ice: "Ice on the platform edge. Mind the gap, and the ice.",
      water: "Meltwater in the track bed.",
    },
    bump: "A concrete pillar. Trains somewhere behind it.",
    waits: [
      "A speaker clears its throat and says nothing.",
      "Correspondance. The word hangs in the cold.",
      "An RTL bus sighs somewhere above the station.",
      "Your OPUS card is warm in your pocket. Odd.",
    ],
  },
  {
    id: "parc",
    name: "Parc de la Voie Maritime",
    guide: "Paths, raccoons, territorial geese",
    blurb: "The park path crunches. A bernache has decided the path is hers.",
    enemies: ["raccoon", "goose", "pigeon", "gull"],
    fov: 8,
    ice: 0.12,
    water: 0,
    snow: true,
    colors: {
      wall: "#1c3a2c",
      wallEdge: "#4e8a5c",
      floorA: "#243028",
      floorB: "#1c2820",
      ice: "#d5e6ee",
      water: "#1d4e44",
      fog: "#0c1210",
      ink: "#101612",
      accent: "#7dae78",
    },
    look: {
      wall: "Cedar fence and a hedge gone feral.",
      floor: "Park path, frozen leaves, goose opinion.",
      ice: "A slick of ice under the snow dust.",
      water: "A dark patch of seaway, off the path.",
    },
    bump: "Fence, hedge, and a very firm no.",
    waits: [
      "The seaway path is a pale line through the trees.",
      "Something small rolls a compost bin, thoughtfully.",
      "A wind off the river, the way it blows toward Preville.",
      "Honk. Then polite silence. Then another honk.",
    ],
  },
  {
    id: "locks",
    name: "Écluse de Saint-Lambert",
    guide: "Seaway lock, gulls, black water",
    blurb: "The lock gates groan. Gulls circle like they pay taxes here.",
    enemies: ["gull", "raccoon", "goose", "commuter"],
    fov: 8,
    ice: 0.04,
    water: 0.22,
    snow: false,
    colors: {
      wall: "#1a3c48",
      wallEdge: "#4ea0b0",
      floorA: "#16343c",
      floorB: "#102c34",
      ice: "#c9dde6",
      water: "#1a6070",
      fog: "#0a1418",
      ink: "#0e181c",
      accent: "#6ec4c8",
    },
    look: {
      wall: "Lock concrete, cold and damp, bolted to the river.",
      floor: "A service walk above the Saint-Lambert lock.",
      ice: "Rime on the rail. Don't lick it.",
      water: "Seaway water, black, moving without a sound.",
    },
    bump: "Lock concrete. The river is on the other side.",
    waits: [
      "A gate booms, far below, like a door in a ship.",
      "Diesel and river mud. The seaway doing its job.",
      "A gull laughs, which is not a comforting sound.",
      "Montreal's lights sit across the water, unhelpful.",
    ],
  },
  {
    id: "bridge",
    name: "Sous le Pont Victoria",
    guide: "Iron, ice, and a plow with no road",
    blurb: "Iron overhead, ice underfoot. A snowplow idles where no road should be.",
    enemies: ["cone", "snowbank", "shovel", "plow", "raccoon"],
    fov: 7,
    ice: 0.42,
    water: 0,
    snow: true,
    colors: {
      wall: "#2a3144",
      wallEdge: "#8b95ad",
      floorA: "#1a2030",
      floorB: "#141824",
      ice: "#9ec0d4",
      water: "#245868",
      fog: "#090c14",
      ink: "#10131c",
      accent: "#a8b4d4",
    },
    look: {
      wall: "Riveted iron. The Victoria Bridge stays put.",
      floor: "Packed snow and cinders under the span.",
      ice: "Glare ice. The bridge drips, then freezes.",
      water: "A dark seep along the abutment.",
    },
    bump: "Riveted iron. You are under the bridge, not through it.",
    waits: [
      "A train crosses above. The whole night rattles.",
      "Déneigement, somewhere close. The blade scrapes.",
      "Wind comes down the river and under the span.",
      "Your breath fogs and then freezes on the scarf.",
    ],
  },
  {
    id: "vieux",
    name: "Vieux-Saint-Lambert",
    guide: "Old streets, snowbanks, the way home",
    blurb: "Heritage houses, new snow. Someone left a way home in the drift.",
    enemies: ["snowbank", "raccoon", "shovel", "goose", "plow"],
    fov: 8,
    ice: 0.28,
    water: 0,
    snow: true,
    colors: {
      wall: "#4a4038",
      wallEdge: "#d5e2ea",
      floorA: "#2e343c",
      floorB: "#262c34",
      ice: "#d7e7f0",
      water: "#245868",
      fog: "#101216",
      ink: "#16181c",
      accent: "#d7b56d",
    },
    look: {
      wall: "A stone house wall, shutters closed, snow on the sill.",
      floor: "An old street, plowed once and then forgotten.",
      ice: "The kind of ice that knows your name.",
      water: "Slush, which is just ice with opinions.",
    },
    bump: "Stone and shutter. The house is not receiving.",
    waits: [
      "A porch light considers coming on, then doesn't.",
      "Snow ticks on a wreath somebody forgot to take in.",
      "You can almost hear Riverside, and then you can't.",
      "The town you know is one staircase away. Maybe.",
    ],
  },
];

const ENEMY_BY_ID = new Map(ENEMIES.map((enemy) => [enemy.id, enemy]));
const ITEM_BY_ID = new Map(ITEMS.map((item) => [item.id, item]));

export function enemyDef(id: string): EnemyDef {
  const found = ENEMY_BY_ID.get(id);
  if (!found) throw new Error(`Unknown enemy ${id}`);
  return found;
}

export function itemDef(id: string): ItemDef {
  if (id === TICKET.id) return TICKET;
  const found = ITEM_BY_ID.get(id);
  if (!found) throw new Error(`Unknown item ${id}`);
  return found;
}

export function themeFor(floor: number): ThemeDef {
  const theme = THEMES[(floor - 1) % THEMES.length]!;
  return theme;
}
