# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [unreleased]

### Changed
- 333c6598 - Bump go deps

## [v0.10.2] - 2026-12-23

### Changed
- 92d6b46b - Update go deps
- 814ed5dd - fix readonly and declare -p expectations for mvdan/sh v3.15

### Fixed
- 04759ec0 - make task lint pass

## [v0.10.1] - 2026-11-27

### Fixed
- 1dffab23 - separate local link lint from external audits

## [v0.10.0] - 2026-11-27

### Added
- d26d43a8 - jump to the first or last history result

### Changed
- 7d8ca2b1 - Fix install task

### Fixed
- 871bd853 - use alt-shift for history result jumps
- be038b62 - seed history search from the current prompt
- a5296a75 - treat history query whitespace as term separators
- 6b7e83fc - keep history selection visible while highlighting matches

## [v0.9.0] - 2026-11-27

### Added
- 51b35703 - improve fuzzy history search keybindings

### Changed
- 6610a6f6 - Update deps

## [v0.8.0] - 2026-10-14

### Added
- cfd85f05 - REPL on the interp engine; hand-rolled expansion gone
- a96f2dd6 - run scripts and -c on the mvdan/sh interp engine
- c9d21d06 - desugar auger pipes into a reserved pipeline stage

### Changed
- 40224fb5 - describe terebra as a superset of bash
- 1ef505cd - builtin decision record - mvdan/sh builtins wholesale
- 02fe6752 - spike job control over interp exec handlers
- c661e2c0 - diff brace expansion against mvdan/sh
- 4f4e841f - Update deps
- 3e477efd - Bump deps
- 12b469e9 - Update deps
- a150be07 - Add bash comparison
- 1305b2c9 - Update deps

### Fixed
- f10b6ed1 - pass the terminal file to unredirected children
- a1e63705 - give foreground jobs the terminal's foreground pgroup
- e9a71698 - keep stdin pump ownership on the REPL loop
- 2d6ba97d - parse REPL dispatch arguments as shell words
- 3f9565d9 - resume the stdin pump before readline blocks

## [v0.7.2] - 2026-09-15

### Changed
- 2733f2b3 - Bump deps
- 348b5218 - keep task update from breaking the build

### Fixed
- 63e9dd55 - make Ctrl+r fuzzy search accept typed input

## [v0.7.1] - 2026-08-21

### Changed
- 8ecfd11d - Update deps
- 878b20c2 - Update deps

### Fixed
- 04236d66 - stop build test polluting the source tree with a script binary
- f2e26cbc - stop tab completion doubling the home path for ~

## [v0.7.0] - 2026-08-20

### Added
- 4616ac31 - complete tilde paths in the REPL
- 04cbef27 - add tilde expansion to the word expansion pipeline

### Changed
- d40073c0 - Simplify
- a8241b4d - Update .gitignore
- 8ed07c5b - make expansion quote-aware and add glob options
- 98e76518 - cut CRAP score via refactors and tests
- dc776d73 - add regression tests for the single-Enter REPL fix

### Fixed
- f66c4f24 - make tests race-clean for -race runs

## [v0.6.10] - 2026-08-19

### Changed
- 53b49e27 - Update deps

### Fixed
- 44a77a1f - stop requiring a second Enter after external commands

## [v0.6.9] - 2026-07-28

### Fixed
- 11777814 - create fresh readline config on each stdin pipe reset

## [v0.6.8] - 2026-07-28

### Fixed
- 72c01788 - reset stdin pipe before next readline call to avoid stale pipe reads

## [v0.6.7] - 2026-07-28

### Fixed
- cd76e9a8 - prevent data race in piped command execution

## [v0.6.6] - 2026-07-28

### Fixed
- eaa48464 - prevent terebra from hanging when running non-interactive commands

## [v0.6.5] - 2026-07-28

### Fixed
- 2bc4dbc3 - prevent interactive TUI tools from losing keystrokes in terebra

## [v0.6.4] - 2026-07-28

### Fixed
- f01b4291 - prevent interactive TUI tools from losing keystrokes in terebra

## [v0.6.3] - 2026-07-27

### Fixed
- e52ebcd8 - prevent |& from double-printing errors to stderr

## [v0.6.2] - 2026-07-27

### Fixed
- 0dabb4d6 - pipe pre-execution errors through |&

## [v0.6.1] - 2026-07-27

### Fixed
- 85a4460c - make |& actually pipe stderr to the next command

## [v0.6.0] - 2026-07-26

### Added
- ed4855fa - add exec builtin to replace shell process with an external command

### Changed
- d4208456 - Bump deps

## [v0.5.0] - 2026-07-19

### Added
- 08b2308d - add fuzzy search TUI with bubbletea v2; fix exit to cleanly propagate

### Fixed
- 444decd8 - make Ctrl+r immediately enter the TUI; fix setupStdinPipe syntax
- 71a1eb92 - make Ctrl+r immediately enter the TUI instead of waiting for Enter

## [v0.4.4] - 2026-07-19

### Fixed
- d3d8a459 - terebra build and multi-line script execution

## [v0.4.3] - 2026-07-19

### Fixed
- 3e13ca70 - also handle ^Z in fg builtin, not just in foreground commands
- f6e4f81e - make ^Z (SIGTSTP) stop foreground jobs instead of doing nothing

## [v0.4.2] - 2026-07-19

### Fixed
- 1d1168d4 - handle Ctrl+C in fg via signal forwarding, no terminal manipulation

## [v0.4.1] - 2026-07-19

### Fixed
- 23efe68a - enable Ctrl+C and Ctrl+Z in fg'd background jobs

## [v0.4.0] - 2026-07-19

### Added
- a140ff69 - implement temporary env vars for one command via `FOO=bar cmd`
- 36257d73 - implement here-string via `<<<`
- 447fc11b - implement &>, &>>, and |&
- 6c9fef5e - add per-builtin help via `help <builtin>`
- 445ba72f - allow array access without curly braces
- 2016f826 - implement cd - (toggle to previous directory)

### Changed
- 45ce93e1 - remove cue.txtar — tests an external binary, not terebra behavior
- 18cfedff - add comprehensive testscript coverage for shell features
- 11085af9 - fix brittle assertions in basic and builtin tests
- a38d54b4 - fix brittle testscript assertions
- f5504b73 - move cmd/terebra/* to project root, remove cmd/terebra subdir
- 5d1bdb95 - use debug.ReadBuildInfo() for version instead of hardcoded constant
- 2436ab2b - add globstar ** recursive glob tests
- 7d81dc01 - remove declare builtin (redundant with auto-promotion)
- 89b51c95 - update README and help to reflect current implementation
- b0b0f615 - update testscript plan with 15 test categories
- d36bd607 - add 15 testscript test suites covering all shell features
- 4d5b3098 - add testscript test harness and basic test suite

### Fixed
- 762b8dc4 - correct cursor position in prompts with ANSI escape codes
- eab8d074 - allow encoder-only auger pipelines and fix parser early return
- ea86167e - filename completion with ./ prefix no longer duplicates the prefix
- ac507f3e - heredoc interactive mode - trailing newline and empty content detection
- b29fcae4 - heredocs now work in interactive REPL sessions
- 572091a4 - remove declare from help text (missed in earlier removal)

## [v0.3.0] - 2026-07-19

### Added
- 4a2b3554 - auto-promote arrays to associative on non-numeric key
- 9e131a99 - add associative array (dictionary) support

## [v0.2.0] - 2026-07-19

### Added
- 19b6f9cc - add debug mode, PS1 expansion, $(cmd), fuzzy search, rc file
- 7bd51f8e - add alias, cue, history, readonly; remove ls; plugin extensions
- fa5a512b - add globbing, command chaining, and heredoc support

### Changed
- fa150990 - update Taskfile and add implementation plan docs
- f5915ee4 - Bump deps

## [v0.1.0] - 2026-07-18

### Added
- 6ed9977b - Add terebra

### Changed
- a49480db - Add missing final newline
