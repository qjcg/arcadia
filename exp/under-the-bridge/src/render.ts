import type { Game, Point } from "./types";

export type Renderer = {
  resize(): void;
  draw(game: Game, now: number): void;
  setHover(point: Point | null): void;
  tileAt(px: number, py: number): Point | null;
};

type Flake = { x: number; y: number; v: number; r: number; o: number };

type Layout = {
  tile: number;
  cols: number;
  rows: number;
  ox: number;
  oy: number;
  camX: number;
  camY: number;
  viewW: number;
  viewH: number;
};

export function createRenderer(canvas: HTMLCanvasElement, minimap: HTMLCanvasElement): Renderer {
  const ctx = canvas.getContext("2d");
  const mini = minimap.getContext("2d");
  if (!ctx || !mini) throw new Error("Canvas is not available.");
  const reduce = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  let hover: Point | null = null;
  let viewW = 1;
  let viewH = 1;
  let layout: Layout = { tile: 32, cols: 1, rows: 1, ox: 0, oy: 0, camX: 0, camY: 0, viewW: 1, viewH: 1 };
  let flakes: Flake[] = [];
  let flakeTheme = "";

  function resize(): void {
    const parent = canvas.parentElement;
    const rect = parent?.getBoundingClientRect();
    viewW = Math.max(1, rect?.width ?? 640);
    viewH = Math.max(1, rect?.height ?? 480);
    const dpr = Math.min(2, window.devicePixelRatio || 1);
    canvas.width = Math.floor(viewW * dpr);
    canvas.height = Math.floor(viewH * dpr);
    canvas.style.width = `${viewW}px`;
    canvas.style.height = `${viewH}px`;
    ctx!.setTransform(dpr, 0, 0, dpr, 0, 0);
  }

  function layoutFor(game: Game): Layout {
    const tile = Math.max(22, Math.min(34, Math.floor(Math.min(viewW / 18, viewH / 13))));
    const cols = Math.max(1, Math.min(game.w, Math.floor(viewW / tile)));
    const rows = Math.max(1, Math.min(game.h, Math.floor(viewH / tile)));
    const ox = Math.floor((viewW - cols * tile) / 2);
    const oy = Math.floor((viewH - rows * tile) / 2);
    let camX = game.player.x - Math.floor(cols / 2);
    let camY = game.player.y - Math.floor(rows / 2);
    camX = clamp(camX, 0, Math.max(0, game.w - cols));
    camY = clamp(camY, 0, Math.max(0, game.h - rows));
    return { tile, cols, rows, ox, oy, camX, camY, viewW, viewH };
  }

  function draw(game: Game, now: number): void {
    layout = layoutFor(game);
    const { tile, cols, rows, ox, oy, camX, camY } = layout;
    ctx!.fillStyle = game.colors.ink;
    ctx!.fillRect(0, 0, viewW, viewH);
    ctx!.font = `700 ${Math.max(14, Math.floor(tile * 0.52))}px ui-monospace, "SFMono-Regular", Menlo, Consolas, monospace`;
    ctx!.textAlign = "center";
    ctx!.textBaseline = "middle";

    for (let row = 0; row < rows; row++) {
      for (let col = 0; col < cols; col++) {
        const x = camX + col;
        const y = camY + row;
        const tileData = game.tiles[y * game.w + x];
        if (!tileData) continue;
        const px = ox + col * tile;
        const py = oy + row * tile;
        if (!tileData.seen) {
          ctx!.fillStyle = game.colors.fog;
          ctx!.fillRect(px, py, tile, tile);
          continue;
        }
        const dim = tileData.visible ? 1 : 0.42;
        let fill = tileData.terrain === "wall" ? game.colors.wall : ((x * 13 + y * 7) & 3) === 0 ? game.colors.floorB : game.colors.floorA;
        if (tileData.decor === "ice") fill = game.colors.ice;
        if (tileData.decor === "water") fill = game.colors.water;
        if (game.stairs.x === x && game.stairs.y === y && tileData.terrain === "floor") fill = mix(fill, game.colors.accent, 0.45);
        ctx!.fillStyle = dim === 1 ? fill : shade(fill, dim);
        ctx!.fillRect(px, py, tile, tile);
        const above = y > 0 ? game.tiles[(y - 1) * game.w + x] : undefined;
        const wallCap = tileData.terrain === "wall" && (!above || above.terrain !== "wall" || !above.seen);
        if (wallCap) {
          ctx!.fillStyle = shade(game.colors.wallEdge, dim);
          ctx!.fillRect(px, py, tile, Math.max(2, Math.floor(tile * 0.14)));
        } else if (tileData.terrain === "floor" && ((x * 17 + y * 31) & 7) === 0) {
          ctx!.fillStyle = `rgba(255,255,255,${tileData.visible ? 0.06 : 0.03})`;
          ctx!.fillRect(px + tile * 0.3, py + tile * 0.35, 2, 2);
        }
        if (game.stairs.x === x && game.stairs.y === y) {
          glyph(ctx!, ">", px + tile / 2, py + tile / 2, tileData.visible ? "#f8f1dc" : shade("#f8f1dc", 0.55));
        }
      }
    }

    for (const item of game.ground) {
      if (!inside(item.x, item.y, layout)) continue;
      const cell = game.tiles[item.y * game.w + item.x];
      if (!cell?.seen) continue;
      const center = centerOf(item.x, item.y, layout);
      ctx!.globalAlpha = cell.visible ? 1 : 0.55;
      ctx!.fillStyle = "rgba(0,0,0,0.4)";
      ctx!.beginPath();
      ctx!.arc(center.x, center.y, tile * 0.28, 0, Math.PI * 2);
      ctx!.fill();
      glyph(ctx!, item.glyph, center.x, center.y, item.color);
      ctx!.globalAlpha = 1;
    }

    for (const enemy of game.enemies) {
      if (!enemy.alive || !inside(enemy.x, enemy.y, layout)) continue;
      const cell = game.tiles[enemy.y * game.w + enemy.x];
      if (!cell?.visible) continue;
      const center = centerOf(enemy.x, enemy.y, layout);
      shadow(ctx!, center.x, center.y, tile);
      glyph(ctx!, enemy.glyph, center.x, center.y, enemy.color);
      if (enemy.hp < enemy.maxHp) {
        const width = tile * 0.62;
        const barY = center.y + tile * 0.28;
        ctx!.fillStyle = "rgba(0,0,0,0.65)";
        ctx!.fillRect(center.x - width / 2, barY, width, 3);
        ctx!.fillStyle = "#e15a4a";
        ctx!.fillRect(center.x - width / 2, barY, width * Math.max(0, enemy.hp / enemy.maxHp), 3);
      }
    }

    if (inside(game.player.x, game.player.y, layout)) {
      const center = centerOf(game.player.x, game.player.y, layout);
      shadow(ctx!, center.x, center.y, tile);
      glyph(ctx!, "@", center.x, center.y, game.player.color);
    }

    if (hover && hover.x >= camX && hover.y >= camY && hover.x < camX + cols && hover.y < camY + rows) {
      const cell = game.tiles[hover.y * game.w + hover.x];
      if (cell?.seen) {
        ctx!.strokeStyle = game.colors.accent;
        ctx!.lineWidth = 2;
        ctx!.strokeRect(
          ox + (hover.x - camX) * tile + 1.5,
          oy + (hover.y - camY) * tile + 1.5,
          tile - 3,
          tile - 3,
        );
      }
    }

    if (game.snow) drawSnow(game, now, reduce);

    const vignette = ctx!.createRadialGradient(viewW / 2, viewH / 2, viewW * 0.35, viewW / 2, viewH / 2, viewW * 0.72);
    vignette.addColorStop(0, "rgba(0,0,0,0)");
    vignette.addColorStop(1, "rgba(0,0,0,0.22)");
    ctx!.fillStyle = vignette;
    ctx!.fillRect(0, 0, viewW, viewH);
    drawMinimap(game);
  }

  function drawSnow(game: Game, now: number, still: boolean): void {
    if (flakeTheme !== game.themeId || flakes.length === 0) {
      flakeTheme = game.themeId;
      flakes = Array.from({ length: 42 }, (_, index) => ({
        x: ((index * 47) % 100) / 100,
        y: ((index * 19) % 100) / 100,
        v: 0.015 + (index % 5) * 0.006,
        r: 1 + (index % 3),
        o: 0.25 + (index % 4) * 0.1,
      }));
    }
    for (const flake of flakes) {
      if (!still) flake.y = (flake.y + flake.v * 0.35) % 1;
      ctx!.fillStyle = `rgba(236,244,248,${flake.o})`;
      ctx!.fillRect(flake.x * viewW, ((flake.y + now * 0.00001) % 1) * viewH, flake.r, flake.r);
    }
  }

  function drawMinimap(game: Game): void {
    minimap.width = game.w;
    minimap.height = game.h;
    mini!.fillStyle = "#07090c";
    mini!.fillRect(0, 0, game.w, game.h);
    for (let y = 0; y < game.h; y++) {
      for (let x = 0; x < game.w; x++) {
        const tile = game.tiles[y * game.w + x];
        if (!tile?.seen) continue;
        if (tile.terrain === "wall") mini!.fillStyle = tile.visible ? game.colors.wallEdge : "#2a3038";
        else if (tile.decor === "water") mini!.fillStyle = tile.visible ? game.colors.water : "#163038";
        else if (tile.decor === "ice") mini!.fillStyle = tile.visible ? game.colors.ice : "#4c5c66";
        else mini!.fillStyle = tile.visible ? game.colors.floorA : "#1a2228";
        mini!.fillRect(x, y, 1, 1);
      }
    }
    if (game.tiles[game.stairs.y * game.w + game.stairs.x]?.seen) {
      mini!.fillStyle = "#f0d48a";
      mini!.fillRect(game.stairs.x, game.stairs.y, 1, 1);
    }
    for (const enemy of game.enemies) {
      if (!enemy.alive) continue;
      if (!game.tiles[enemy.y * game.w + enemy.x]?.visible) continue;
      mini!.fillStyle = "#e15a4a";
      mini!.fillRect(enemy.x, enemy.y, 1, 1);
    }
    mini!.fillStyle = "#f6e7c1";
    mini!.fillRect(game.player.x, game.player.y, 1, 1);
  }

  function tileAt(px: number, py: number): Point | null {
    const { tile, cols, rows, ox, oy, camX, camY } = layout;
    const col = Math.floor((px - ox) / tile);
    const row = Math.floor((py - oy) / tile);
    if (col < 0 || row < 0 || col >= cols || row >= rows) return null;
    return { x: camX + col, y: camY + row };
  }

  return {
    resize,
    draw,
    setHover(point) {
      hover = point;
    },
    tileAt,
  };
}

function glyph(ctx: CanvasRenderingContext2D, text: string, x: number, y: number, color: string): void {
  ctx.fillStyle = "rgba(0,0,0,0.72)";
  ctx.fillText(text, x + 1, y + 1);
  ctx.fillStyle = color;
  ctx.fillText(text, x, y);
}

function shadow(ctx: CanvasRenderingContext2D, x: number, y: number, tile: number): void {
  ctx.fillStyle = "rgba(0,0,0,0.35)";
  ctx.beginPath();
  ctx.ellipse(x, y + tile * 0.16, tile * 0.22, tile * 0.1, 0, 0, Math.PI * 2);
  ctx.fill();
}

function inside(x: number, y: number, layout: Layout): boolean {
  return x >= layout.camX && y >= layout.camY && x < layout.camX + layout.cols && y < layout.camY + layout.rows;
}

function centerOf(x: number, y: number, layout: Layout): Point {
  return {
    x: layout.ox + (x - layout.camX) * layout.tile + layout.tile / 2,
    y: layout.oy + (y - layout.camY) * layout.tile + layout.tile / 2,
  };
}

function clamp(value: number, min: number, max: number): number {
  return Math.max(min, Math.min(max, value));
}

function shade(hex: string, amount: number): string {
  const rgb = hexToRgb(hex);
  return `rgb(${Math.round(rgb.r * amount)},${Math.round(rgb.g * amount)},${Math.round(rgb.b * amount)})`;
}

function mix(a: string, b: string, t: number): string {
  const left = hexToRgb(a);
  const right = hexToRgb(b);
  const r = Math.round(left.r + (right.r - left.r) * t);
  const g = Math.round(left.g + (right.g - left.g) * t);
  const bl = Math.round(left.b + (right.b - left.b) * t);
  return `rgb(${r},${g},${bl})`;
}

function hexToRgb(hex: string): { r: number; g: number; b: number } {
  if (hex.startsWith("rgb")) {
    const parts = hex.match(/\d+/g)?.map(Number) ?? [0, 0, 0];
    return { r: parts[0] ?? 0, g: parts[1] ?? 0, b: parts[2] ?? 0 };
  }
  const n = Number.parseInt(hex.slice(1), 16);
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 };
}
