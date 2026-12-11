package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
	"github.com/PhilAldridge/aoc-2024-go/pkg/ints"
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
	distance := 0
	modDist := 0

	for _, char := range files.Read(name) {
		modVal := getModularVal(char)

		if modDist == modVal {
			distance += 6
		} else {
			distance += ints.Mod(modVal-modDist, 6)
			modDist = modVal
		}
	}

	return distance
}

func part2(name string) int {
	inputModVals := []int{}
	distance := 0
	modDist := 0

	for _, char := range files.Read(name) {
		inputModVals = append(inputModVals, getModularVal(char))
	}

	slices.SortFunc(inputModVals, func(a, b int) int {
		if a == 0 {
			return -1
		}

		if b == 0 {
			return 1
		}

		return b - a
	})

	for _, val := range inputModVals {
		if val == modDist {
			distance += 6
			continue
		}

		distance += ints.Mod(val-modDist, 6)
		modDist = val
	}

	return distance
}

func getModularVal(b rune) int {
	switch b {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic("unexpected char")
	}
}
