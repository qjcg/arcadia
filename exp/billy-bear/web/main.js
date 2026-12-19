import FCEUX from "em-fceux";

// em-fceux controller bit indices:
// Controller 1 (bits 0..7): A=0, B=1, Select=2, Start=3, Up=4, Down=5, Left=6, Right=7
// Controller 2 (bits 8..15): Left=14 (CAM CCW), Right=15 (CAM CW)
const BIT = {
  A: 1 << 0,
  B: 1 << 1,
  SELECT: 1 << 2,
  START: 1 << 3,
  UP: 1 << 4,
  DOWN: 1 << 5,
  LEFT: 1 << 6,
  RIGHT: 1 << 7,
  CAM_CCW: 1 << 14,
  CAM_CW: 1 << 15,
};

const KEY_TO_BTN = {
  ArrowUp: "UP",
  KeyW: "UP",
  ArrowDown: "DOWN",
  KeyS: "DOWN",
  ArrowLeft: "LEFT",
  KeyA: "LEFT",
  ArrowRight: "RIGHT",
  KeyD: "RIGHT",
  KeyZ: "A",
  KeyK: "A",
  Space: "A",
  KeyX: "B",
  KeyJ: "B",
  ShiftLeft: "B",
  ShiftRight: "B",
  Enter: "START",
  Tab: "SELECT",
  KeyQ: "CAM_CCW",
  BracketLeft: "CAM_CCW",
  KeyE: "CAM_CW",
  BracketRight: "CAM_CW",
};

const statusEl = document.getElementById("status-banner");
const btnMute = document.getElementById("btn-mute");
const btnReset = document.getElementById("btn-reset");

let fceux = null;
let controllerBits = 0;
let muted = false;
let romBytes = null;
let rafId = 0;
let audioUnlocked = false;

function unlockAudio() {
  if (!fceux || audioUnlocked) return;
  audioUnlocked = true;
  if (fceux._audioContext && fceux._audioContext.state === "suspended") {
    fceux._audioContext.resume().catch(() => {});
  }
}

function setBtn(name, down) {
  const mask = BIT[name];
  if (!mask) return;
  if (down) {
    controllerBits |= mask;
  } else {
    controllerBits &= ~mask;
  }
  if (fceux) {
    fceux.setControllerBits(controllerBits);
  }
}

function loop() {
  if (fceux) {
    fceux.update();
  }
  rafId = requestAnimationFrame(loop);
}

// Keyboard controls
window.addEventListener("keydown", (e) => {
  const name = KEY_TO_BTN[e.code];
  if (!name) return;
  e.preventDefault();
  unlockAudio();
  setBtn(name, true);
});

window.addEventListener("keyup", (e) => {
  const name = KEY_TO_BTN[e.code];
  if (!name) return;
  e.preventDefault();
  setBtn(name, false);
});

window.addEventListener("blur", () => {
  controllerBits = 0;
  if (fceux) fceux.setControllerBits(0);
});

// Touch / pointer gamepad controls
for (const el of document.querySelectorAll("[data-btn]")) {
  const name = el.getAttribute("data-btn");
  const press = (e) => {
    e.preventDefault();
    unlockAudio();
    el.classList.add("active");
    setBtn(name, true);
  };
  const release = (e) => {
    e.preventDefault();
    el.classList.remove("active");
    setBtn(name, false);
  };
  el.addEventListener("pointerdown", press);
  el.addEventListener("pointerup", release);
  el.addEventListener("pointercancel", release);
  el.addEventListener("pointerleave", release);
}

btnMute.addEventListener("click", () => {
  unlockAudio();
  muted = !muted;
  if (fceux) fceux.setMuted(muted);
  btnMute.textContent = muted ? "Sound: Off" : "Sound: On";
  btnMute.setAttribute("aria-pressed", String(muted));
});

btnReset.addEventListener("click", () => {
  unlockAudio();
  if (fceux && romBytes) {
    controllerBits = 0;
    fceux.setControllerBits(0);
    fceux.reset();
  }
});

async function boot() {
  try {
    statusEl.textContent = "Loading MMC5 WASM emulator…";
    const [mod, resp] = await Promise.all([
      FCEUX({ locateFile: (path) => "./" + path }),
      fetch("./billy-bear.nes"),
    ]);
    if (!resp.ok) throw new Error("Failed to fetch billy-bear.nes (HTTP " + resp.status + ")");
    romBytes = new Uint8Array(await resp.arrayBuffer());

    fceux = mod;
    if (!fceux.init("#nes-screen")) {
      throw new Error("FCEUX canvas init failed");
    }
    fceux.setConfig("system-port-2", "controller");
    fceux.loadGame(romBytes, "billy-bear.nes");
    fceux.setMuted(muted);
    statusEl.hidden = true;

    // Expose tiny test hook for automated verification
    window.__billyBear = {
      ready: true,
      md5: fceux.gameMd5(),
      press: (name) => setBtn(name, true),
      release: (name) => setBtn(name, false),
      stepFrames: (n) => {
        for (let i = 0; i < n; i++) {
          fceux.update();
        }
      },
    };

    cancelAnimationFrame(rafId);
    rafId = requestAnimationFrame(loop);
  } catch (err) {
    statusEl.textContent = "Error: " + (err && err.message ? err.message : String(err));
    console.error(err);
  }
}

boot();
