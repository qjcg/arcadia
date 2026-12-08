// The dojo page: pick a kata from the menu, then boot its guest.
// The choice lives in ?kata=, so it is shareable and survives a refresh;
// switching katas reloads the page with the new query.

import { MemoryFs, checkSupport, createKernel } from "../vendor/unkernel/web.mjs";
import { openTerminal } from "./terminal.mjs";

const $ = (sel) => document.querySelector(sel);
const statusEl = $("#status");
const stageLabels = {
  compile: "Compiling the kernel",
  compiled: "Kernel compiled",
  memory: "Allocating guest memory",
  instantiate: "Starting the kernel",
  start: "Booting Alpine",
};

function setStatus(text, state) {
  statusEl.textContent = text;
  statusEl.dataset.state = state;
}

function fail(title, body) {
  setStatus("Failed", "error");
  $("#overlay-title").textContent = title;
  $("#overlay-body").textContent = body;
  $("#overlay").hidden = false;
}

$("#reload").onclick = () => location.reload();
$("#restart").onclick = () => location.reload();

function wispUrl() {
  const url = new URL("wisp/", location.href);
  url.protocol = location.protocol === "https:" ? "wss:" : "ws:";
  return url.href;
}

async function pickKata() {
  const { default: fallback, katas } = await (await fetch("katas.json")).json();
  const asked = new URLSearchParams(location.search).get("kata");
  const kata = katas.find((k) => k.name === asked) || katas.find((k) => k.name === fallback) || katas.at(-1);

  const select = $("#kata");
  for (const k of katas) select.append(new Option(`${k.name} — ${k.title}`, k.name, false, k.name === kata.name));
  select.onchange = () => {
    const url = new URL(location.href);
    url.searchParams.set("kata", select.value);
    location.assign(url);
  };

  document.title = `${kata.title} — unkernel dojo`;
  $("#title").textContent = kata.title;
  const about = await fetch(`katas/${kata.name}/about.html`);
  $("#lede").innerHTML = about.ok ? await about.text() : kata.summary;
  if (kata.note) {
    const note = document.createElement("em");
    note.textContent = ` ${kata.note}`;
    $("#lede").append(note);
  }
  const hints = $("#hints");
  for (const hint of kata.try || []) {
    const span = document.createElement("span");
    const kbd = document.createElement("kbd");
    kbd.textContent = hint;
    span.append(kbd);
    hints.append(span);
  }
  return kata;
}

async function loadTools(tools) {
  const files = {};
  let done = 0;
  await Promise.all(tools.map(async (name) => {
    const response = await fetch(`bin/${name}`);
    if (!response.ok) throw new Error(`GET bin/${name} failed (${response.status})`);
    files[name] = new Uint8Array(await response.arrayBuffer());
    done += 1;
    setStatus(`Loading tools (${done}/${tools.length})`, "working");
  }));
  return files;
}

async function sh(vm, script) {
  return vm.exec("sh", ["-lc", script], { user: "root" });
}

async function checkGuest(vm, kata) {
  const which = await sh(vm, kata.tools.map((t) => `command -v ${t}`).join("; "));
  const found = String(which.stdout || "");
  for (const tool of kata.tools) {
    if (!found.includes(`/usr/local/bin/${tool}`)) {
      throw new Error(which.stderr || `command -v missed ${tool}: ${JSON.stringify(found)}`);
    }
  }
  for (const check of kata.checks || []) {
    const result = await sh(vm, check.run);
    const out = `${result.stdout || ""}${result.stderr || ""}`;
    if (result.exitCode !== 0 || !out.includes(check.expect)) {
      throw new Error(`${check.run}: expected ${JSON.stringify(check.expect)}, got ${JSON.stringify(out.slice(0, 400))}`);
    }
  }
  if (kata.network) {
    setStatus("Checking the network", "working");
    const net = await sh(vm, `
      if command -v udhcpc >/dev/null; then udhcpc -i eth0 -n -q -t 5 -T 1 >/tmp/dhcp.log 2>&1 || true; fi
      wget -q -O /tmp/example.html https://example.com/ || exit 1
      grep -q 'Example Domain' /tmp/example.html
    `);
    if (net.exitCode !== 0) throw new Error(net.stderr || net.stdout || "wget https://example.com/ failed");
  }
}

async function boot() {
  let kata;
  try {
    kata = await pickKata();
  } catch (error) {
    fail("Couldn’t load the kata list", error?.message || String(error));
    return;
  }
  window.__kata = kata;

  setStatus("Checking this browser", "working");
  // A static export isolates the page with a service worker (scripts/coi.js);
  // wait for it, which reloads the page on success.
  if (!crossOriginIsolated && window.coiReady) await window.coiReady;
  const support = await checkSupport();
  if (!support.ok) {
    fail("This browser can’t run the kernel", support.problems.join("\n"));
    return;
  }
  if (!crossOriginIsolated) {
    fail(
      "This page is not cross-origin isolated",
      "The kernel needs SharedArrayBuffer. Serve the page with Cross-Origin-Opener-Policy: same-origin and Cross-Origin-Embedder-Policy: require-corp.",
    );
    return;
  }

  let term;
  try {
    setStatus(`Loading the ${kata.terminal} terminal`, "working");
    term = await openTerminal($("#screen"), kata);
    window.__term = term;
  } catch (error) {
    fail("The terminal did not start", error?.message || String(error));
    return;
  }

  const toolsPromise = loadTools(kata.tools);
  toolsPromise.catch(() => {});
  const memory = kata.memoryMiB || 512;

  let vm;
  try {
    vm = await createKernel({
      distro: `distros/${kata.image}`,
      memoryMiB: memory,
      memoryFallbackMiB: [384, 256].filter((m) => m < memory),
      worker: true,
      shared: true,
      cpus: 1,
      ...(kata.network ? { net: { kind: "net", backend: { kind: "wisp", servers: [wispUrl()] } } } : {}),
      consoleSize: { cols: Math.max(term.cols, 40), rows: Math.max(term.rows, 12) },
      onOutput: (bytes) => term.write(bytes),
      onProgress: (event) => {
        const label = stageLabels[event.stage];
        if (label) setStatus(label, "working");
      },
      log: (line) => console.warn(line),
    });
  } catch (error) {
    fail("The kernel did not boot", error?.message || String(error));
    return;
  }

  term.onData((data) => vm.write(data));
  term.onResize(({ cols, rows }) => vm.resize(cols, rows));
  vm.resize(term.cols, term.rows);
  term.focus();
  window.__vm = vm;

  vm.exited.then((result) => {
    setStatus(result.kind === "halt" && result.code === 0 ? "Powered off" : "Stopped", "error");
    term.write(`\r\n\x1b[33m[guest exited: ${result.kind} ${result.code}]\x1b[0m\r\n`);
  });

  try {
    setStatus("Installing tools", "working");
    const files = await toolsPromise;
    const fs = new MemoryFs();
    for (const name of kata.tools) fs.writeFile(`/${name}`, files[name], { mode: 0o755 });
    await vm.mount("/usr/local/bin", fs, { readOnly: true });
    await checkGuest(vm, kata);
    const extras = (kata.guestPackages || []).length ? ` + ${kata.guestPackages.join(", ")}` : "";
    setStatus(`Ready — ${kata.tools.join(", ")}${extras} on PATH${kata.network ? ", network up" : ""}`, "ready");
  } catch (error) {
    fail("The guest is not ready", error?.message || String(error));
  }
}

boot();
