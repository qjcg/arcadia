// Swords browser glue: the game itself is pure Blood
// (surface.wasm over the vendored pkg/ui.web host). This
// file only brings the page up: status line, error surface,
// and a synthetic centre tap that focuses the scene inside
// Blood (keyboard input and the 60 fps tick chain arm on
// first pointer contact, like bmacs-web's nudge).
const statusEl = document.getElementById('status')
const errEl = document.getElementById('error')

function setStatus(t) {
  if (statusEl) statusEl.textContent = t
}

addEventListener('error', ev => {
  if (errEl && ev.message) {
    errEl.hidden = false
    errEl.textContent = ev.message
  }
})

function nudge() {
  const s = document.getElementById('surface')
  if (!s) return
  const r = s.getBoundingClientRect()
  const opts = {
    bubbles: true,
    clientX: r.left + r.width / 2,
    clientY: r.top + r.height / 2,
    pointerId: 1,
    isPrimary: true,
  }
  s.dispatchEvent(new PointerEvent('pointerdown', opts))
  s.dispatchEvent(new PointerEvent('pointerup', opts))
  setStatus('The seal is cast — drag a face to twist its layer')
}

setTimeout(nudge, 400)
setTimeout(nudge, 1600)

// Optional: force the Canvas 2D renderer (the host's WebGPU tri
// pipeline is patched in, best-effort; 2D is the verified path).
try {
  if (localStorage.getItem('swords-force-2d') === '1') globalThis.__swordsForce2d = true
} catch {}
