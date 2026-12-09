// Cross-origin isolation for static hosts that cannot set response headers
// (GitHub Pages). One file, two roles, picked by where it runs:
//
//   page:            registers itself as a service worker, then reloads once
//                    the worker controls the page.
//   service worker:  re-serves every response with the COOP, COEP and CORP
//                    headers unkernel needs for SharedArrayBuffer.
//
// scripts/export (Go) copies this next to index.html and loads it first in
// <head>, so the worker's scope is the dojo folder. The dojo's own server
// (go run ./server) does not need it: it sends the headers itself. unkernel's
// page also registers a worker of its own (vm-sw.js, the guest preview) at
// /vm/ on the origin's root, which only works when the page is served from
// there (see the README).

if (typeof window === "undefined") {
  self.addEventListener("install", () => self.skipWaiting());
  self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()));
  self.addEventListener("fetch", (event) => {
    const request = event.request;
    if (request.cache === "only-if-cached" && request.mode !== "same-origin") return;
    event.respondWith(
      fetch(request).then((response) => {
        if (response.status === 0) return response;
        const headers = new Headers(response.headers);
        headers.set("Cross-Origin-Opener-Policy", "same-origin");
        headers.set("Cross-Origin-Embedder-Policy", "require-corp");
        headers.set("Cross-Origin-Resource-Policy", "same-origin");
        return new Response(response.body, {
          status: response.status,
          statusText: response.statusText,
          headers,
        });
      }),
    );
  });
} else if (!window.crossOriginIsolated) {
  // web/dojo.ts waits on this. It settles only when isolation cannot be had; on
  // success the page reloads first and the promise never resolves.
  window.coiReady = new Promise((giveUp) => {
    const tried = "coi-reload";
    if (!window.isSecureContext || !("serviceWorker" in navigator) || sessionStorage.getItem(tried)) {
      giveUp();
      return;
    }
    const reload = () => {
      sessionStorage.setItem(tried, "1");
      location.reload();
    };
    navigator.serviceWorker
      .register(document.currentScript.src)
      .then((registration) => {
        if (registration.active && navigator.serviceWorker.controller) return giveUp();
        if (registration.active && !navigator.serviceWorker.controller) return reload();
        navigator.serviceWorker.addEventListener("controllerchange", reload, { once: true });
      })
      .catch(giveUp);
  });
}
