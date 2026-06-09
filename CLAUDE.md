# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a [Hyperskill](https://hyperskill.org/projects/281) course project implementing Conway's Game of Life in Go. It consists of three progressive stages, each building on the last.

## Commands

```bash
# Run the program
go run "Game of Life (Go)/task/main.go"

# Build the program
go build "Game of Life (Go)/task/main.go"

# Run Hyperskill tests (requires Java/Gradle)
./gradlew test
```

## Stage Specifications

All Go code lives in `Game of Life (Go)/task/main.go`. The three stages are defined in their respective `task.html` files.

**Stage 1 – "Let there be light"**: Read `N S` from stdin. Use `S` as seed for `math/rand` (set once). Generate an NxN grid where each cell is alive (`O`) or dead (` `) using `rand.Intn(2)`. Print the grid.

**Stage 2 – "Generations"**: Read `N S M` from stdin. Generate the initial NxN grid with seed `S`, then simulate `M` generations forward using Game of Life rules. Print the resulting grid.

**Stage 3 – "Life goes by"**: Read only `N` from stdin (no seed — use random). Print at least 10 generations sequentially without clearing the console. Each generation block must start with `Generation #<n>` and `Alive: <count>` header lines.

## Game of Life Rules

- The universe is **toroidal** (periodic borders): edge cells wrap around, so every cell always has exactly 8 neighbors.
- A live cell survives if it has **2 or 3** live neighbors; otherwise it dies.
- A dead cell is reborn if it has **exactly 3** live neighbors.
- Use two separate 2D arrays (current + next generation) to avoid updating cells in place.

## Test Framework

Tests are Java-based (`GameOfLifeTest.java`) and use the Hyperskill `hs-test` library. They launch the Go program as a subprocess, feed it stdin, and compare stdout. The test runner is Gradle; Java toolchain management is handled automatically by the build script.