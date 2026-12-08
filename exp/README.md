Warning: Packages here are experimental and unreliable. Some may one
day be promoted out of this directory, moved to another repo, or they
may be modified arbitrarily or even disappear altogether.

Caveat emptor.

Go commands in this directory follow the experiment-to-promotion lifecycle:
independent modules start here and enter `cmd/` only at v1.0.0. See
[`docs/agents/command-lifecycle.md`](../docs/agents/command-lifecycle.md).

[`under-the-bridge`](under-the-bridge/) is a browser roguelike set in
Saint-Lambert. It is a TypeScript web game with no module of its own; it
builds and tests with Go tools (esbuild, tsgo and goja) from the root module.
