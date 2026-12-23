# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [v0.1.0] - 2026-12-23

### Added
- 1d2380f - add task bump to follow upstream releases
- 5f604fd - add a Stable commands section for cmd/ on the landing page (#30)
- 63466fd - publish the Unkernel Dojo and Under the Bridge on GitHub Pages (#28)
- 4dcb9b7 - add the terebra, quartet and emacs katas
- 7387997 - add the shell page with the kata menu
- 2bace70 - add the shared server and Wisp proxy

### Changed
- 92d6b46 - Update go deps
- 52c6929 - describe the desktop, Pages limits and upgrades
- 5e93d0f - run unkernel's full desktop from a pinned release
- 915d9a1 - port the server and scripts from Node to Go
- 6862d46 - add Node and headless browser checks, README and Taskfile
- 3b97090 - add staging and guest image scripts

### Fixed
- 04759ec - make task lint pass
- b3f39cc - verify Alpine packages the way apk does
- fce49ca - stop the Wisp proxy from being an open relay
