# Game of Life (Go)

Conway's Game of Life implemented in Go, built as part of the [Hyperskill project #281](https://hyperskill.org/projects/281).

## Rules

- The universe is a toroidal NxN grid (borders wrap around).
- A live cell survives with **2 or 3** live neighbors; otherwise it dies.
- A dead cell is reborn with **exactly 3** live neighbors.
- Cells are displayed as `O` (alive) or ` ` (dead).

## Usage

```bash
go run "Game of Life (Go)/task/main.go"
```

**Stage 1 — initial state** (current): provide grid size and random seed:

```
> 4 4
O OO
OO O
O O 
OO  
```

Input: `N S` — grid size and seed.  
Output: NxN grid of the randomized first generation.

## Running tests

Tests use the Hyperskill Java test framework and require a JDK:

```bash
./gradlew test
```
