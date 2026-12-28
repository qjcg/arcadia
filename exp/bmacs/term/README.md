# bmacs-term

Terminal binary entry for `exp/bmacs`: wires the host
layers (`std.sys.Host`, terminal `HostSys`) and calls
`bmacs.run_main`. The editor core and terminal frontend
body live in `exp/bmacs`; see its README for keys and
usage.

This leaf package exists because Blood 0.0.26 refuses
`std.sys.Host` provides in a `main` whose package another
workspace member lists in `deps` (the GUI and web
frontends depend on `bmacs`). Nothing depends on this
package, so it stays a program root in workspace checks.

## Usage

```sh
task build    # blood build bmacsterm.main -o bin/bmacs
task run      # run the terminal editor
task print    # print first buffer (--print) and exit
```
