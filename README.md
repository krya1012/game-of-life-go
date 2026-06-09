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

**Stage 3 — animated evolution** (current): provide only the grid size; the program prints 10 consecutive generations with headers:

```
> 6
Generation #1
Alive: 14
OO    
OOO OO
...
Generation #2
Alive: 12
...
```

Input: `N` — grid size (seed is random).  
Output: 10 generations, each preceded by `Generation #n` and `Alive: X`.

**Stage 2 — simulate generations**: provide grid size, seed, and number of generations:

```
> 4 4 0
O OO
OO O
O O 
OO  
```

Input: `N S M` — grid size, seed, and generations to simulate.  
Output: NxN grid after M evolution steps (M=0 prints the initial state).

**Stage 1 — initial state**: provide grid size and random seed:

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
