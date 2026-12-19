import * as jsnesMod from "jsnes";
const jsnes = jsnesMod.NES ? jsnesMod : (jsnesMod.default || jsnesMod);

const SCREEN_W = 256;
const SCREEN_H = 240;
const FRAME_MS = 1000 / 60;

const canvas = document.getElementById("nes-screen");
const ctx = canvas.getContext("2d", { alpha: false });
const statusEl = document.getElementById("status-banner");
const muteBtn = document.getElementById("btn-mute");
const resetBtn = document.getElementById("btn-reset");

const imageData = ctx.createImageData(SCREEN_W, SCREEN_H);
const buf32 = new Uint32Array(imageData.data.buffer);

// Simple ring buffer for NES APU audio samples
const AUDIO_BUF_SIZE = 8192;
const audioL = new Float32Array(AUDIO_BUF_SIZE);
const audioR = new Float32Array(AUDIO_BUF_SIZE);
let audioWrite = 0;
let audioRead = 0;
let audioCtx = null;
let muted = false;

function unlockAudio() {
  if (audioCtx) {
    if (audioCtx.state === "suspended") {
      audioCtx.resume().catch(() => {});
    }
    return;
  }
  const AudioCtx = window.AudioContext || window.webkitAudioContext;
  if (!AudioCtx) return;
  try {
    audioCtx = new AudioCtx({ sampleRate: 44100 });
    const node = audioCtx.createScriptProcessor(1024, 0, 2);
    node.onaudioprocess = (ev) => {
      const outL = ev.outputBuffer.getChannelData(0);
      const outR = ev.outputBuffer.getChannelData(1);
      for (let i = 0; i < outL.length; i++) {
        if (muted || audioRead === audioWrite) {
          outL[i] = 0;
          outR[i] = 0;
        } else {
          outL[i] = audioL[audioRead];
          outR[i] = audioR[audioRead];
          audioRead = (audioRead + 1) & (AUDIO_BUF_SIZE - 1);
        }
      }
    };
    node.connect(audioCtx.destination);
  } catch {
    audioCtx = null;
  }
}

const nes = new jsnes.NES({
  onFrame(frameBuffer) {
    for (let i = 0; i < SCREEN_W * SCREEN_H; i++) {
      buf32[i] = 0xff000000 | frameBuffer[i];
    }
    ctx.putImageData(imageData, 0, 0);
  },
  onAudioSample(left, right) {
    const next = (audioWrite + 1) & (AUDIO_BUF_SIZE - 1);
    if (next !== audioRead) {
      audioL[audioWrite] = left;
      audioR[audioWrite] = right;
      audioWrite = next;
    }
  },
});

const BTN_MAP = {
  A: jsnes.Controller.BUTTON_A,
  B: jsnes.Controller.BUTTON_B,
  SELECT: jsnes.Controller.BUTTON_SELECT,
  START: jsnes.Controller.BUTTON_START,
  UP: jsnes.Controller.BUTTON_UP,
  DOWN: jsnes.Controller.BUTTON_DOWN,
  LEFT: jsnes.Controller.BUTTON_LEFT,
  RIGHT: jsnes.Controller.BUTTON_RIGHT,
};

const KEY_MAP = {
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
  Enter: "START",
  ShiftRight: "SELECT",
  ShiftLeft: "SELECT",
};

function pressBtn(name) {
  unlockAudio();
  const id = BTN_MAP[name];
  if (id !== undefined) nes.buttonDown(1, id);
}

function releaseBtn(name) {
  const id = BTN_MAP[name];
  if (id !== undefined) nes.buttonUp(1, id);
}

window.addEventListener("keydown", (e) => {
  if (e.code === "KeyM") {
    toggleMute();
    return;
  }
  const btn = KEY_MAP[e.code];
  if (btn) {
    e.preventDefault();
    pressBtn(btn);
  }
});

window.addEventListener("keyup", (e) => {
  const btn = KEY_MAP[e.code];
  if (btn) {
    e.preventDefault();
    releaseBtn(btn);
  }
});

// Touch / Pointer buttons
for (const el of document.querySelectorAll("[data-btn]")) {
  const name = el.getAttribute("data-btn");
  const onDown = (e) => {
    e.preventDefault();
    el.classList.add("active");
    pressBtn(name);
  };
  const onUp = (e) => {
    e.preventDefault();
    el.classList.remove("active");
    releaseBtn(name);
  };
  el.addEventListener("pointerdown", onDown);
  el.addEventListener("pointerup", onUp);
  el.addEventListener("pointercancel", onUp);
  el.addEventListener("pointerleave", onUp);
}

function toggleMute() {
  muted = !muted;
  muteBtn.textContent = muted ? "Sound: Off" : "Sound: On";
  muteBtn.setAttribute("aria-pressed", String(muted));
}

muteBtn.addEventListener("click", () => {
  unlockAudio();
  toggleMute();
});

let romBinary = "";
resetBtn.addEventListener("click", () => {
  unlockAudio();
  if (romBinary) {
    nes.loadROM(romBinary);
  }
});

let lastTime = 0;
let accum = 0;
let running = false;

function loop(now) {
  if (!running) return;
  if (lastTime === 0) lastTime = now;
  const dt = Math.min(now - lastTime, 100);
  lastTime = now;
  accum += dt;
  while (accum >= FRAME_MS) {
    nes.frame();
    accum -= FRAME_MS;
  }
  requestAnimationFrame(loop);
}

async function boot() {
  try {
    const resp = await fetch("./billy-bear.nes");
    if (!resp.ok) throw new Error("HTTP " + resp.status);
    const bytes = new Uint8Array(await resp.arrayBuffer());
    let bin = "";
    for (let i = 0; i < bytes.length; i++) {
      bin += String.fromCharCode(bytes[i]);
    }
    romBinary = bin;
    nes.loadROM(romBinary);
    statusEl.hidden = true;
    running = true;
    requestAnimationFrame(loop);
  } catch (err) {
    statusEl.textContent = "Failed to load ROM: " + err.message;
  }
}

boot();
