package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var n, s, m int
	fmt.Scan(&n, &s, &m)

	r := rand.New(rand.NewSource(int64(s)))

	grid := make([][]bool, n)
	for i := range grid {
		grid[i] = make([]bool, n)
		for j := range grid[i] {
			grid[i][j] = r.Intn(2) == 1
		}
	}

	for gen := 0; gen < m; gen++ {
		next := make([][]bool, n)
		for i := range next {
			next[i] = make([]bool, n)
		}
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				alive := 0
				for di := -1; di <= 1; di++ {
					for dj := -1; dj <= 1; dj++ {
						if di == 0 && dj == 0 {
							continue
						}
						if grid[(i+di+n)%n][(j+dj+n)%n] {
							alive++
						}
					}
				}
				next[i][j] = alive == 3 || (grid[i][j] && alive == 2)
			}
		}
		grid = next
	}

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
}
