package main

import (
	"fmt"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
)

func main() {
	start := time.Now()
	fmt.Println("Part 1 answer: ", part1("input.txt"))
	split := time.Now()
	fmt.Println("Part 2 answer: ", part2("input.txt"))

	fmt.Println()
	fmt.Println("Part 1: ", split.Sub(start))
	fmt.Println("Part 2: ", time.Since(split))
}

func part1(name string) int {
	total := 0
	grid := files.ReadLines(name)

	for i, row := range grid {
		for j, char := range row {
			if char == '#' {
				for k := 1; j+k < len(row) && i+k < len(grid); k++ {
					if grid[i][j+k] == '#' && grid[i+k][j] == '#' && grid[i+k][j+k] == '#' {
						total++
					}
				}
			}
		}
	}
	return total
}

func part2(name string) int {
	total := 0
	grid := files.ReadLines(name)

	for i, row := range grid {
		for j, char := range row {
			if char == '#' {
				for i2 := 0; i+i2 < len(grid) && j >= i2; i2++ {
					for k := 1; j+k < len(row) && i+i2+k < len(grid); k++ {
						if grid[i+i2][j+k] == '#' && grid[i+k][j-i2] == '#' && grid[i+i2+k][j+k-i2] == '#' {
							total++
						}
					}
				}

			}
		}
	}
	return total
}
