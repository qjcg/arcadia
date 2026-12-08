// Export the dojo as a static site (for GitHub Pages or any plain file host).
//
//   node scripts/export.mjs [--out DIR]       default DIR: dist/
//
// Run `node scripts/stage.mjs` first. The export is the same layout the dev
// server serves, as plain files: index.html, web/, katas/, bin/, distros/,
// vendor/ and licenses/, plus a generated katas.json. Every URL in the page
// is relative, so it works from any subpath.
//
// What a static host cannot do, and what the export does about it:
//   - Send COOP/COEP headers: scripts/coi.js is added as a service worker
//     that adds them, and the page reloads once on the first visit.
//   - Run the Wisp proxy: katas that want guest networking are exported with
//     networking off, and say so in the page header.

import { cp, mkdir, readFile, readdir, rm, writeFile } from "node:fs/promises";
import { existsSync, statSync } from "node:fs";
import path from "node:path";
import { DOJO, STAGING, imageFile, listKatas, loadKata } from "./tools.mjs";

const outArg = process.argv.indexOf("--out");
const out = path.resolve(outArg > 0 ? process.argv[outArg + 1] : path.join(DOJO, "dist"));
if (!existsSync(path.join(STAGING, "bin"))) throw new Error("run node scripts/stage.mjs first");

const note = "Guest networking is off on this static copy.";
const katas = listKatas().map(loadKata);

await rm(out, { recursive: true, force: true });
await mkdir(out, { recursive: true });

// The page and its code.
let index = await readFile(path.join(DOJO, "index.html"), "utf8");
if (!index.includes("</head>")) throw new Error("index.html has no </head>");
index = index.replace("</head>", '    <script src="coi.js"></script>\n  </head>');
await writeFile(path.join(out, "index.html"), index);
await cp(path.join(DOJO, "web"), path.join(out, "web"), { recursive: true });
await cp(path.join(DOJO, "scripts", "coi.js"), path.join(out, "coi.js"));

// Katas: the manifest, plus each kata's blurb.
const manifest = katas.map(({ dir, ...kata }) => {
  const entry = { ...kata, image: imageFile(kata) };
  if (kata.network) {
    entry.network = false;
    entry.note = note;
    entry.try = (kata.try || []).filter((hint) => !/\b(wget|curl)\b/.test(hint));
  }
  return entry;
});
await writeFile(path.join(out, "katas.json"), JSON.stringify({ default: katas[0].name, katas: manifest }));
for (const kata of katas) {
  const dest = path.join(out, "katas", kata.name);
  await mkdir(dest, { recursive: true });
  const about = path.join(kata.dir, "about.html");
  if (!existsSync(about)) continue;
  let html = await readFile(about, "utf8");
  // Drop the sentence about the Wisp proxy; the manifest note replaces it.
  if (kata.network) {
    html = html.replace(/(,?)\s*(?:and )?outbound TCP goes through this page’s Wisp proxy\./i, (_, comma) => (comma ? "." : ""));
  }
  await writeFile(path.join(dest, "about.html"), html);
}

// Staged assets: only the guest images the exported katas boot.
for (const dir of ["bin", "vendor", "licenses"]) {
  await cp(path.join(STAGING, dir), path.join(out, dir), { recursive: true });
}
await mkdir(path.join(out, "distros"), { recursive: true });
for (const image of new Set(["alpine.erofs", ...katas.map(imageFile)])) {
  await cp(path.join(STAGING, "distros", image), path.join(out, "distros", image));
}

const size = async (dir) => {
  let total = 0;
  for (const entry of await readdir(dir, { withFileTypes: true, recursive: true })) {
    if (entry.isFile()) total += statSync(path.join(entry.parentPath, entry.name)).size;
  }
  return total;
};
console.log(`exported ${katas.length} katas to ${path.relative(process.cwd(), out) || "."} (${((await size(out)) / 2 ** 20).toFixed(1)} MiB)`);
