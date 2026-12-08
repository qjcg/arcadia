/** True when no wall sits strictly between the two tiles. Destination walls are visible. */
export function clearLine(
  x0: number,
  y0: number,
  x1: number,
  y1: number,
  blocks: (x: number, y: number) => boolean,
): boolean {
  let x = x0;
  let y = y0;
  const dx = Math.abs(x1 - x0);
  const dy = Math.abs(y1 - y0);
  const sx = x0 < x1 ? 1 : -1;
  const sy = y0 < y1 ? 1 : -1;
  let err = dx - dy;
  while (true) {
    if (x === x1 && y === y1) return true;
    const e2 = 2 * err;
    const prevX = x;
    const prevY = y;
    if (e2 > -dy) {
      err -= dy;
      x += sx;
    }
    if (e2 < dx) {
      err += dx;
      y += sy;
    }
    if (x === x1 && y === y1) return true;
    if (blocks(x, y)) return false;
    if (x !== prevX && y !== prevY && blocks(x, prevY) && blocks(prevX, y)) return false;
  }
}

export function computeFov(
  ox: number,
  oy: number,
  radius: number,
  w: number,
  h: number,
  blocks: (x: number, y: number) => boolean,
  reveal: (x: number, y: number) => void,
): void {
  reveal(ox, oy);
  const r2 = radius;
  for (let y = oy - r2; y <= oy + r2; y++) {
    if (y < 0 || y >= h) continue;
    for (let x = ox - r2; x <= ox + r2; x++) {
      if (x < 0 || x >= w) continue;
      if (x === ox && y === oy) continue;
      if (Math.max(Math.abs(x - ox), Math.abs(y - oy)) > r2) continue;
      if (clearLine(ox, oy, x, y, blocks)) reveal(x, y);
    }
  }
}
