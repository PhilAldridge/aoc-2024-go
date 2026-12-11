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

type result struct {
	id, count int
}

func part1(name string) int {
	counts := getCounts(name)

	slices.SortFunc(counts, func(a, b result) int {
		return b.count - a.count
	})

	return counts[0].id * counts[1].id * counts[2].id
}

func part2(name string) int {
	counts := getCounts(name)

	slices.SortFunc(counts, func(a, b result) int {
		return a.count - b.count
	})

	return counts[0].id * counts[1].id * counts[2].id
}

func getCounts(name string) []result {
	lines := files.ReadLines(name)
	counts := []result{}

	for _, row := range lines {
		val := ints.FromString(row)

		if i := slices.IndexFunc(counts, func(r result) bool {
			return r.id == val
		}); i != -1 {
			counts[i].count++
		} else {
			counts = append(counts, result{id: val, count: 1})
		}
	}

	return counts
}
