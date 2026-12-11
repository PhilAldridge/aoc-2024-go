package main

import (
	"fmt"
	"strings"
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

	for _, barcode := range files.ReadLines(name) {
		total += getMinInstructions(barcode)
	}
	return total
}

func part2(name string) int {
	input := files.Read(name)

	input = strings.ReplaceAll(input, "\n", "")

	return getMinInstructions(input)
}

func getMinInstructions(barcode string) int {
	minInstructions := 1

	for minInstructions < len(barcode) {
		if isPossibleInstructionLength(barcode, minInstructions) {
			return minInstructions
		}

		minInstructions++
	}

	return len(barcode)
}

func isPossibleInstructionLength(barcode string, instructionLength int) bool {
	for i := 0; i < instructionLength; i++ {
		char := barcode[i]

		j := i + instructionLength
		for j < len(barcode) {
			charNext := barcode[j]

			if char == '?' && charNext != '?' {
				char = charNext
			} else if charNext != '?' && charNext != char {
				return false
			}

			j += instructionLength
		}
	}

	return true
}
