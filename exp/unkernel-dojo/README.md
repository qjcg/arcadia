# unkernel-dojo

One page that boots [unkernel] (a Linux kernel compiled to WebAssembly) into
an aarch64 Alpine guest in the browser, with arcadia's Go tools on `PATH`. A
menu at the top picks the kata to boot. Each kata is one step of the build-up:

| Kata         | Tools on `PATH`                      | Terminal | Network |
| ------------ | ------------------------------------ | -------- | ------- |
| `01-terebra` | terebra                              | xterm.js | off     |
| `02-quartet` | terebra, pavona, fractalis, elbereth | ghostty  | Wisp    |
| `03-emacs`   | `02-quartet`'s, plus Emacs           | ghostty  | Wisp    |

- `01-terebra`: terebra mounted at `/usr/local/bin`, no guest network.
- `02-quartet`: adds pavona, fractalis (terminal build) and elbereth, guest
  TCP through the Wisp proxy at `/wisp/`, and the [ghostty-web] terminal
  (libghostty-vt in WASM, self-hosted).
- `03-emacs`: `02-quartet` plus Alpine `emacs-nox` 30.2 baked into the guest
  image, and Alt sent as an ESC prefix so `M-x` works.

## Run

Needs Go, and erofs-utils with zstd (`mkfs.erofs`, `fsck.erofs`) for katas
with extra guest packages. There is no Node or npm step: the tooling is Go,
and only the page code in `web/` and `scripts/coi.js` is JavaScript. The
browser needs JSPI (current Chrome, Edge or Firefox).

```sh
go run ./scripts/stage     # or: go run ./scripts/stage 01-terebra
go run ./server            # http://127.0.0.1:8741/
```

The page opens the newest kata. Pick another from the **kata** menu: the
page reloads with `?kata=<name>`, so a choice is shareable and survives a
refresh. `go run ./server 01` (or `01-terebra`, or `terebra`) only changes
which kata opens when the URL has no `?kata=`. `PORT` and `HOST` set the
listen address (default `127.0.0.1:8741`).

## Layout

```text
unkernel-dojo/
  index.html         the shell page with the kata menu
  server/            go run ./server: every kata; headers, Range, Wisp proxy
  web/               shared page code: boot.mjs, terminal.mjs, app.css
  scripts/           Go commands for staging, checks and the static export,
                     and coi.js, the export's service worker
  internal/          Go packages they share: dojo (katas, server, fetching),
                     wisp (the proxy), headless (Chrome through chromedp)
  katas/
    01-terebra/      kata.json + about.html
    02-quartet/
    03-emacs/
  staging/           build output, gitignored
  dist/              static export, gitignored
```

A kata is a folder with a `kata.json` and an optional `about.html` (the
blurb in the page header). `kata.json` fields:

| Field            | Meaning                                              |
| ---------------- | ---------------------------------------------------- |
| `tools`          | Go tools mounted at `/usr/local/bin`                 |
| `terminal`       | `xterm` or `ghostty`                                 |
| `altSendsEscape` | ghostty only: send Alt+key as ESC, key               |
| `network`        | guest TCP through `/wisp/`                           |
| `guestPackages`  | Alpine packages baked into the kata's guest image    |
| `guestPrune`     | globs dropped from those packages                    |
| `checks`         | commands run in the guest, with expected output      |
| `memoryMiB`      | guest memory                                         |
| `try`            | commands shown in the page footer                    |

The tool list in `internal/dojo/dojo.go` maps names to package paths in this
repo. A new kata is a new folder; the menu reads `/katas.json`, which the
server builds from the `kata.json` files.

## Scripts

Each is a Go program; run it from this folder with `go run ./scripts/<name>`
(or from the repository root with `go run ./exp/unkernel-dojo/scripts/<name>`).

- `stage [-force] [kata ...]`: fills `staging/`.
  - Downloads unkernel's browser runtime, xterm.js and ghostty-web as their
    pinned npm registry tarballs (versions and sha512 integrity are in
    `internal/dojo/fetch.go`), checks them, and copies out the files the page
    loads, with their licenses. No Node or npm runs; downloads are cached in
    `~/.cache/unkernel/npm/`.
  - Cross-compiles each tool from this checkout with
    `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath
    -ldflags='-s -w'`.
  - Fetches unkernel's stock Alpine image from the matching unkernel release
    (checked against its `distros.json` size and SHA-256, cached in
    `~/.cache/unkernel/v<version>/`, as unkernel's own `fetchDistro` does),
    and runs `build-image` for katas with `guestPackages`. That image is
    rebuilt only when its package list changes, or with `-force`.
- `build-image` (run it from the repository root with
  `go run ./exp/unkernel-dojo/scripts/build-image`): extracts the stock erofs
  image, resolves the packages' dependencies from the matching Alpine
  release's aarch64 APKINDEX, unpacks them on top, and repacks with
  unkernel's `KWDISTRO` header. `MKFS_EROFS`, `FSCK_EROFS` and
  `ALPINE_MIRROR` override the tools and the mirror. The Emacs image is about
  32 MiB against 4 MiB stock. The page prefetches 8 MiB and reads the rest on
  demand.
- `verify [-shots DIR] [kata ...]`: serves the dojo in-process, boots each
  kata in its own headless Chrome tab, and, through the page's unkernel VM,
  checks `command -v` and a version command for every tool, the kata's
  `checks`, and a `wget https://example.com/` through the proxy (or that it
  fails, with networking off). `NET_URL` overrides the URL. With `-shots`, it
  types the kata's first `try` hint into the terminal and saves a screenshot.
- `verify-browser [-shots DIR]`: serves the dojo, opens the page in headless
  Chrome, switches to each kata through the menu, and checks that the page is
  cross-origin isolated, the guest reaches ready, and the tools are on `PATH`.
- `export [-out DIR]`: writes the staged dojo as plain files into `dist/`
  (see [Static export](#static-export)).
- `coi.js`: the service worker the export uses for cross-origin isolation.

Both verify commands drive Chrome through the DevTools protocol
([chromedp]); `CHROME` overrides the browser path. The [Wisp] v1 proxy behind
`/wisp/` is `internal/wisp`.

The same steps are in `Taskfile.yaml` (`task stage`, `task start`,
`task verify`, `task verify:browser`, `task export`).

## Hosting

`go run ./server` sends `Cross-Origin-Opener-Policy: same-origin`,
`Cross-Origin-Embedder-Policy: require-corp` and
`Cross-Origin-Resource-Policy: same-origin` on every response, and files
answer HTTP Range. Browsers cannot open TCP sockets, so guest networking
needs the Wisp proxy running next to the page.

### Static export

`task export` (after `task stage`) writes the same layout as plain files into
`dist/`, for a host that only serves files, such as GitHub Pages. Every URL in
the page is relative, so the folder can be served from any subpath. Two things
a file host cannot do are worked around:

- Headers: `coi.js` is installed as a service worker that adds the three
  isolation headers, and the page reloads once on the first visit. It needs
  HTTPS or `localhost`.
- Wisp: katas that want networking are exported with it off, and the page
  header says so. The `wget` hints are dropped.

The static page opens `01-terebra`, the lightest kata, when the URL has no
`?kata=`. The repository's Pages workflow
([`pages.yml`](../../.github/workflows/pages.yml)) builds and publishes this
export next to Under the Bridge; see the [site README](../../site/README.md).

## Credits

The kernel and Alpine image are from [pithings/unkernel] (`MIT AND
GPL-2.0-only`). The terminals are xterm.js and ghostty-web (MIT). Their
notices are staged into `staging/licenses/` and served at `/licenses/`.

## Link references

[unkernel]: https://unkernel.dev
[ghostty-web]: https://github.com/coder/ghostty-web
[Wisp]: https://github.com/MercuryWorkshop/wisp-protocol
[chromedp]: https://github.com/chromedp/chromedp
[pithings/unkernel]: https://github.com/pithings/unkernel
