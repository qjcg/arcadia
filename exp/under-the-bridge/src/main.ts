import { applySuggestion, suggest, takeTurn, type Suggestion } from "./bot";
import {
  actBoard,
  actDescend,
  actMove,
  actTake,
  actUnequip,
  actUse,
  actWait,
  attackPower,
  createGame,
  defensePower,
  describe,
  foesInSight,
  forceFloor,
  onStairs,
  pathTo,
  scoreOf,
  ticketHere,
} from "./game";
import { createRenderer } from "./render";
import { INVENTORY_CAP, type Game, type Point } from "./types";

const titleScreen = must(document.querySelector<HTMLElement>("#title-screen"));
const playScreen = must(document.querySelector<HTMLElement>("#play-screen"));
const endScreen = must(document.querySelector<HTMLElement>("#end-screen"));
const helpModal = must(document.querySelector<HTMLElement>("#help-modal"));
const mapCanvas = must(document.querySelector<HTMLCanvasElement>("#map"));
const miniCanvas = must(document.querySelector<HTMLCanvasElement>("#minimap"));
const mapWrap = must(document.querySelector<HTMLElement>("#map-wrap"));
const look = must(document.querySelector<HTMLElement>("#look"));
const banner = must(document.querySelector<HTMLElement>("#banner"));
const bannerTitle = must(document.querySelector<HTMLElement>("#banner-title"));
const bannerSub = must(document.querySelector<HTMLElement>("#banner-sub"));
const inventory = must(document.querySelector<HTMLElement>("#inventory"));
const sight = must(document.querySelector<HTMLElement>("#sight"));
const log = must(document.querySelector<HTMLElement>("#log"));
const ticketCallout = must(document.querySelector<HTMLElement>("#ticket-callout"));
const soundBtn = must(document.querySelector<HTMLButtonElement>("#sound-btn"));
const weaponBtn = must(document.querySelector<HTMLButtonElement>("#weapon-btn"));
const armorBtn = must(document.querySelector<HTMLButtonElement>("#armor-btn"));

const renderer = createRenderer(mapCanvas, miniCanvas);
let game: Game | null = null;
let mode: "title" | "play" | "end" = "title";
let helpOpen = false;
let soundOn = localStorage.getItem("utb-sound") !== "off";
let dirty = false;
let walkQueue: Point[] = [];
let walkTimer = 0;
let bannerToken = -1;
let bannerTimer = 0;
let audio: AudioContext | null = null;
let hoverPoint: Point | null = null;

soundBtn.textContent = soundOn ? "Sound on" : "Sound off";

document.querySelector("#start-btn")?.addEventListener("click", () => begin());
document.querySelector("#help-btn")?.addEventListener("click", () => toggleHelp(true));
document.querySelector("#pad-help")?.addEventListener("click", () => toggleHelp(true));
document.querySelector("#help-close")?.addEventListener("click", () => toggleHelp(false));
soundBtn.addEventListener("click", () => {
  soundOn = !soundOn;
  localStorage.setItem("utb-sound", soundOn ? "on" : "off");
  soundBtn.textContent = soundOn ? "Sound on" : "Sound off";
  if (soundOn) blip(520, 0.06, "sine");
});
document.querySelector("#end-same")?.addEventListener("click", () => begin(game?.seed));
document.querySelector("#end-new")?.addEventListener("click", () => begin(randomSeed()));
document.querySelector("#pad-wait")?.addEventListener("click", () => run(() => game && actWait(game)));
document.querySelector("#pad-down")?.addEventListener("click", () => run(() => stairsAction()));
document.querySelector("#pad-take")?.addEventListener("click", () => run(() => game && actTake(game)));
weaponBtn.addEventListener("click", () => run(() => game && actUnequip(game, "weapon")));
armorBtn.addEventListener("click", () => run(() => game && actUnequip(game, "armor")));

for (const button of document.querySelectorAll<HTMLButtonElement>(".touch button[data-dir]")) {
  button.addEventListener("click", () => {
    const [dx, dy] = (button.dataset.dir ?? "0,0").split(",").map(Number);
    cancelWalk();
    run(() => game && actMove(game, dx ?? 0, dy ?? 0));
  });
}

window.addEventListener("keydown", onKey);
mapCanvas.addEventListener("mousemove", (event) => {
  if (!game || mode !== "play") return;
  const rect = mapCanvas.getBoundingClientRect();
  hoverPoint = renderer.tileAt(event.clientX - rect.left, event.clientY - rect.top);
  renderer.setHover(hoverPoint);
  look.textContent = hoverPoint ? describe(game, hoverPoint.x, hoverPoint.y) : "The river is somewhere above.";
});
mapCanvas.addEventListener("mouseleave", () => {
  hoverPoint = null;
  renderer.setHover(null);
});
mapCanvas.addEventListener("click", (event) => {
  if (!game || mode !== "play" || helpOpen) return;
  const rect = mapCanvas.getBoundingClientRect();
  const tile = renderer.tileAt(event.clientX - rect.left, event.clientY - rect.top);
  if (!tile) return;
  const path = pathTo(game, tile.x, tile.y);
  if (path.length === 0) return;
  walkQueue = path;
  stepWalk();
});

new ResizeObserver(() => renderer.resize()).observe(mapWrap);
window.addEventListener("resize", () => renderer.resize());

window.__utb = {
  get game() {
    return game;
  },
  begin,
  takeTurn() {
    run(() => game && takeTurn(game));
  },
  forceFloor(floor: number) {
    run(() => game && forceFloor(game, floor, { heal: true }));
  },
  actMove(dx: number, dy: number) {
    run(() => game && actMove(game, dx, dy));
  },
      suggest() {
        return game ? suggest(game) : null;
      },
      apply(suggestion: Suggestion) {
        run(() => game && applySuggestion(game, suggestion));
      },
      pathTo(x: number, y: number) {
        return game ? pathTo(game, x, y) : [];
      },
    };

requestAnimationFrame(frame);

function begin(seed?: number): void {
  const params = new URLSearchParams(location.search);
  const fromUrl = params.has("seed") ? Number(params.get("seed")) : undefined;
  const chosen = seed ?? (Number.isFinite(fromUrl) ? fromUrl : undefined);
  game = createGame(chosen);
  mode = "play";
  helpOpen = false;
  helpModal.hidden = true;
  endScreen.hidden = true;
  titleScreen.hidden = true;
  playScreen.hidden = false;
  bannerToken = -1;
  cancelWalk();
  renderer.resize();
  dirty = true;
  ensureAudio();
  blip(392, 0.08, "sine", 0.03);
  window.setTimeout(() => blip(523, 0.1, "sine", 0.03), 90);
}

function onKey(event: KeyboardEvent): void {
  if (event.metaKey || event.ctrlKey || event.altKey) return;
  const key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
  if (mode === "title") {
    if (key === "Enter" || key === " ") {
      event.preventDefault();
      begin();
    }
    return;
  }
  if (helpOpen) {
    if (key === "Escape" || key === "?" || key === "Enter") {
      event.preventDefault();
      toggleHelp(false);
    }
    return;
  }
  if (mode === "end") {
    if (key === "Enter" || key === "r") {
      event.preventDefault();
      begin(game?.seed);
    } else if (key === "n") {
      event.preventDefault();
      begin(randomSeed());
    }
    return;
  }
  if (key === "?") {
    event.preventDefault();
    toggleHelp(true);
    return;
  }
  const dir = direction(key, event.code);
  if (dir) {
    event.preventDefault();
    cancelWalk();
    run(() => game && actMove(game, dir[0], dir[1]));
    return;
  }
  if (key === " " || key === "." || event.code === "Numpad5") {
    event.preventDefault();
    cancelWalk();
    run(() => game && actWait(game));
    return;
  }
  if (key === "Enter" || key === ">" || event.code === "NumpadEnter") {
    event.preventDefault();
    cancelWalk();
    run(() => stairsAction());
    return;
  }
  if (key === "x") {
    event.preventDefault();
    cancelWalk();
    run(() => game && actDescend(game));
    return;
  }
  if (key === "g" || key === ",") {
    event.preventDefault();
    cancelWalk();
    run(() => game && actTake(game));
    return;
  }
  const slot = slotIndex(key);
  if (slot !== null) {
    event.preventDefault();
    run(() => game && actUse(game, slot));
  }
}

function stairsAction(): void {
  if (!game) return;
  if (onStairs(game) && game.hasTicket) actBoard(game);
  else actDescend(game);
}

function stepWalk(): void {
  if (!game || mode !== "play" || helpOpen || walkQueue.length === 0) {
    cancelWalk();
    return;
  }
  const next = walkQueue[0]!;
  const dx = next.x - game.player.x;
  const dy = next.y - game.player.y;
  if (Math.abs(dx) > 1 || Math.abs(dy) > 1) {
    cancelWalk();
    return;
  }
  const foe = game.enemies.some((enemy) => enemy.alive && enemy.x === next.x && enemy.y === next.y);
  walkQueue.shift();
  run(() => game && actMove(game, dx, dy));
  if (!game || game.phase !== "play" || foe || game.player.x !== next.x || game.player.y !== next.y) {
    cancelWalk();
    return;
  }
  if (walkQueue.length > 0) walkTimer = window.setTimeout(stepWalk, 85);
}

function cancelWalk(): void {
  walkQueue = [];
  if (walkTimer) window.clearTimeout(walkTimer);
  walkTimer = 0;
}

function run(fn: () => void): void {
  if (!game) return;
  const before = {
    hp: game.player.hp,
    phase: game.phase,
    floor: game.floor,
    kills: game.kills,
    level: game.player.level,
  };
  fn();
  if (!game) return;
  if (game.player.hp < before.hp) {
    blip(96, 0.09, "sawtooth", 0.04);
    mapWrap.classList.add("hurt");
    window.setTimeout(() => mapWrap.classList.remove("hurt"), 140);
  } else if (game.kills > before.kills) {
    blip(240, 0.05, "square", 0.03);
  }
  if (game.player.level > before.level) {
    blip(523, 0.07, "sine");
    window.setTimeout(() => blip(659, 0.09, "sine"), 80);
  } else if (game.floor !== before.floor) {
    blip(349, 0.07, "sine");
    window.setTimeout(() => blip(440, 0.09, "sine"), 90);
  }
  if (game.phase === "dead" && before.phase === "play") {
    blip(196, 0.16, "triangle", 0.04);
    window.setTimeout(() => blip(130, 0.28, "triangle", 0.04), 140);
  } else if (game.phase === "won" && before.phase === "play") {
    [523, 659, 784].forEach((freq, index) => window.setTimeout(() => blip(freq, 0.12, "sine"), index * 90));
  }
  dirty = true;
  if (game.phase !== "play") {
    mode = "end";
    cancelWalk();
    showEnd();
  }
}

function showEnd(): void {
  if (!game) return;
  endScreen.hidden = false;
  endScreen.classList.toggle("end-won", game.phase === "won");
  endScreen.classList.toggle("end-dead", game.phase === "dead");
  const kicker = must(document.querySelector<HTMLElement>("#end-kicker"));
  const title = must(document.querySelector<HTMLElement>("#end-title"));
  const cause = must(document.querySelector<HTMLElement>("#end-cause"));
  const stats = must(document.querySelector<HTMLElement>("#end-stats"));
  if (game.phase === "won") {
    kicker.textContent = "Dernier appel";
    title.textContent = "Bonne nuit, Saint-Lambert";
    cause.textContent = "You board the exo train with the return ticket crumpled in your mitt. The river stays where it is.";
  } else {
    kicker.textContent = "Missed the train";
    title.textContent = "The night keeps the town";
    cause.textContent = game.cause || "The cold finished the walk.";
  }
  const rows: [string, string][] = [
    ["Floor", `${game.floor} · ${game.themeName}`],
    ["Deepest", String(game.deepest)],
    ["Niveau", String(game.player.level)],
    ["Scattered", String(game.kills)],
    ["Turns", String(game.turns)],
    ["Meals", String(game.healsUsed)],
    ["Score", String(scoreOf(game))],
    ["Seed", String(game.seed)],
  ];
  stats.replaceChildren(
    ...rows.map(([label, value]) => {
      const wrap = document.createElement("div");
      const dt = document.createElement("dt");
      const dd = document.createElement("dd");
      dt.textContent = label;
      dd.textContent = value;
      wrap.append(dt, dd);
      return wrap;
    }),
  );
}

function sync(current: Game): void {
  document.documentElement.style.setProperty("--accent", current.colors.accent);
  text("#floor-kicker", `Floor ${current.floor}`);
  text("#floor-name", current.themeName);
  text("#hp-text", `${current.player.hp}/${current.player.maxHp}`);
  text("#xp-text", `Niveau ${current.player.level}`);
  text("#xp-num", `${current.player.xp}/${current.player.xpNext}`);
  text("#stat-atk", String(attackPower(current)));
  text("#stat-def", String(defensePower(current)));
  text("#stat-floor", String(current.floor));
  text("#stat-turns", String(current.turns));
  text("#seed-line", `Seed ${current.seed}`);
  const hp = must(document.querySelector<HTMLElement>("#hp-bar"));
  const xp = must(document.querySelector<HTMLElement>("#xp-bar"));
  hp.style.width = `${Math.max(0, (current.player.hp / current.player.maxHp) * 100)}%`;
  xp.style.width = `${Math.max(0, (current.player.xp / current.player.xpNext) * 100)}%`;
  weaponBtn.textContent = current.weapon ? `${current.weapon.name}  +${current.weapon.power} ATK` : "Fists  +0";
  armorBtn.textContent = current.armor ? `${current.armor.name}  +${current.armor.power} DEF` : "Thin coat  +0";
  weaponBtn.disabled = !current.weapon;
  armorBtn.disabled = !current.armor;

  inventory.replaceChildren();
  if (current.inventory.length === 0) {
    const empty = document.createElement("p");
    empty.className = "empty";
    empty.textContent = `Pockets empty (0/${INVENTORY_CAP}).`;
    inventory.append(empty);
  } else {
    current.inventory.forEach((item, index) => {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "slot";
      const glyph = document.createElement("span");
      glyph.className = "glyph";
      glyph.textContent = item.glyph;
      glyph.style.color = item.color;
      const name = document.createElement("span");
      name.textContent = item.name;
      const meta = document.createElement("span");
      meta.className = "meta";
      meta.textContent = `${index === 9 ? "0" : index + 1} · ${itemMeta(item.kind, item.power)}`;
      button.append(glyph, name, meta);
      button.addEventListener("click", () => run(() => game && actUse(game, index)));
      inventory.append(button);
    });
  }

  const foes = foesInSight(current);
  sight.replaceChildren();
  if (foes.length === 0) {
    const empty = document.createElement("li");
    empty.className = "empty";
    empty.textContent = "The street looks empty.";
    sight.append(empty);
  } else {
    for (const foe of foes) {
      const li = document.createElement("li");
      const button = document.createElement("button");
      button.type = "button";
      button.textContent = `${foe.glyph} ${foe.name}  ${foe.hp}/${foe.maxHp}`;
      button.style.color = foe.color;
      button.addEventListener("click", () => {
        if (!game) return;
        const path = pathTo(game, foe.x, foe.y);
        if (path.length === 0) return;
        walkQueue = path;
        stepWalk();
      });
      li.append(button);
      sight.append(li);
    }
  }

  log.replaceChildren();
  for (const line of current.log.slice(-12)) {
    const li = document.createElement("li");
    li.className = line.kind;
    li.textContent = line.count > 1 ? `${line.text} ×${line.count}` : line.text;
    log.append(li);
  }
  log.scrollTop = log.scrollHeight;

  const ticket = current.ground.find((item) => item.kind === "ticket");
  const ticketSeen = ticket ? current.tiles[ticket.y * current.w + ticket.x]?.visible : false;
  if (current.hasTicket) {
    ticketCallout.hidden = false;
    ticketCallout.textContent = "Billet de retour in hand. Enter on the stairs boards the train. X goes deeper.";
  } else if (ticketHere(current)) {
    ticketCallout.hidden = false;
    ticketCallout.textContent = "The return ticket is at your feet. Press G.";
  } else if (ticketSeen) {
    ticketCallout.hidden = false;
    ticketCallout.textContent = "You can see the billet de retour.";
  } else {
    ticketCallout.hidden = true;
  }

  const focus = hoverPoint ?? { x: current.player.x, y: current.player.y };
  look.textContent = describe(current, focus.x, focus.y);

  if (current.announceToken !== bannerToken) {
    bannerToken = current.announceToken;
    banner.hidden = false;
    bannerTitle.textContent = current.announceTitle;
    bannerSub.textContent = current.announceSub;
    window.clearTimeout(bannerTimer);
    bannerTimer = window.setTimeout(() => {
      banner.hidden = true;
    }, 2200);
  }
}

function frame(now: number): void {
  if (game && mode !== "title") renderer.draw(game, now);
  if (dirty && game) {
    sync(game);
    dirty = false;
  }
  requestAnimationFrame(frame);
}

function toggleHelp(open: boolean): void {
  helpOpen = open;
  helpModal.hidden = !open;
  if (open) cancelWalk();
}

function direction(key: string, code: string): [number, number] | null {
  const keys: Record<string, [number, number]> = {
    ArrowUp: [0, -1],
    ArrowDown: [0, 1],
    ArrowLeft: [-1, 0],
    ArrowRight: [1, 0],
    w: [0, -1],
    a: [-1, 0],
    s: [0, 1],
    d: [1, 0],
    k: [0, -1],
    h: [-1, 0],
    j: [0, 1],
    l: [1, 0],
    y: [-1, -1],
    u: [1, -1],
    b: [-1, 1],
    n: [1, 1],
  };
  const codes: Record<string, [number, number]> = {
    Numpad8: [0, -1],
    Numpad2: [0, 1],
    Numpad4: [-1, 0],
    Numpad6: [1, 0],
    Numpad7: [-1, -1],
    Numpad9: [1, -1],
    Numpad1: [-1, 1],
    Numpad3: [1, 1],
  };
  return keys[key] ?? codes[code] ?? null;
}

function slotIndex(key: string): number | null {
  if (key >= "1" && key <= "9") return Number(key) - 1;
  if (key === "0") return 9;
  return null;
}

function itemMeta(kind: string, power: number): string {
  if (kind === "heal") return `+${power} HP`;
  if (kind === "weapon") return `+${power} ATK`;
  if (kind === "armor") return `+${power} DEF`;
  if (kind === "ticket") return "ride home";
  return "scroll";
}

function text(selector: string, value: string): void {
  const node = document.querySelector(selector);
  if (node) node.textContent = value;
}

function blip(freq: number, dur: number, type: OscillatorType, gain = 0.028): void {
  const ctx = ensureAudio();
  if (!ctx) return;
  const time = ctx.currentTime;
  const osc = ctx.createOscillator();
  const amp = ctx.createGain();
  osc.type = type;
  osc.frequency.value = freq;
  amp.gain.setValueAtTime(gain, time);
  amp.gain.exponentialRampToValueAtTime(0.0001, time + dur);
  osc.connect(amp);
  amp.connect(ctx.destination);
  osc.start(time);
  osc.stop(time + dur + 0.02);
}

function ensureAudio(): AudioContext | null {
  if (!soundOn) return null;
  audio ??= new AudioContext();
  if (audio.state === "suspended") void audio.resume();
  return audio;
}

function randomSeed(): number {
  return (Math.floor(Math.random() * 1_000_000_000) >>> 0) || 1;
}

function must<T>(node: T | null): T {
  if (node === null) throw new Error("Missing a page element.");
  return node;
}

declare global {
  interface Window {
    __utb?: {
      readonly game: Game | null;
      begin: (seed?: number) => void;
      takeTurn: () => void;
      forceFloor: (floor: number) => void;
      actMove: (dx: number, dy: number) => void;
      suggest: () => Suggestion | null;
      apply: (suggestion: Suggestion) => void;
      pathTo: (x: number, y: number) => Point[];
    };
  }
}
