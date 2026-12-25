# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [unreleased]

### Changed
- 1ac13592 - Update go deps
- 333c6598 - Bump go deps

## [v0.1.5] - 2026-12-23

### Changed
- 92d6b46b - Update go deps

### Fixed
- 04759ec0 - make task lint pass

## [v0.1.4] - 2026-11-27

### Changed
- d1b98b35 - Bump go deps
- 6610a6f6 - Update deps
- 4f4e841f - Update deps
- e0df6f5f - Bump deps
- 3e477efd - Bump deps
- 1305b2c9 - Update deps
- 348b5218 - keep task update from breaking the build
- 878b20c2 - Update deps
- 53b49e27 - Update deps
- d4208456 - Bump deps
- 51f343c6 - Bump go deps
- 453a8cfc - Update go deps
- dafb1370 - Update deps
- 79771f93 - Update all changelogs
- ae73b3c2 - Update all the changelogs
- c48959a8 - Update all changelogs
- 6731ec0a - Update all changelogs
- 7cb48abd - Add changelogs for all modules via `sv changelog -aw`
- 49cce786 - Update deps
- a8cd3eec - Update go deps

### Fixed
- 1dffab23 - separate local link lint from external audits

## [v0.1.3] - 2026-06-15

### Changed
- 7cae5fa3 - Update go deps
- 54dd9f3e - Update go deps

### Fixed
- 95e301f0 - Use correct import path

## [v0.1.2] - 2026-05-24

### Changed
- 991531a9 - Bump go deps & run `go fix`

## [v0.1.1] - 2026-05-24

### Changed
- 51d22a3a - Bump go deps

## [v0.1.0] - 2026-04-06

### Added
- ab55e46b - set gradient-dark as the default theme
- 058bf58e - implement distinct h2 gradients for Keynote themes
- 36e2aaac - expand gradient themes for high-fidelity Keynote look
- c7a8d08a - harmonize h1/h2 gradients for Keynote themes
- a7b6cb6d - refine gradient theme palettes and directions
- 768be494 - implement Keynote-style gradient themes
- ef8e1aa4 - center current theme in palette on open
- 8eb5605a - apply thematic accents and dynamic backgrounds
- b8e4766e - enhance pause mode timer and UI visibility
- 60ffbe80 - overhaul pause mode and command palettes
- b69decaf - refactor font themes to use CSS as source of truth
- 60d51759 - implement orderless-style search with comprehensive tests
- 3cc7548d - Implement comprehensive search palette fixes and enhancements
- 073f0989 - add feature overview example
- 1e899c1b - final refinements and formatting fixes
- 129d2db3 - finalize implementation with formatting fixes
- 83f7434b - implement CLI and core features
- 74f3f950 - initialize project with documentation and tools

### Changed
- 844a2f69 - Rename x/ directory to exp/
- 066a5fb5 - Bump go version to 1.26.0
- 46748969 - align slidesdeck and sv testing with AGENTS.md guidance
- 80f8cd20 - expand overview examples and add keyboard styling
- 56a7ff26 - Tweak build task
- 5c75d8be - Move css-split-themes to its own step
- 34b9c1a1 - improve help screen formatting
- b6d48b33 - Add install task
- 0932b4a0 - update build config and dependencies
- cef3cdff - add comprehensive unit and integration tests
- c4d0da8c - remove tailwindcss binary from repo

### Fixed
- 59f3cbee - update integration tests for first slide title logic
- 226968e3 - remove unknown @property rule from vendor CSS
- e91610f7 - resolve heading layout issues in Markdown
- b2a29d8c - update gradient-dark h2 color palette
- fe98e396 - correct heading level mapping for Org-mode
- 86120500 - intensify h2 color transitions in gradient themes
- 3d83d747 - ensure full gradient gamut is visible on headings
- 6126f00c - restore heading sizes for gradient themes
- 899ef5a5 - resolve black screen bug and empty leading slides
- 0ee1c3a5 - make slide splitting block-aware and fix org-mode warnings
