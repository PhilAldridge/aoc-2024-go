package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
	"github.com/PhilAldridge/aoc-2024-go/pkg/graphs"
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
	untangledMap := untangleMap(name)

	midRow := untangledMap[len(untangledMap)/2]

	return midRow[len(midRow)/2]
}

func part2(name string) string {
	untangledMap := untangleMap(name)

	x, y := coord2026(untangledMap)

	for i, row := range untangledMap {
		if i2 := slices.IndexFunc(row, func(a int) bool {
			return a <= 3
		}); i2 != -1 {
			fmt.Println(row[i2], i2, i)
		}
	}

	return fmt.Sprintf("%d,%d", x, y)
}

func coord2026(untangledMap [][]int) (x, y int) {
	for i, row := range untangledMap {
		for j, val := range row {
			if val == 2026 {
				return j, i
			}
		}
	}

	panic("not found 2026")
}

func untangleMap(name string) [][]int {
	graph := graphs.NewGraphMatrix[int]()

	for _, row := range files.ReadLines(name) {
		split := strings.Split(row, "-")
		val0 := ints.FromString(split[0])

		for _, val1 := range ints.FromDelimitedString(split[1], ",") {
			graph.AddEdge(val0, val1, 1)
		}
	}

	graphConnections := graph.VertexConnections()

	untangledMap := [][]int{}

	// Find corner (v with 2 cs). Write in row
	row := []int{}
	var prev int

	for v, c := range graphConnections {
		if len(c) == 2 {
			row = append(row, v, c[0])
			prev = c[0]

			break
		}
	}

	for {
		// Out of cs, find one with 3 cs, write in row
		end := false
		for _, c := range graphConnections[prev] {
			if (len(row) > 1 && row[len(row)-2] == c) || len(graphConnections[c]) == 4 {
				continue
			}

			row = append(row, c)
			prev = c
			if len(graphConnections[c]) == 2 {
				end = true
			}
			break
		}

		// if none, find one with 2cs, write in row and break
		if end {
			break
		}
	}

	// Use other c from original corner write in next row
	for {
		untangledMap = append(untangledMap, row)
		found := false
		for _, c := range graphConnections[row[0]] {
			if !slices.ContainsFunc(untangledMap, func(r []int) bool {
				return slices.Contains(r, c)
			}) {
				prev = c
				found = true
				break
			}
		}

		if !found {
			break
		}

		row = []int{prev}

		for {
			// Out of cs, find one with 3 cs, write in row
			found := false
			for _, c := range graphConnections[prev] {
				if !(len(row) > 1 && row[len(row)-2] == c) &&
					!slices.Contains(untangledMap[len(untangledMap)-1], c) &&
					slices.ContainsFunc(untangledMap[len(untangledMap)-1], func(a int) bool {
						return slices.Contains(graphConnections[c], a)
					}) {
					row = append(row, c)
					prev = c
					found = true
					break
				}
			}

			// if none, find one with 2cs, write in row and break
			if !found {
				break
			}
		}
	}

	return untangledMap
}
