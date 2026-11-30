// The Go tools a kata can put on PATH, and helpers shared by the scripts and
// the server. Package paths are relative to the arcadia repository root, so
// the binaries are built from this checkout, not from a published @version.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export const DOJO = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
export const REPO = path.resolve(DOJO, "..", "..");
export const STAGING = path.join(DOJO, "staging");
export const KATAS = path.join(DOJO, "katas");

// Mounted read-only at /usr/local/bin, which is already on Alpine's PATH.
export const MOUNT_POINT = "/usr/local/bin";

export const TOOLS = {
  terebra: { pkg: "./exp/terebra", versionArgs: ["--version"] },
  pavona: { pkg: "./exp/pavona", versionArgs: ["--version"] },
  // Terminal build: without -tags ebiten, so no cgo, X11 or ALSA.
  fractalis: { pkg: "./exp/fractalis/cmd/fractalis", versionArgs: ["--version"] },
  elbereth: { pkg: "./exp/elbereth/cmd/elbereth", versionArgs: ["version"] },
};

export function listKatas() {
  return readdirSync(KATAS, { withFileTypes: true })
    .filter((entry) => entry.isDirectory() && existsSync(path.join(KATAS, entry.name, "kata.json")))
    .map((entry) => entry.name)
    .sort();
}

export function loadKata(name) {
  const dir = path.join(KATAS, name || "");
  const file = path.join(dir, "kata.json");
  if (!name || !existsSync(file)) {
    throw new Error(`unknown kata ${JSON.stringify(name)}; choose one of: ${listKatas().join(", ")}`);
  }
  const kata = { guestPackages: [], checks: [], network: false, ...JSON.parse(readFileSync(file, "utf8")) };
  for (const tool of kata.tools) {
    if (!TOOLS[tool]) throw new Error(`${name}: unknown tool ${tool}`);
  }
  return { name, dir, ...kata };
}

// The guest image a kata boots: the stock Alpine image, or one with the
// kata's extra Alpine packages baked in.
export function imageFile(kata) {
  return kata.guestPackages.length ? `alpine-${kata.name}.erofs` : "alpine.erofs";
}

// Resolve a kata name given as "03-emacs", "03", or "emacs".
export function resolveKata(arg) {
  const names = listKatas();
  const hit = names.find((n) => n === arg) || names.find((n) => n.split("-")[0] === arg || n.slice(n.indexOf("-") + 1) === arg);
  return hit || arg;
}
