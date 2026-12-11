package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
	"github.com/PhilAldridge/aoc-2024-go/pkg/ints"
)

func main() {
	start := time.Now()
	fmt.Println("Part 1 answer: ", part1("input"))
	split := time.Now()
	fmt.Println("Part 2 answer: ", part2("input"))

	fmt.Println()
	fmt.Println("Part 1: ", split.Sub(start))
	fmt.Println("Part 2: ", time.Since(split))
}

func part1(name string) int {
	acc := 2026
	instructions := parse(name)

	return instructions.applyAll(acc)
}

func part2(name string) (total int) {
	currentIntervals := intervals{{2026, 2026}}
	instructions := parse(name)
	for i := len(instructions) - 1; i >= 0; i-- {
		currentIntervals = instructions[i].stepBack(currentIntervals)
	}

	return currentIntervals.len()
}

func parse(name string) (ins instructions) {
	for _, line := range files.ReadLines(name) {
		ins = append(ins, parseLine(line))
	}

	return ins
}

func parseLine(line string) (in instruction) {
	fields := strings.Fields(line)

	if len(fields) > 5 {
		val := ints.FromString(fields[len(fields)-1])

		in.cond = &condition{
			val: val,
			op:  fields[len(fields)-2],
		}
	}

	if fields[2] != "acc" {
		in.subtract = true
		in.val = ints.FromString(fields[2])
	} else {
		in.val = ints.FromString(fields[4])
	}

	return in
}
