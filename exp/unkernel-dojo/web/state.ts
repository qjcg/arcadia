// The dojo's state, read once before the desktop starts: dojo.json (written
// by the server or the static export: the release, its kernel and images,
// the katas, and whether this host carries guest networking), and the kata
// this load boots: ?kata=, else the last one picked, else the default.
// A kata may be named in full (03-emacs), by number (03) or by name (emacs).

export interface Image {
	url: string;
	size: number;
	imageId?: string;
}

export interface Distro extends Image {
	name: string;
}

export interface Check {
	run: string;
	expect: string;
}

export interface Kata {
	name: string;
	title: string;
	summary: string;
	tools: string[];
	network: boolean;
	checks: Check[];
	try: string[];
	/** The kata's own Alpine image (extra packages baked in), or none: the release's. */
	image?: Image;
}

export interface DojoConfig {
	tag: string;
	repo: string;
	linux: string;
	kernel: { up: string; smp: string | null; gl: string | null; vk: string | null };
	distros: Distro[];
	katas: Kata[];
	default: string;
	/** The Wisp proxy next to the page (relative URL), or "" where the host has none. */
	wisp: string;
}

const KATA_KEY = "dojo.kata";

// A static export isolates the page with a service worker (scripts/coi.js),
// which reloads the page once it controls it: wait for that rather than let
// the desktop start and fail its SharedArrayBuffer check. coiReady settles
// only when isolation cannot be had.
const coi = (window as unknown as { coiReady?: Promise<void> }).coiReady;
if (!crossOriginIsolated && coi) await coi;

const config: DojoConfig = await (await fetch(new URL("dojo.json", document.baseURI), { cache: "no-cache" })).json();

/** Finds a kata by its full name, its number or its name without the number. */
export function findKata(arg: string | null | undefined): Kata | undefined {
	if (!arg) return undefined;
	return config.katas.find((k) => k.name === arg)
		?? config.katas.find((k) => k.name.startsWith(`${arg}-`))
		?? config.katas.find((k) => k.name.endsWith(`-${arg}`));
}

const asked = new URLSearchParams(location.search).get("kata");
let saved: string | null = null;
try { saved = localStorage.getItem(KATA_KEY); } catch { /* storage blocked */ }
const kata: Kata = findKata(asked) ?? findKata(saved) ?? findKata(config.default) ?? config.katas[0]!;
try { localStorage.setItem(KATA_KEY, kata.name); } catch { /* storage blocked */ }

const page = (rel: string) => new URL(rel, document.baseURI);

/** The images the desktop offers: the release's, with Alpine replaced by the kata's own image when it has one. */
const distros: Distro[] = config.distros.map((d) =>
	d.name === "alpine" && kata.image ? { name: d.name, ...kata.image, url: page(kata.image.url).href } : { ...d, url: page(d.url).href });

export const dojo = {
	config,
	/** The Dojo launcher folder's titles, once web/apps.ts has loaded. */
	apps: [] as string[],
	kata,
	distros,
	kernel: {
		up: page(config.kernel.up),
		smp: config.kernel.smp ? page(config.kernel.smp) : null,
		gl: config.kernel.gl ? page(config.kernel.gl) : null,
		vk: config.kernel.vk ? page(config.kernel.vk) : null,
	},
	/** Boots another kata: the page reloads with ?kata=<name>. */
	switchTo(name: string) {
		try { localStorage.setItem(KATA_KEY, name); } catch { /* storage blocked */ }
		const url = new URL(location.href);
		url.searchParams.set("kata", name);
		// The settings the prelude picked for the last kata (web/dojo.ts).
		url.searchParams.delete("distro");
		url.searchParams.delete("wisp");
		location.assign(url);
	},
};
