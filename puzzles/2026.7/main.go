package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/bools"
	"github.com/PhilAldridge/aoc-2024-go/pkg/coords"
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

func part1(name string) string {
	positionMap, functions := parseInput(name)

	for {
		if answer, ok := positionMap["SHOVEL"]; ok {
			return fmt.Sprintf("%d,%d", answer.I, answer.J)
		}

		for i := len(functions) - 1; i >= 0; i-- {
			if functions[i](positionMap) {
				functions = append(functions[:i], functions[i+1:]...)
			}
		}
	}
}

func part2(name string) string {
	positionMap, functions := parseInput(name)

	for {
		if answer, ok := positionMap["X"]; ok {
			return fmt.Sprintf("%d,%d", answer.I, answer.J)
		}

		for i := len(functions) - 1; i >= 0; i-- {
			if functions[i](positionMap) {
				functions = append(functions[:i], functions[i+1:]...)
			}
		}

		fmt.Println(len(functions))
	}
}

func parseInput(name string) (map[string]coords.Coord, []func(map[string]coords.Coord) bool) {
	positionMap := make(map[string]coords.Coord)
	functions := []func(map[string]coords.Coord) bool{}

	rows := files.ReadLines(name)

	for _, row := range rows {
		split := strings.Fields(row)

		switch split[2] {
		case "at":
			vals := ints.FromDelimitedString(split[3], ",")
			positionMap[split[0]] = coords.NewCoord(vals[0], vals[1])
		case "between":
			functions = append(functions, func(m map[string]coords.Coord) bool {
				val0, ok0 := m[split[0]]
				val1, ok1 := m[split[3]]
				val2, ok2 := m[split[5]]

				if bools.CountTrues(ok0, ok1, ok2) != 2 {
					return false
				}

				if ok0 {
					if ok1 {
						m[split[5]] = val0.Add(val0.Subtract(val1))
					} else {
						m[split[3]] = val0.Add(val0.Subtract(val2))
					}
				} else {
					m[split[0]] = coords.MidPoint(val1, val2)
				}

				return true
			})
		default:
			functions = append(functions, func(m map[string]coords.Coord) bool {
				val0, ok0 := m[split[0]]
				val1, ok1 := m[split[4]]

				if bools.CountTrues(ok0, ok1) != 1 {
					return false
				}

				vals := ints.FromDelimitedString(split[2], ",")
				vector := coords.NewCoord(vals[0], vals[1])

				if ok0 {
					m[split[4]] = val0.Subtract(vector)
				} else {
					m[split[0]] = val1.Add(vector)
				}

				return true
			})
		}

	}

	return positionMap, functions
}
