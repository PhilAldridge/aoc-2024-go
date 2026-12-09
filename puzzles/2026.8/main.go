package main

import (
	"fmt"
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

func part1(name string) string {
	seed, start, length := parse(name)

	return generate(seed, start, length)
}

const startOffset = 100000000000000

func part2(name string) string {
	seed, start, length := parse(name)

	return generate(seed, start+startOffset, length)
}

func parse(name string) (seed string, start int, length int) {
	lines := files.ReadLines(name)

	seed = lines[0][6:]
	start = ints.FromStringIgnoreText(lines[1])
	length = ints.FromStringIgnoreText(lines[2])

	return seed, start, length
}

func findFromStep(seed string, i int) byte {
	if i < len(seed) {
		return seed[i]
	}

	delta := i - len(seed) + 1

	prev := step(delta) - 1
	stepI := delta - (prev*prev+prev)/2 - 1
	next := prev*2 - stepI
	return findFromStep(seed, next)
}

func generate(seed string, start, length int) string {
	pass := make([]byte, length)

	for i := range length {
		pass[i] = findFromStep(seed, start+i-1)
	}

	return string(pass)
}

func step(delta int) int {
	x := 1
	for x*x+x < delta*2 {
		x++
	}
	return x
}
