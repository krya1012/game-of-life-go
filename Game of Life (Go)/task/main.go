package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	var n int
	fmt.Scan(&n)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	grid := make([][]bool, n)
	for i := range grid {
		grid[i] = make([]bool, n)
		for j := range grid[i] {
			grid[i][j] = r.Intn(2) == 1
		}
	}

	for gen := 1; gen <= 10; gen++ {
		alive := 0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if grid[i][j] {
					alive++
				}
			}
		}

		fmt.Printf("Generation #%d\n", gen)
		fmt.Printf("Alive: %d\n", alive)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if grid[i][j] {
					fmt.Print("O")
				} else {
					fmt.Print(" ")
				}
			}
			fmt.Println()
		}

		next := make([][]bool, n)
		for i := range next {
			next[i] = make([]bool, n)
		}
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				count := 0
				for di := -1; di <= 1; di++ {
					for dj := -1; dj <= 1; dj++ {
						if di == 0 && dj == 0 {
							continue
						}
						if grid[(i+di+n)%n][(j+dj+n)%n] {
							count++
						}
					}
				}
				next[i][j] = count == 3 || (grid[i][j] && count == 2)
			}
		}
		grid = next
	}
}
