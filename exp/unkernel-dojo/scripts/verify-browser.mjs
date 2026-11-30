// Drive the dojo page in headless Chrome: open the default kata, then switch
// to every kata through the menu, and check each one boots.
//
// usage: node scripts/verify-browser.mjs [--shots DIR]
// Chrome comes from $CHROME, or the usual install paths.

import { spawn } from "node:child_process";
import { existsSync, mkdirSync } from "node:fs";
import path from "node:path";
import puppeteer from "puppeteer-core";
import { DOJO, listKatas } from "./tools.mjs";

const shotsArg = process.argv.indexOf("--shots");
const shots = shotsArg > 0 ? path.resolve(process.argv[shotsArg + 1]) : null;
if (shots) mkdirSync(shots, { recursive: true });

const chrome = [process.env.CHROME, "/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser"]
  .find((p) => p && existsSync(p));
if (!chrome) throw new Error("no Chrome found; set CHROME");

const server = spawn(process.execPath, [path.join(DOJO, "server.mjs")], {
  env: { ...process.env, PORT: "0", HOST: "127.0.0.1" },
  stdio: ["ignore", "pipe", "inherit"],
});
const base = await new Promise((resolve, reject) => {
  server.stdout.on("data", (chunk) => {
    const hit = /unkernel dojo\s+(http:\/\/\S+\/)/.exec(String(chunk));
    if (hit) resolve(hit[1]);
  });
  server.on("exit", (code) => reject(new Error(`server exited ${code}`)));
});

const browser = await puppeteer.launch({
  executablePath: chrome,
  headless: true,
  args: ["--no-sandbox", "--enable-features=WebAssemblyExperimentalJSPI", "--js-flags=--experimental-wasm-jspi"],
});
const page = await browser.newPage();
await page.setViewport({ width: 1200, height: 800 });
const errors = [];
page.on("pageerror", (error) => errors.push(`pageerror: ${error.message}`));
page.on("response", (res) => {
  if (res.status() >= 400) errors.push(`HTTP ${res.status()} ${res.url()}`);
});
page.on("console", (msg) => {
  if (msg.type() === "error") errors.push(`console: ${msg.text()}`);
});

async function waitForBoot() {
  await page.waitForFunction(
    () => ["ready", "error"].includes(document.querySelector("#status")?.dataset.state),
    { timeout: 240_000, polling: 500 },
  );
  return page.evaluate(async () => {
    const kata = window.__kata;
    const which = window.__vm
      ? await window.__vm.exec("sh", ["-lc", kata.tools.map((t) => `command -v ${t}`).join("; ")], { user: "root" })
      : null;
    return {
      url: location.search,
      selected: document.querySelector("#kata").value,
      options: [...document.querySelectorAll("#kata option")].map((o) => o.value),
      status: document.querySelector("#status").textContent,
      state: document.querySelector("#status").dataset.state,
      overlay: document.querySelector("#overlay").hidden ? "" : document.querySelector("#overlay-body").textContent,
      crossOriginIsolated,
      kata: kata?.name,
      terminal: kata?.terminal,
      xtermDom: !!document.querySelector("#screen .xterm"),
      canvas: !!document.querySelector("#screen canvas"),
      which: which ? String(which.stdout).trim().split("\n") : null,
    };
  });
}

let failed = false;
function report(result) {
  const ok = result.state === "ready" && result.crossOriginIsolated && result.kata === result.selected;
  if (!ok) failed = true;
  console.log(`${ok ? "BROWSER_OK" : "BROWSER_FAIL"} ${JSON.stringify(result)}`);
}

try {
  await page.goto(base, { waitUntil: "load" });
  const first = await waitForBoot();
  report(first);
  if (shots) await page.screenshot({ path: path.join(shots, `default-${first.kata}.png`) });
  for (const name of listKatas()) {
    await Promise.all([page.waitForNavigation({ waitUntil: "load" }), page.select("#kata", name)]);
    const result = await waitForBoot();
    report(result);
    if (shots) await page.screenshot({ path: path.join(shots, `${name}.png`) });
  }
  await page.reload({ waitUntil: "load" });
  const reloaded = await waitForBoot();
  console.log(`after reload: ${reloaded.kata} (expected ${listKatas().at(-1)})`);
  if (reloaded.kata !== listKatas().at(-1)) failed = true;
} catch (error) {
  failed = true;
  console.error(error);
} finally {
  if (errors.length) console.log(`page errors:\n${errors.join("\n")}`);
  await browser.close();
  server.kill();
}
process.exit(failed ? 1 : 0);
