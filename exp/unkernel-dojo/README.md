# unkernel-dojo

[unkernel]'s full desktop (a Linux kernel compiled to WebAssembly, booted in
the browser) with arcadia's Go tools on `PATH`. Each kata is a step of the
build-up: it boots its own aarch64 Alpine guest image with its own tools, and
the desktop's **Dojo** launcher folder switches between them.

| Kata         | Tools on `PATH`                      | Guest image       | Network |
| ------------ | ------------------------------------ | ----------------- | ------- |
| `01-terebra` | terebra                              | stock Alpine      | off     |
| `02-quartet` | terebra, pavona, fractalis, elbereth | stock Alpine      | Wisp    |
| `03-emacs`   | `02-quartet`'s                       | Alpine + Emacs    | Wisp    |

The page is upstream's own web UI (window manager, terminal, launcher, file
manager, settings, Debian with GL and Vulkan, OPFS disks), built from the
pinned upstream source by a Go program. The dojo adds three small modules:
`web/state.ts` picks the kata, `web/dojo.ts` mounts its tools, and
`web/apps.ts` adds the Dojo launcher folder. Upstream is tracked by one pin,
[`unkernel.json`](unkernel.json), which a daily workflow moves forward (see
[Upgrading unkernel](#upgrading-unkernel)).

## Run

Needs Go, and erofs-utils with zstd (`mkfs.erofs`, `fsck.erofs`) for katas
with extra guest packages. There is no Node or npm step: the tooling is Go,
and only the page code in `web/` and `scripts/coi.js` is JavaScript. The
browser needs JSPI (current Chrome, Edge or Firefox).

```sh
go run ./scripts/stage     # or: go tool task stage
go run ./server            # http://127.0.0.1:8741/
```

`?kata=<name>` (or a number, or the bare name: `?kata=2`, `?kata=quartet`)
picks the kata, and the choice is remembered, so a bare URL reopens the last
one. `go run ./server 01` (or `$KATA`) only sets the kata a first visit opens.
Upstream's own parameters still work: `?distro=debian` boots stock Debian
(the kata's tools are mounted only in its Alpine guest), `?wisp=<url>` or
`?wisp=0` overrides the network, and `?net=0` turns it off.

## How it works

```text
unkernel-dojo/
  unkernel.json      the pinned upstream release (tag, commit, hashes)
  web/               the dojo's page modules (TypeScript, built by esbuild)
  katas/NN-name/     kata.json
  server/            go run ./server: headers, Range, dojo.json, Wisp proxy
  scripts/           stage, export, bump, verify, verify-browser,
                     build-image, and coi.js (the export's service worker)
  internal/          dojo (pin, katas, server, page build), webui (esbuild +
                     Tailwind in Go), wisp (the proxy), headless (chromedp)
  staging/           build output, gitignored
  dist/              static export, gitignored
```

`go run ./scripts/stage`:

1. Reads `unkernel.json`, downloads GitHub's tarball of the pinned commit and
   the release's `page.json`, and checks both against their pinned SHA-256.
   `page.json` names the size and SHA-256 of every release asset, so each
   kernel, GL/Vulkan helper and distro image downloaded next is checked
   against it. Everything is cached in `~/.cache/unkernel/`.
2. Installs the page's npm dependencies (React, wterm, wland, Geist,
   Tailwind) as registry tarballs, checked against the sha512 integrity in
   upstream's `pnpm-lock.yaml`. No Node or npm runs.
3. Builds upstream's `web/` with esbuild's Go API (`internal/webui`), standing
   in for Vite: `?url` and `?raw` imports, `import.meta.glob`, workers from
   `new URL(..., import.meta.url)`, and assets with hashed names. Tailwind 4
   runs inside Go through goja. The kernel module (`virtual:unkernel-kernel`)
   is the dojo's `web/kernel.ts`. Two checked patches (each must match
   exactly once, or the build fails) add the Dojo launcher group and the
   About footer line naming the kernel source tag.
4. Stages the kernel and distro images, cross-compiles each kata's tools
   (`CGO_ENABLED=0 GOOS=linux GOARCH=arm64`), and runs `build-image` for
   katas with `guestPackages`.
5. Writes `dojo.json`, which the page reads before the desktop starts: the
   release, the kernel and image URLs, the katas, and the Wisp proxy.

A kata's guest keeps the distro name `alpine` (upstream keys its Alpine
setup on that name); the dojo only points it at the kata's image. Once the
desktop reaches userspace, `web/dojo.ts` mounts the kata's tools read-only at
`/usr/local/bin` with unkernel's `MemoryFs`, and sets `window.DOJO`.

### kata.json

| Field           | Meaning                                                 |
| --------------- | ------------------------------------------------------- |
| `title`         | the launcher name                                       |
| `summary`       | the launcher description                                |
| `tools`         | Go tools mounted at `/usr/local/bin`                    |
| `network`       | guest TCP through the server's Wisp proxy               |
| `guestPackages` | Alpine packages baked into the kata's guest image       |
| `guestPrune`    | globs dropped from those packages                       |
| `checks`        | commands `verify` runs in the guest, with their output  |
| `try`           | commands the Dojo folder opens in a terminal            |

Unknown fields are an error. The tool list in `internal/dojo/dojo.go` maps
names to package paths in this repo; a new kata is a new folder.

### Guest images

`build-image` extracts the stock erofs image, resolves the packages from the
matching Alpine release's aarch64 APKINDEX, unpacks them on top, and repacks
with unkernel's `KWDISTRO` header. Every byte is checked the way `apk` does:
the APKINDEX's RSA signature against the keys in the stock image's
`/etc/apk/keys` (and the stock image against the pin), each package's control
section against the index's `C:` checksum, and its data against the control
section's `datahash`. `MKFS_EROFS`, `FSCK_EROFS` and `ALPINE_MIRROR` override
the tools and the mirror. An image is rebuilt only when the stock image or
its package list changes, or with `stage -force`.

## Network and the Wisp proxy

Browsers cannot open TCP sockets, so guest networking goes through a [Wisp]
v1 proxy next to the page (`internal/wisp`, at `/wisp/`). The proxy is
limited so it is not an open relay:

- It dials only public internet addresses. Loopback, RFC 1918, CGNAT,
  link-local (cloud metadata), ULA, multicast and other special ranges are
  refused after DNS resolution, so a name pointing at them is refused too.
  `go run ./server -allow-private` (or `WISP_ALLOW_PRIVATE=1`) lifts this,
  for a guest that should reach the host or its LAN.
- At most 16 sessions, 64 streams per session, and 1 MiB per message.

The server binds `127.0.0.1:8741` by default (`HOST`, `PORT`). It sets
header-read and idle timeouts; there is no whole-request timeout, since images
stream for as long as they need and WebSockets stay open.

## Static export and GitHub Pages

`go run ./scripts/export` (after `stage`) writes the staged site as plain
files into `dist/`, for a host that only serves files. Every URL is relative,
so it works from a subpath such as `/arcadia/unkernel-dojo/`. All release
assets are self-hosted (about 185 MiB, most of it the Debian image), because
upstream's mirror only answers the origins it knows.

- Headers: `coi.js` is installed as a service worker that adds the
  cross-origin isolation headers, and the page reloads once on the first
  visit. It needs HTTPS or `localhost`.
- What does not work on Pages, and why:
  - Guest networking, by default. There is no proxy next to the page, and
    upstream's public Wisp server refuses other origins. Networked katas say
    so in the Dojo folder, and `wget` hints are hidden. A user with their own
    Wisp server can set it in the desktop's Settings (or `?wisp=wss://...`).
    Anything that needs the network needs that too: Debian's `apt`, the
    launcher's app installers, and Tailscale.
  - Guest web previews (the Browser app opening a guest port). Upstream's
    `vm-sw.js` claims `/vm/` with root-absolute paths, so it only works when
    the page is served from the root of its origin, as with `go run ./server`.
  - GL and Vulkan apps are Debian-only and depend on the browser's WebGL2 and
    WebGPU, as upstream.
  - OPFS disks work, but are per origin: every Pages site of the same user
    (`qjcg.github.io`) shares them.

The repository's Pages workflow
([`pages.yml`](../../.github/workflows/pages.yml)) builds and publishes this
export; see the [site README](../../site/README.md).

## Upgrading unkernel

`unkernel.json` is the only place the dojo names an upstream version:

```json
{
  "repo": "pithings/unkernel",
  "tag": "v0.3.0-261208-e33fa0c",
  "commit": "e33fa0cd7c874eda0f3d586eb58832b14ccea7b1",
  "sourceSha256": "...",
  "pageSha256": "..."
}
```

To move to the latest release by hand:

```sh
go tool task bump            # or: go run ./scripts/bump [-tag vX]
go tool task test stage verify export verify:static
```

`bump` asks GitHub for the latest release, resolves its commit (and checks
that the tag's short hash matches), hashes the source tarball and
`page.json`, and rewrites the pin. Everything else (asset hashes, npm
integrity) follows from those two hashes. If upstream changes a file the dojo
patches, `stage` fails naming the patch; update it in `internal/dojo/page.go`.

The [`unkernel-bump`](../../.github/workflows/unkernel-bump.yml) workflow runs
`bump` daily (and on demand). When there is a new release it opens a pull
request `chore(unkernel-dojo): bump unkernel to <tag>` with the upstream
compare link. The [`unkernel-dojo`](../../.github/workflows/unkernel-dojo.yml)
workflow tests every dojo pull request: `go test`, `stage`, `export`, and
`verify-browser -static` booting every kata from the export, offline.

Pull requests opened with the workflow's `GITHUB_TOKEN` do not start other
workflows, so the bump workflow dispatches the dojo and Pages checks on its
branch itself. It needs **Settings → Actions → General → Workflow
permissions → Allow GitHub Actions to create and approve pull requests**.

## Scripts

Run from this folder with `go run ./scripts/<name>`, or through
`Taskfile.yaml` (`go tool task <name>`; from the repository root,
`go tool task -t site/Taskfile.yaml dojo:<name>`).

- `stage [-force] [kata ...]`: fills `staging/` (above).
- `bump [-tag vX] [-check]`: moves the pin (above).
- `export [-out DIR]`: the static export.
- `verify [-shots DIR] [kata ...]`: serves the dojo in-process and boots each
  kata in headless Chrome. Through the page's unkernel VM it checks
  `command -v` and a version command for every tool, the kata's `checks`, a
  shell prompt in the console, and `wget https://example.com/` through the
  proxy (or that it fails with networking off; `NET_URL` overrides the URL).
- `verify-browser [-static DIR] [-shots DIR]`: opens the desktop, checks that
  it is cross-origin isolated and renders, switches through every kata with
  `DOJO.switchTo`, and checks the tools and that a bare URL reopens the last
  kata. `-static dist` serves the export under `/arcadia/unkernel-dojo/`
  without headers, as GitHub Pages does.
- `build-image`: one kata image (above).

Both verify commands drive Chrome through the DevTools protocol
([chromedp]); `CHROME` overrides the browser path.

## Credits

The kernel, the GL and Vulkan helpers, the web UI and the distro images are
from [pithings/unkernel], under the licenses its `THIRD-PARTY.md` lists. That
file, followed by the license of every npm package in the page's bundle
(React, wterm, wland, the Geist fonts), is staged as `licenses.md` next to
the page and linked from the desktop's About window.

## Link references

[unkernel]: https://unkernel.dev
[Wisp]: https://github.com/MercuryWorkshop/wisp-protocol
[chromedp]: https://github.com/chromedp/chromedp
[pithings/unkernel]: https://github.com/pithings/unkernel
