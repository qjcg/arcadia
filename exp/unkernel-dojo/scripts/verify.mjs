// Boot a kata's guest in Node through the unkernel SDK and check it the way
// the page does: its tools are on PATH and run, its extra checks pass, and,
// when networking is on, a wget goes out through the Wisp proxy.
//
// usage: node scripts/verify.mjs [kata ...]     (default: all katas)
// Requires Node 24.22+ (JSPI) and a staged staging/ (npm run stage).

import { existsSync } from "node:fs";
import { readFile } from "node:fs/promises";
import { createServer } from "node:http";
import path from "node:path";
import { MemoryFs, createKernel, wispBackend } from "unkernel";
import { MOUNT_POINT, STAGING, TOOLS, imageFile, listKatas, loadKata, resolveKata } from "./tools.mjs";
import { attachWisp } from "./wisp.mjs";

function withTimeout(promise, ms, label) {
  let timer;
  return Promise.race([
    promise.finally(() => clearTimeout(timer)),
    new Promise((_, reject) => {
      timer = setTimeout(() => reject(new Error(`${label} timed out after ${ms} ms`)), ms);
    }),
  ]);
}

function expect(label, text, needle) {
  if (!text.includes(needle)) throw new Error(`${label}: expected ${JSON.stringify(needle)} in ${JSON.stringify(text)}`);
}

const wispServer = createServer((_req, res) => res.end("wisp endpoint is a websocket\n"));
attachWisp(wispServer);
await new Promise((resolve) => wispServer.listen(0, "127.0.0.1", resolve));
const wispUrl = `ws://127.0.0.1:${wispServer.address().port}/wisp/`;

async function verify(kata) {
  console.log(`\n=== ${kata.name} (${kata.tools.join(", ")}; terminal ${kata.terminal}; network ${kata.network ? "on" : "off"})`);
  const distro = path.join(STAGING, "distros", imageFile(kata));
  if (!existsSync(distro)) throw new Error(`${distro} missing; run npm run stage`);
  const fs = new MemoryFs();
  for (const tool of kata.tools) {
    fs.writeFile(`/${tool}`, await readFile(path.join(STAGING, "bin", tool)), { mode: 0o755 });
  }
  const started = Date.now();
  const vm = await withTimeout(
    createKernel({
      distro,
      memoryMiB: kata.memoryMiB || 512,
      mounts: { [MOUNT_POINT]: { fs, readOnly: true } },
      ...(kata.network ? { net: wispBackend(wispUrl) } : {}),
      log: (line) => console.error(line),
    }),
    180_000,
    "boot",
  );
  console.log(`booted in ${Date.now() - started} ms`);

  const sh = async (script) => {
    const result = await withTimeout(vm.exec("sh", ["-lc", script], { user: "root" }), 120_000, script);
    const out = `${result.stdout ?? ""}${result.stderr ?? ""}`;
    console.log(`$ ${script.trim().split("\n")[0]}  (exit ${result.exitCode})\n${out.trimEnd()}`);
    if (result.exitCode !== 0) throw new Error(`${script} exited ${result.exitCode}`);
    return out;
  };

  try {
    const which = await sh(kata.tools.map((t) => `command -v ${t}`).join("; "));
    for (const tool of kata.tools) expect("command -v", which, `${MOUNT_POINT}/${tool}`);
    for (const tool of kata.tools) await sh(`${tool} ${TOOLS[tool].versionArgs.join(" ")}`);
    for (const check of kata.checks) expect(check.run, await sh(check.run), check.expect);
    if (kata.network) {
      const net = await sh(`NET_URL=${process.env.NET_URL || "https://example.com/"}
        if command -v udhcpc >/dev/null; then udhcpc -i eth0 -n -q -t 5 -T 1 >/tmp/dhcp.log 2>&1 || true; fi
        wget -q -O /tmp/example.html "\$NET_URL" && grep -o 'Example Domain' /tmp/example.html
      `);
      expect("network", net, "Example Domain");
    } else {
      // No net device: a fetch must fail rather than hang.
      const result = await withTimeout(vm.exec("sh", ["-lc", "wget -q -T 3 -O /dev/null https://example.com/"], { user: "root" }), 60_000, "offline wget");
      if (result.exitCode === 0) throw new Error("network is off but wget succeeded");
      console.log("offline wget failed as expected");
    }
    console.log(`VERIFY_OK ${kata.name}`);
  } finally {
    vm.stop();
    await withTimeout(vm.exited, 15_000, "exit").catch(() => {});
  }
}

const names = process.argv.slice(2).map(resolveKata);
let failed = false;
for (const name of names.length ? names : listKatas()) {
  try {
    await verify(loadKata(name));
  } catch (error) {
    failed = true;
    console.error(`VERIFY_FAIL ${name}: ${error?.stack || error}`);
  }
}
wispServer.close();
process.exit(failed ? 1 : 0);
