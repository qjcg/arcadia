# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [unreleased]

### Changed
- 8bdad2ee - bump unkernel to v0.3.0-261211-8c60aa6
- 1ac13592 - Update go deps
- fbb8729e - parallel tool builds, zstd level 7
- 333c6598 - Bump go deps

## [v0.1.0] - 2026-12-23

### Added
- 1d2380f4 - add task bump to follow upstream releases
- 5f604fde - add a Stable commands section for cmd/ on the landing page (#30)
- 63466fd3 - publish the Unkernel Dojo and Under the Bridge on GitHub Pages (#28)
- 4dcb9b77 - add the terebra, quartet and emacs katas
- 73879979 - add the shell page with the kata menu
- 2bace70c - add the shared server and Wisp proxy

### Changed
- 92d6b46b - Update go deps
- 52c69294 - describe the desktop, Pages limits and upgrades
- 5e93d0f3 - run unkernel's full desktop from a pinned release
- 915d9a11 - port the server and scripts from Node to Go
- 6862d467 - add Node and headless browser checks, README and Taskfile
- 3b97090a - add staging and guest image scripts

### Fixed
- 04759ec0 - make task lint pass
- b3f39cc6 - verify Alpine packages the way apk does
- fce49ca6 - stop the Wisp proxy from being an open relay
