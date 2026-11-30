// A Wisp v1 proxy (https://github.com/MercuryWorkshop/wisp-protocol).
// unkernel's browser network backend speaks this protocol: the guest's DNS
// lookup is answered with a stand-in address, and the TCP handshake carries
// the original hostname. This server resolves that name and opens the socket.
//
// Packet: type u8, stream id u32le, payload.
//   1 CONNECT  payload: type u8 (1 = TCP), port u16le, hostname
//   2 DATA
//   3 CONTINUE payload: u32le packet credit
//   4 CLOSE    payload: reason u8 (2 = clean)

import net from "node:net";
import { WebSocketServer } from "ws";

const CONNECT = 1;
const DATA = 2;
const CONTINUE = 3;
const CLOSE = 4;

const CLOSE_CLEAN = 2;
const CLOSE_NET = 3;
const CLOSE_INVALID = 65;
const CLOSE_UNREACHABLE = 66;
const CLOSE_TIMEOUT = 67;
const CLOSE_REFUSED = 68;

const CREDIT = 4096;
const CONNECT_MS = 20_000;

function packet(type, id, payload = Buffer.alloc(0)) {
  const buf = Buffer.alloc(5 + payload.length);
  buf[0] = type;
  buf.writeUInt32LE(id >>> 0, 1);
  if (payload.length) payload.copy(buf, 5);
  return buf;
}

function creditPacket(id) {
  const payload = Buffer.alloc(4);
  payload.writeUInt32LE(CREDIT, 0);
  return packet(CONTINUE, id, payload);
}

function reasonFor(error) {
  switch (error?.code) {
    case "ECONNREFUSED":
      return CLOSE_REFUSED;
    case "ENOTFOUND":
    case "EAI_AGAIN":
      return CLOSE_UNREACHABLE;
    case "ETIMEDOUT":
    case "EHOSTUNREACH":
    case "ENETUNREACH":
      return CLOSE_TIMEOUT;
    default:
      return CLOSE_NET;
  }
}

function handleSocket(ws) {
  const streams = new Map();
  ws.send(creditPacket(0));

  const sendClose = (id, reason) => {
    if (ws.readyState !== ws.OPEN) return;
    try {
      ws.send(packet(CLOSE, id, Buffer.from([reason])));
    } catch {}
  };

  const openStream = (id, payload) => {
    if (id === 0 || payload.length < 3 || payload[0] !== 1) {
      sendClose(id, CLOSE_INVALID);
      return;
    }
    const port = payload.readUInt16LE(1);
    const host = payload.subarray(3).toString("utf8");
    if (!host || !port) {
      sendClose(id, CLOSE_INVALID);
      return;
    }
    const socket = net.connect({ host, port, allowHalfOpen: true });
    const state = { socket, pending: [], open: false, finished: false };
    streams.set(id, state);
    const timer = setTimeout(() => {
      if (state.open || state.finished) return;
      state.finished = true;
      socket.destroy();
      streams.delete(id);
      sendClose(id, CLOSE_TIMEOUT);
    }, CONNECT_MS);
    socket.setNoDelay(true);
    socket.once("connect", () => {
      clearTimeout(timer);
      state.open = true;
      console.log(`[wisp] ${host}:${port}`);
      for (const chunk of state.pending) socket.write(chunk);
      state.pending = [];
    });
    socket.on("data", (chunk) => {
      for (let offset = 0; offset < chunk.length; offset += 32_768) {
        const slice = chunk.subarray(offset, Math.min(offset + 32_768, chunk.length));
        if (ws.readyState === ws.OPEN) ws.send(packet(DATA, id, slice));
      }
    });
    socket.on("end", () => {
      if (state.finished) return;
      state.finished = true;
      sendClose(id, CLOSE_CLEAN);
    });
    socket.on("error", (error) => {
      clearTimeout(timer);
      if (state.finished) return;
      state.finished = true;
      console.warn(`[wisp] ${host}:${port} ${error.code || error.message}`);
      streams.delete(id);
      sendClose(id, reasonFor(error));
    });
    socket.on("close", () => {
      clearTimeout(timer);
      streams.delete(id);
    });
  };

  ws.on("message", (data) => {
    const buf = Buffer.isBuffer(data) ? data : Buffer.from(data);
    if (buf.length < 5) return;
    const type = buf[0];
    const id = buf.readUInt32LE(1);
    const payload = buf.subarray(5);
    if (type === CONNECT) {
      openStream(id, payload);
      return;
    }
    if (type === DATA) {
      const state = streams.get(id);
      if (!state || state.finished) return;
      if (!state.open) state.pending.push(Buffer.from(payload));
      else state.socket.write(payload);
      if (ws.readyState === ws.OPEN) ws.send(creditPacket(id));
      return;
    }
    if (type === CLOSE) {
      const state = streams.get(id);
      if (!state) return;
      state.finished = true;
      state.socket.end();
    }
  });

  ws.on("close", () => {
    for (const state of streams.values()) state.socket.destroy();
    streams.clear();
  });
}

export function attachWisp(server) {
  const wss = new WebSocketServer({ noServer: true, perMessageDeflate: false });
  server.on("upgrade", (req, socket, head) => {
    const path = (req.url || "/").split("?")[0];
    if (path !== "/wisp" && path !== "/wisp/") {
      socket.destroy();
      return;
    }
    wss.handleUpgrade(req, socket, head, (ws) => {
      ws.binaryType = "nodebuffer";
      handleSocket(ws);
    });
  });
  return wss;
}
