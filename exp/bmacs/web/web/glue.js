// bmacs browser glue: bridges the editor core's effect queue
// to the browser. After every Surface step (patched host.js
// calls __bmacsAfterStep with the openWindow result), flush
// pending file injections, then drain save effects: each is
// downloaded and remembered in localStorage for next visit.
const pending = []
let lastUi = null
try {
  const raw = localStorage.getItem('bmacs-files-v1')
  if (raw) for (const [name, text] of Object.entries(JSON.parse(raw))) pending.push({ name, text })
} catch {}

function setStatus(t) {
  const el = document.getElementById('bmacs-status')
  if (el) el.textContent = t
}

function allocStr(e, s) {
  const bytes = new TextEncoder().encode(s)
  const ptr = e.blood_alloc(Math.max(bytes.length, 1), 16) >>> 0
  new Uint8Array(e.memory.buffer, ptr, bytes.length).set(bytes)
  return { ptr, len: bytes.length }
}

function saveFile(name, text) {
  try {
    const raw = localStorage.getItem('bmacs-files-v1')
    const map = raw ? JSON.parse(raw) : {}
    map[name] = text
    localStorage.setItem('bmacs-files-v1', JSON.stringify(map))
  } catch {}
  const blob = new Blob([text], { type: 'text/plain' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 4000)
}

function poll(ui) {
  lastUi = ui
  const e = ui.exports, h = ui.handle
  try {
    while (pending.length) {
      const f = pending.shift()
      const n = allocStr(e, f.name), t = allocStr(e, f.text)
      e.bmacs_open_file(h, n.ptr, n.len, t.ptr, t.len)
      e.blood_free(n.ptr, Math.max(n.len, 1))
      e.blood_free(t.ptr, Math.max(t.len, 1))
    }
    while (e.bmacs_effect_count(h) > 0) {
      const need = e.bmacs_take_effect(h, 0, 0) >>> 0
      if (!need) break
      const ptr = e.blood_alloc(need, 16) >>> 0
      const got = e.bmacs_take_effect(h, ptr, need) >>> 0
      const buf = new Uint8Array(e.memory.buffer, ptr, got)
      const kind = buf[0]
      const nl = (buf[1] | (buf[2] << 8) | (buf[3] << 16) | (buf[4] << 24)) >>> 0
      const name = new TextDecoder().decode(buf.slice(5, 5 + nl))
      const text = new TextDecoder().decode(buf.slice(5 + nl))
      e.blood_free(ptr, need)
      if (kind === 1) { saveFile(name, text); setStatus(`Saved ${name}`) }
    }
  } catch (err) {
    console.warn('bmacs glue', err)
  }
}
globalThis.__bmacsAfterStep = poll

function nudge() {
  const s = document.getElementById('surface')
  if (!s) return
  const r = s.getBoundingClientRect()
  const opts = { bubbles: true, clientX: r.left + r.width / 2, clientY: r.top + r.height / 2, pointerId: 1, isPrimary: true }
  s.dispatchEvent(new PointerEvent('pointerdown', opts))
  s.dispatchEvent(new PointerEvent('pointerup', opts))
}

const input = document.getElementById('bmacs-file')
input?.addEventListener('change', async () => {
  for (const f of input.files) pending.push({ name: f.name, text: await f.text() })
  input.value = ''
  nudge()
})
addEventListener('dragover', ev => ev.preventDefault())
addEventListener('drop', async ev => {
  ev.preventDefault()
  for (const f of ev.dataTransfer.files) pending.push({ name: f.name, text: await f.text() })
  nudge()
})

// Keyboard forwarding lives in the patched host.js (see the
// "bmacs patch" markers): the host's own send() path is the
// one that reliably dispatches EV_KEY into the Wasm scene.
