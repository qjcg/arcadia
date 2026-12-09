// The dojo's prelude, imported before unkernel's page (main.tsx) runs:
//
//   - picks the boot settings the kata needs, as URL parameters the page
//     reads like any link's (?distro=alpine for a kata, ?wisp= for this
//     host's proxy, or ?wisp=0 where there is none), unless the URL or the
//     user's saved settings already say otherwise;
//   - once the guest's user space is up, mounts the kata's Go tools
//     read-only at /usr/local/bin (on PATH in Alpine and Debian alike);
//   - exposes window.DOJO for the checks (scripts/verify).
import { MemoryFs } from "unkernel-js/core/index.ts";
import { dojo } from "./state.ts";

const MOUNT = "/usr/local/bin";

function savedSettings(): Record<string, string> {
	try { return JSON.parse(localStorage.getItem("kw.settings") ?? "{}") ?? {}; } catch { return {}; }
}

const url = new URL(location.href);
const params = url.searchParams;
const saved = savedSettings();
let changed = false;
if (!params.has("distro") && (params.has("kata") || !saved.distro)) {
	params.set("distro", "alpine");
	changed = true;
}
if (!params.has("wisp") && !params.has("net") && !saved.wisp) {
	const ws = dojo.config.wisp ? new URL(dojo.config.wisp, document.baseURI) : null;
	if (ws) ws.protocol = ws.protocol === "https:" ? "wss:" : "ws:";
	params.set("wisp", ws && dojo.kata.network ? ws.href : "0");
	changed = true;
}
if (!params.has("kata")) {
	params.set("kata", dojo.kata.name);
	changed = true;
}
if (changed) history.replaceState(history.state, "", url);

interface ExecResult { exitCode: number | null; stdout: string; stderr: string }
interface Vm {
	mount(path: string, fs: MemoryFs, opts?: { readOnly?: boolean }): Promise<unknown>;
	exec(file: string, args: string[], opts?: { user?: string }): Promise<ExecResult>;
}
interface KWish {
	vm?: Vm;
	ui?: { stageState(id: string): string | null };
	term?: { notice?(msg: string): void };
	config?: { guest?: string; wisp?: string[] };
}
const KW = (): KWish => (window as unknown as { KW?: KWish }).KW ?? {};

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

async function userSpace(): Promise<Vm> {
	for (;;) {
		const kw = KW();
		const stage = kw.ui?.stageState("userspace");
		if (kw.vm && (stage === "done" || stage === "skip")) return kw.vm;
		await sleep(250);
	}
}

async function mountTools(): Promise<Vm> {
	const files = await Promise.all(dojo.kata.tools.map(async (name) => {
		const res = await fetch(new URL(`bin/${name}`, document.baseURI));
		if (!res.ok) throw new Error(`GET bin/${name}: ${res.status}`);
		return [name, new Uint8Array(await res.arrayBuffer())] as const;
	}));
	const vm = await userSpace();
	const fs = new MemoryFs();
	for (const [name, bytes] of files) fs.writeFile(`/${name}`, bytes, { mode: 0o755 });
	await vm.mount(MOUNT, fs, { readOnly: true });
	KW().term?.notice?.(`dojo: kata ${dojo.kata.name}: ${dojo.kata.tools.join(", ")} on PATH (${MOUNT})`);
	return vm;
}

const w = window as unknown as { __dojoState?: string };
w.__dojoState = "booting";
const ready = mountTools();
ready.then(() => { w.__dojoState = "ready"; }, (e) => {
	w.__dojoState = `error: ${(e as Error)?.message ?? e}`;
	console.error("[dojo]", e);
});

async function sh(vm: Vm, script: string): Promise<ExecResult> {
	return vm.exec("sh", ["-lc", script], { user: "root" });
}

/** Checks the kata in the guest: its tools on PATH and their versions, its checks, and the network. */
async function check(): Promise<{ ok: boolean; results: { what: string; ok: boolean; out: string }[] }> {
	const vm = await ready;
	const results: { what: string; ok: boolean; out: string }[] = [];
	const run = async (what: string, script: string, expect: string, wantOk = true) => {
		const r = await sh(vm, script);
		const out = `${r.stdout ?? ""}${r.stderr ?? ""}`;
		results.push({ what, ok: (r.exitCode === 0) === wantOk && out.includes(expect), out: out.slice(0, 400) });
	};
	for (const tool of dojo.kata.tools) await run(`command -v ${tool}`, `command -v ${tool}`, `${MOUNT}/${tool}`);
	for (const c of dojo.kata.checks) await run(c.run, c.run, c.expect);
	const net = !!KW().config?.wisp?.length;
	await run(net ? "network" : "no network", "wget -q -T 10 -O- https://example.com/ | grep -c 'Example Domain'", net ? "1" : "", net);
	return { ok: results.every((r) => r.ok), results };
}

(window as unknown as { DOJO: unknown }).DOJO = { kata: dojo.kata, config: dojo.config, ready: ready.then(() => true), check, switchTo: dojo.switchTo, get apps() { return dojo.apps; } };
