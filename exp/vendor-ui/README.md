# vendor-ui

Vendored copies of Blood's `pkg/ui` family at the v0.0.23
tag: `ui` (with `app/` moved out to `app/`), `ui.web`,
`ui.tokens`, `ui.authority`, `ui.doc`, `ui.handoff`,
`ui.render_plan`, plus `terminal` and `ansi` (pulled in
so every edge resolves to one consistent source).
Manifests are adjusted for this workspace: batch paths
are workspace-root-relative, tests/examples are trimmed,
and inter-package deps are bare (workspace members) or
`.Blood` (`abi` only).

One functional patch vs. the tag: `ui/linux/ui_linux.h`
emits asm-free `.blood.deplibs` data-section records
instead of the stock `__asm__` SHT_LLVM_DEPENDENT_LIBRARIES
emission. Blood 0.0.23 compiles external C with
`-fno-gnu-inline-asm`, which rejects the stock form;
upstream dev already carries this fix. (`bmacs-gui`
declares the Linux libs explicitly in its own `Ffi`,
because the 0.0.23 linker does not read `.blood.deplibs`
data sections.)

Remove this directory when a Blood release containing
the upstream fix ships: bump the workspace toolchain
pin, re-run `blood pkg lock`, restore `.Blood` deps in
`exp/bmacs-gui` / `exp/bmacs-web`, retest all members.
