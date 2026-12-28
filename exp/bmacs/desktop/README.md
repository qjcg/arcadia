# bmacs-desktop

Desktop binary entry for `exp/bmacs/gui`: drains core
effects against the real file system and wires
`ui.app.run`, providing `ui.WindowHost` and `std.sys.Host`.
The shared frontend library (draw/message handling) lives
in `exp/bmacs/gui`; see its README for prerequisites and
keys.

This leaf package exists because Blood 0.0.26 refuses
Host provides and ungranted `ui.app` FFI in packages
other workspace members depend on: `bmacs-web` depends on
`bmacsui`, so the library carries neither. Nothing
depends on this package, so it stays a program root in
workspace checks.

## Usage

```sh
task build    # blood build bmacsdesktop.main -o bin/bmacs-gui
task run      # run the GUI editor
```
