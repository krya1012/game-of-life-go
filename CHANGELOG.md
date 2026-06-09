# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.3.0] - 2026-06-09

### Added

- Stage 3: autonomous evolution — reads only grid size, prints 10 generations with `Generation #n` and `Alive: X` headers
- Time-based random seed (no seed in input)

## [0.2.0] - 2026-06-09

### Added

- Stage 2: simulate M generations of Game of Life rules from a seeded initial state
- Toroidal neighbor counting with modular arithmetic for border cells
- Input format extended to `N S M`

## [0.1.0] - 2026-06-09

### Added

- Stage 1: random initial universe generation from size `N` and seed `S`
- Toroidal NxN grid with cells displayed as `O` (alive) or ` ` (dead)
- Whitelist `.gitignore` tracking only Go source files and docs
