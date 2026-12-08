// One terminal API over xterm.js and ghostty-web (libghostty-vt in WASM).
// Both expose the xterm-style Terminal/FitAddon surface; the differences are
// where they load from, ghostty's WASM init, and the optional Alt fix.

const theme = {
  background: "#14160f",
  foreground: "#ebe6d6",
  cursor: "#e6b35a",
  cursorAccent: "#14160f",
  selectionBackground: "#3d4a28",
  black: "#14160f",
  red: "#e07a5f",
  green: "#b7c77a",
  yellow: "#e6b35a",
  blue: "#8fb4c9",
  magenta: "#d4a0b0",
  cyan: "#9dcec4",
  white: "#ebe6d6",
  brightBlack: "#6e6a5e",
  brightWhite: "#f6f3ea",
};

const options = {
  cursorBlink: true,
  fontFamily: 'ui-monospace, "SF Mono", "Cascadia Code", Menlo, Consolas, monospace',
  fontSize: window.matchMedia("(max-width: 720px)").matches ? 13 : 14,
  scrollback: 4000,
  theme,
};

function addStylesheet(href) {
  const link = document.createElement("link");
  link.rel = "stylesheet";
  link.href = href;
  document.head.append(link);
}

async function openXterm(screen) {
  addStylesheet("vendor/xterm/xterm.css");
  const [{ Terminal }, { FitAddon }] = await Promise.all([
    import("../vendor/xterm/xterm.mjs"),
    import("../vendor/xterm/addon-fit.mjs"),
  ]);
  const term = new Terminal({ ...options, lineHeight: 1.15 });
  const fit = new FitAddon();
  term.loadAddon(fit);
  term.open(screen);
  fit.fit();
  window.addEventListener("resize", () => fit.fit());
  return term;
}

async function openGhostty(screen, kata) {
  const { FitAddon, Terminal, init } = await import("../vendor/ghostty/ghostty-web.js");
  await init();
  const term = new Terminal(options);
  const fit = new FitAddon();
  term.loadAddon(fit);
  term.open(screen);
  fit.fit();
  fit.observeResize();
  if (kata.altSendsEscape) {
    // libghostty's key encoder drops Alt on printable keys and emits the bare
    // character. Emacs reads Meta as an ESC prefix, which is what a terminal
    // sends for Alt.
    term.attachCustomKeyEventHandler((event) => {
      if (!event.altKey || event.ctrlKey || event.metaKey || event.key.length !== 1) return false;
      term.input(`\u001b${event.key}`, true);
      return true;
    });
  }
  return term;
}

export async function openTerminal(screen, kata) {
  if (kata.terminal === "xterm") return openXterm(screen);
  if (kata.terminal === "ghostty") return openGhostty(screen, kata);
  throw new Error(`unknown terminal ${JSON.stringify(kata.terminal)}`);
}
