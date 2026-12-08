// Fill staging/ with everything the katas serve:
//   vendor/    unkernel's browser runtime, xterm.js, ghostty-web (from node_modules)
//   licenses/  their notices
//   bin/       the Go tools, cross-compiled for linux/arm64 from this checkout
//   distros/   the stock Alpine image, plus one per kata with extra packages
//              (baked by scripts/build-image, a Go program)
//
// usage: node scripts/stage.mjs [kata ...] [--force]
// With no kata, stages all of them. --force rebuilds the guest images.

import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync } from "node:fs";
import { cp, mkdir, readFile, readdir, writeFile } from "node:fs/promises";
import path from "node:path";
import { fetchDistro } from "unkernel";
import { DOJO, REPO, STAGING, TOOLS, imageFile, listKatas, loadKata, resolveKata } from "./tools.mjs";

const args = process.argv.slice(2);
const force = args.includes("--force");
const names = args.filter((a) => !a.startsWith("--")).map(resolveKata);
const katas = (names.length ? names : listKatas()).map(loadKata);
const modules = path.join(DOJO, "node_modules");

function run(cmd, cmdArgs, opts = {}) {
  console.log(`$ ${cmd} ${cmdArgs.join(" ")}`);
  const result = spawnSync(cmd, cmdArgs, { stdio: "inherit", ...opts });
  if (result.status !== 0) throw new Error(`${cmd} exited ${result.status ?? result.signal}`);
}

async function copy(from, to) {
  await mkdir(path.dirname(to), { recursive: true });
  await cp(from, to);
  console.log(`staged ${path.relative(DOJO, to)}`);
}

if (!existsSync(path.join(modules, "unkernel"))) {
  throw new Error("run npm install first");
}

// Vendored browser assets.
const vendor = path.join(STAGING, "vendor");
const unkernel = path.join(modules, "unkernel");
await copy(path.join(unkernel, "dist", "web.mjs"), path.join(vendor, "unkernel", "web.mjs"));
await copy(path.join(unkernel, "dist", "_chunks", "core.mjs"), path.join(vendor, "unkernel", "_chunks", "core.mjs"));
await copy(path.join(unkernel, "dist", "unkernel.wasm"), path.join(vendor, "unkernel", "unkernel.wasm"));
const terminals = new Set(katas.map((k) => k.terminal));
if (terminals.has("xterm")) {
  await copy(path.join(modules, "@xterm", "xterm", "lib", "xterm.mjs"), path.join(vendor, "xterm", "xterm.mjs"));
  await copy(path.join(modules, "@xterm", "xterm", "css", "xterm.css"), path.join(vendor, "xterm", "xterm.css"));
  await copy(path.join(modules, "@xterm", "addon-fit", "lib", "addon-fit.mjs"), path.join(vendor, "xterm", "addon-fit.mjs"));
  await copy(path.join(modules, "@xterm", "xterm", "LICENSE"), path.join(STAGING, "licenses", "xterm.txt"));
}
if (terminals.has("ghostty")) {
  const ghostty = path.join(modules, "ghostty-web");
  // ghostty-web.js plus the small chunk it imports lazily.
  for (const file of await readdir(path.join(ghostty, "dist"))) {
    if (file.endsWith(".js")) await copy(path.join(ghostty, "dist", file), path.join(vendor, "ghostty", file));
  }
  await copy(path.join(ghostty, "dist", "ghostty-vt.wasm"), path.join(vendor, "ghostty", "ghostty-vt.wasm"));
  await copy(path.join(ghostty, "LICENSE"), path.join(STAGING, "licenses", "ghostty-web.txt"));
}
await copy(path.join(unkernel, "LICENSE"), path.join(STAGING, "licenses", "unkernel-GPL-2.0.txt"));
await copy(path.join(unkernel, "LICENSE-MIT"), path.join(STAGING, "licenses", "unkernel-MIT.txt"));
await copy(path.join(unkernel, "THIRD-PARTY.md"), path.join(STAGING, "licenses", "THIRD-PARTY.md"));

// Go tools, built from this repository's own source.
const tools = [...new Set(katas.flatMap((k) => k.tools))];
await mkdir(path.join(STAGING, "bin"), { recursive: true });
for (const tool of tools) {
  const out = path.join(STAGING, "bin", tool);
  run("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", out, TOOLS[tool].pkg], {
    cwd: REPO,
    env: { ...process.env, CGO_ENABLED: "0", GOOS: "linux", GOARCH: "arm64" },
  });
  const sum = createHash("sha256").update(await readFile(out)).digest("hex");
  console.log(`built ${tool} (${TOOLS[tool].pkg}) sha256 ${sum}`);
}

// Guest images.
const stock = await fetchDistro("alpine");
await copy(stock, path.join(STAGING, "distros", "alpine.erofs"));
for (const kata of katas.filter((k) => k.guestPackages.length)) {
  const out = path.join(STAGING, "distros", imageFile(kata));
  const stamp = `${out}.json`;
  const want = JSON.stringify({ base: path.basename(path.dirname(stock)), packages: kata.guestPackages, prune: kata.guestPrune || [] });
  const have = existsSync(stamp) && existsSync(out) ? await readFile(stamp, "utf8") : "";
  if (!force && have === want) {
    console.log(`keeping ${path.relative(DOJO, out)} (${kata.guestPackages.join(" ")})`);
    continue;
  }
  const imageArgs = ["run", "./exp/unkernel-dojo/scripts/build-image", "-base", stock, "-out", out];
  for (const pkg of kata.guestPackages) imageArgs.push("-package", pkg);
  for (const pattern of kata.guestPrune || []) imageArgs.push("-prune", pattern);
  run("go", imageArgs, { cwd: REPO });
  await writeFile(stamp, want);
}
console.log("stage done");
