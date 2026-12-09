# site

The landing page for Arcadia's GitHub Pages site, and the build that puts the
whole site together. The live site is at `https://qjcg.github.io/arcadia/`.

| Path                | What it is                            |
| ------------------- | ------------------------------------- |
| `/`                 | Landing page, cards per `exp/`, `cmd/` |
| `/under-the-bridge` | The Saint-Lambert roguelike           |
| `/unkernel-dojo`    | The dojo's static export              |

## Build

From the repository root:

```sh
go tool task -t site/Taskfile.yaml build
```

The result is `_site/`, which is gitignored. Needs Go and the dojo's own
requirements (erofs-utils with zstd; see the [dojo README][dojo]). There is no
Node or npm step; only code that runs in the browser is JavaScript or
TypeScript. The task:

1. `build:game`: type-checks Under the Bridge with tsgo and bundles it with
   esbuild's Go API (`exp/under-the-bridge/scripts/bundle`).
2. `build:dojo`: `stage` and `export` in `exp/unkernel-dojo` (Go programs).
3. `assemble`: renders the landing page, copies the painting from
   `.assets/`, and copies both builds into `_site/`.

Cards for each `exp/` and `cmd/` folder are generated at assemble time by
`scripts/render-cards` (a Go program), from the folder's README (or a package
comment when there is no README). Under the Bridge and the Unkernel Dojo keep
their hand-authored cards and link to the live pages; every other card links
to the folder on GitHub. The `cmd/` folders are the repo's stable commands, so
they get their own "Stable commands" section after the experiments.

To look at the landing page alone, without building the game or the dojo:

```sh
go tool task -t site/Taskfile.yaml landing
go run ./exp/servant -p 8000 _site
```

The painting and the generated cards only appear in the assembled site.
Serving `site/` directly shows the two playable cards and hides the empty
lab section.

## Deploy

[`.github/workflows/pages.yml`][workflow] runs the build and publishes
`_site/` with the official Pages actions. It deploys on pushes to `main` that
touch this directory, the game, the dojo, or the Go tools the dojo ships, and
on manual runs from `main`. Pull requests get the build without the deploy.

One-time setup: in the repository settings, under Pages, set Source to
GitHub Actions.

## Notes

- The game build and the dojo export both use relative URLs, so both work
  under `/arcadia/`.
- The dojo needs cross-origin isolation, which Pages cannot send as headers;
  its export installs a service worker instead. Details are in the
  [dojo README][dojo].
- The landing page has no scripts and loads nothing from other sites.
- Backdrop: Thomas Cole, *The Dream of Arcadia* (1838), public domain.

## Link references

[dojo]: ../exp/unkernel-dojo/README.md#static-export-and-github-pages
[workflow]: ../.github/workflows/pages.yml
