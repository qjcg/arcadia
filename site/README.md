# site

The landing page for Arcadia's GitHub Pages site, and the build that puts the
whole site together. The live site is at `https://qjcg.github.io/arcadia/`.

| Path                | What it is                            |
| ------------------- | ------------------------------------- |
| `/`                 | This directory's `index.html` and CSS |
| `/under-the-bridge` | The Saint-Lambert roguelike (Vite)    |
| `/unkernel-dojo`    | The dojo's static export              |

## Build

From the repository root:

```sh
go tool task -t site/Taskfile.yaml build
```

The result is `_site/`, which is gitignored. Needs Go, Node 24.22 or newer, and
the dojo's own requirements (Python 3 and erofs-utils with zstd; see the
[dojo README][dojo]). The task:

1. `build:game`: `npm ci` and `npm run build` in `exp/under-the-bridge`.
2. `build:dojo`: `npm ci`, `stage` and `export` in `exp/unkernel-dojo`.
3. `assemble`: copies the landing page, the painting from `.assets/`, and
   both builds into `_site/`.

To look at the page alone, serve this directory (it needs no build), for
example with `python3 -m http.server -d site`. The painting only appears in
the assembled site.

## Deploy

[`.github/workflows/pages.yml`][workflow] runs the build and publishes
`_site/` with the official Pages actions. It deploys on pushes to `main` that
touch this directory, the game, the dojo, or the Go tools the dojo ships, and
on manual runs from `main`. Pull requests get the build without the deploy.

One-time setup: in the repository settings, under Pages, set Source to
GitHub Actions.

## Notes

- The game uses a relative Vite `base`, and the dojo export uses relative
  URLs, so both work under `/arcadia/`.
- The dojo needs cross-origin isolation, which Pages cannot send as headers;
  its export installs a service worker instead. Details are in the
  [dojo README][dojo].
- The landing page has no scripts and loads nothing from other sites.
- Backdrop: Thomas Cole, *The Dream of Arcadia* (1838), public domain.

## Link references

[dojo]: ../exp/unkernel-dojo/README.md#static-export
[workflow]: ../.github/workflows/pages.yml
