package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var n, s int
	fmt.Scan(&n, &s)

	r := rand.New(rand.NewSource(int64(s)))

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if r.Intn(2) == 1 {
				fmt.Print("O")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
