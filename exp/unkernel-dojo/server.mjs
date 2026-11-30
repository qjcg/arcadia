// Serve the dojo: one page with a menu that boots any kata.
//
//   node server.mjs [default-kata]     e.g. 03-emacs, 03, or emacs
//
// The optional argument only picks which kata the menu opens when the URL has
// no ?kata=. Every response carries the cross-origin isolation headers
// unkernel needs for SharedArrayBuffer, files answer HTTP Range (the guest
// image is read on demand), and a Wisp proxy at /wisp/ carries guest TCP for
// katas that turn networking on. Run `npm run stage` first to fill staging/.

import { createReadStream, statSync } from "node:fs";
import { createServer } from "node:http";
import path from "node:path";
import { DOJO, STAGING, imageFile, listKatas, loadKata, resolveKata } from "./scripts/tools.mjs";
import { attachWisp } from "./scripts/wisp.mjs";

const katas = listKatas().map(loadKata);
const arg = process.argv[2] || process.env.KATA;
const fallback = arg ? loadKata(resolveKata(arg)).name : katas.at(-1).name;
const port = Number(process.env.PORT || 8741);
const host = process.env.HOST || "127.0.0.1";

const isolation = {
  "Cross-Origin-Opener-Policy": "same-origin",
  "Cross-Origin-Embedder-Policy": "require-corp",
  "Cross-Origin-Resource-Policy": "same-origin",
};

const types = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".mjs": "text/javascript; charset=utf-8",
  ".json": "application/json; charset=utf-8",
  ".wasm": "application/wasm",
  ".txt": "text/plain; charset=utf-8",
  ".md": "text/markdown; charset=utf-8",
};

// URL prefix -> directory.
const mounts = [
  ["/web/", path.join(DOJO, "web")],
  ["/katas/", path.join(DOJO, "katas")],
  ["/bin/", path.join(STAGING, "bin")],
  ["/distros/", path.join(STAGING, "distros")],
  ["/vendor/", path.join(STAGING, "vendor")],
  ["/licenses/", path.join(STAGING, "licenses")],
];
const fixed = {
  "/": path.join(DOJO, "index.html"),
  "/index.html": path.join(DOJO, "index.html"),
  "/ghostty-vt.wasm": path.join(STAGING, "vendor", "ghostty", "ghostty-vt.wasm"),
};

// The menu's list of katas, built from their kata.json files.
function manifest() {
  return JSON.stringify({
    default: fallback,
    katas: listKatas().map(loadKata).map(({ dir, ...kata }) => ({ ...kata, image: imageFile(kata) })),
  });
}

function within(dir, rel) {
  const full = path.normalize(path.join(dir, rel));
  return full === dir || full.startsWith(dir + path.sep) ? full : null;
}

function resolvePath(url) {
  const decoded = decodeURIComponent(url.split("?")[0]);
  if (decoded.includes("\0")) return null;
  if (fixed[decoded]) return fixed[decoded];
  for (const [prefix, dir] of mounts) {
    if (decoded.startsWith(prefix)) return within(dir, decoded.slice(prefix.length));
  }
  return null;
}

function fileSize(file) {
  try {
    const st = statSync(file);
    return st.isFile() ? st.size : -1;
  } catch {
    return -1;
  }
}

function parseRange(header, size) {
  const match = /^bytes=(\d*)-(\d*)$/.exec(header.trim());
  if (!match || (match[1] === "" && match[2] === "")) return null;
  let start;
  let end;
  if (match[1] === "") {
    start = Math.max(0, size - Number(match[2]));
    end = size - 1;
  } else {
    start = Number(match[1]);
    end = match[2] === "" ? size - 1 : Math.min(Number(match[2]), size - 1);
  }
  if (start >= size || end < start) return { unsatisfiable: true };
  return { start, end };
}

function plain(req, res, status, text, extra = {}) {
  res.writeHead(status, {
    ...isolation,
    "Content-Type": "text/plain; charset=utf-8",
    "Content-Length": Buffer.byteLength(text),
    "Cache-Control": "no-cache",
    ...extra,
  });
  res.end(req.method === "HEAD" ? undefined : text);
}

const server = createServer((req, res) => {
  if (req.method !== "GET" && req.method !== "HEAD") {
    plain(req, res, 405, "Method not allowed\n", { Allow: "GET, HEAD" });
    return;
  }
  if ((req.url || "").split("?")[0] === "/katas.json") {
    const body = manifest();
    res.writeHead(200, {
      ...isolation,
      "Content-Type": "application/json; charset=utf-8",
      "Content-Length": Buffer.byteLength(body),
      "Cache-Control": "no-cache",
    });
    res.end(req.method === "HEAD" ? undefined : body);
    return;
  }
  let file;
  try {
    file = resolvePath(req.url || "/");
  } catch {
    file = null;
  }
  const size = file ? fileSize(file) : -1;
  if (size < 0) {
    plain(req, res, 404, "Not found\n");
    return;
  }

  const ext = path.extname(file).toLowerCase();
  const headers = {
    ...isolation,
    "Content-Type": types[ext] || "application/octet-stream",
    "Accept-Ranges": "bytes",
    "Cache-Control": [".html", ".json", ".mjs", ".css"].includes(ext) && !file.startsWith(STAGING) ? "no-cache" : "public, max-age=3600",
    "X-Content-Type-Options": "nosniff",
  };

  let status = 200;
  let range = null;
  if (req.headers.range) {
    range = parseRange(req.headers.range, size);
    if (!range || range.unsatisfiable) {
      res.writeHead(416, { ...headers, "Content-Range": `bytes */${size}`, "Content-Length": 0 });
      res.end();
      return;
    }
    status = 206;
    headers["Content-Range"] = `bytes ${range.start}-${range.end}/${size}`;
    headers["Content-Length"] = range.end - range.start + 1;
  } else {
    headers["Content-Length"] = size;
  }

  res.writeHead(status, headers);
  if (req.method === "HEAD") {
    res.end();
    return;
  }
  const stream = createReadStream(file, range ? { start: range.start, end: range.end } : {});
  stream.on("error", () => res.destroy());
  stream.pipe(res);
});

attachWisp(server);

server.listen(port, host, () => {
  const { port: bound } = server.address();
  console.log(`unkernel dojo  http://${host}:${bound}/  (default kata ${fallback})`);
  console.log(`wisp proxy     ws://${host}:${bound}/wisp/`);
  for (const kata of katas) console.log(`  http://${host}:${bound}/?kata=${kata.name}`);
});
