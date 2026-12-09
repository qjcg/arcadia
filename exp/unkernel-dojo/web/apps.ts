// The launcher's Dojo folder (unkernel's app registry, apps/types.ts): one
// page app per kata, which reboots the desktop into it, then the current
// kata's "try" commands, each run in a terminal tab.
import { defineGroup, type AppDef } from "unkernel-web/apps/types.ts";
import { dojo } from "./state.ts";

const COLORS: [string, string] = ["#e6b35a", "#14160f"];

const offline = !dojo.config.wisp;
const OFFLINE_NOTE = " Guest networking is off on this host (it runs no Wisp proxy; Settings, Network can name one).";
const fetches = /\b(wget|curl)\b/;

const katas: AppDef[] = dojo.config.katas.map((k) => ({
	kind: "page" as const,
	id: `dojo-${k.name}`,
	title: `${k.name}${k.name === dojo.kata.name ? " (running)" : ""}`,
	desc: `${k.summary} Tools: ${k.tools.join(", ")}.${k.network && offline ? OFFLINE_NOTE : ""}`,
	icon: k.name.slice(0, 2),
	colors: COLORS,
	open() {
		if (k.name !== dojo.kata.name) dojo.switchTo(k.name);
	},
}));

const tries: AppDef[] = dojo.kata.try.filter((cmd) => !(offline && fetches.test(cmd))).map((cmd, i) => ({
	id: `dojo-try-${i}`,
	title: cmd,
	desc: `Run \`${cmd}\` (kata ${dojo.kata.name})`,
	icon: "$",
	colors: ["#3f3f46", "#18181b"] as [string, string],
	dir: "~",
	commands: [cmd],
}));

// The kernel source this page runs, as the old page's footer named it.
const source: AppDef = {
	kind: "page",
	id: "dojo-source",
	title: `Kernel source: ${dojo.config.tag}`,
	desc: `unkernel ${dojo.config.tag} (Linux ${dojo.config.linux}) from github.com/${dojo.config.repo}; licenses in licenses.md`,
	icon: "</>",
	colors: ["#334155", "#0f172a"],
	open() {
		window.open(`https://github.com/${dojo.config.repo}/tree/${dojo.config.tag}`, "_blank", "noopener");
	},
};

const group = defineGroup({
	id: "dojo",
	title: "Dojo",
	desc: `arcadia's unkernel dojo: katas, and arcadia's Go tools on PATH (kata ${dojo.kata.name})`,
	icon: "道",
	colors: COLORS,
}, [...katas, ...tries, source]);

// For the checks (scripts/verify-browser, through window.DOJO.apps).
dojo.apps = group.apps.map((a) => a.title);

export default group;
