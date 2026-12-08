export type Rng = {
  next(): number;
  int(min: number, max: number): number;
  pick<T>(items: readonly T[]): T;
  chance(p: number): boolean;
  shuffle<T>(items: readonly T[]): T[];
};

/** Deterministic 32-bit LCG. Seed 0 is remapped so a run always has a stream. */
export function makeRng(seed: number): Rng {
  let s = seed >>> 0;
  if (s === 0) s = 1;
  const next = () => {
    s = (Math.imul(1664525, s) + 1013904223) >>> 0;
    return s / 4294967296;
  };
  return {
    next,
    int(min, max) {
      return min + Math.floor(next() * (max - min + 1));
    },
    pick(items) {
      return items[Math.floor(next() * items.length)]!;
    },
    chance(p) {
      return next() < p;
    },
    shuffle(items) {
      const copy = items.slice();
      for (let i = copy.length - 1; i > 0; i--) {
        const j = Math.floor(next() * (i + 1));
        const tmp = copy[i]!;
        copy[i] = copy[j]!;
        copy[j] = tmp;
      }
      return copy;
    },
  };
}

/** Map layout for a seed+floor, independent of combat rolls. */
export function mixSeed(seed: number, floor: number): number {
  let x = seed >>> 0;
  x = Math.imul(x ^ Math.imul(floor, 0x9e3779b1), 0x85ebca6b) >>> 0;
  return x || 1;
}
