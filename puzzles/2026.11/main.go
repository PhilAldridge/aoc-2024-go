package main

import (
	"fmt"
	"slices"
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

	for _, line := range files.ReadLines(name) {
		acc = calculateLine(line, acc)
	}
	return acc
}

func part2(name string) int {
	res := [][2]int{{2026, 2026}}
	lines := files.ReadLines(name)
	for i := len(lines) - 1; i >= 0; i-- {
		res = reverseCalculateLine(lines[i], res)
	}

	return countIntervals(res)
}

func calculateLine(line string, prev int) int {
	fields := strings.Fields(line)

	if len(fields) > 5 {
		val := ints.FromString(fields[len(fields)-1])

		if fields[len(fields)-2] == "<" {
			if prev >= val {
				return prev
			}
		} else if prev <= val {
			return prev
		}
	}

	if fields[2] == "acc" {
		return prev + ints.FromString(fields[4])
	}

	return ints.FromString(fields[2]) - prev
}

func reverseCalculateLine(line string, intervals [][2]int) (out [][2]int) {
	fn := reverseFunc(line)

	for _, i := range intervals {
		out = append(out, fn(i)...)
	}

	return mergeIntervals(out)
}

func reverseFunc(line string) func([2]int) [][2]int {
	fields := strings.Fields(line)

	var baseFn func([2]int) [2]int

	if fields[2] == "acc" {
		val := ints.FromString(fields[4])

		baseFn = func(i [2]int) [2]int {
			i[0] -= val
			i[1] -= val
			return i
		}
	} else {
		val := ints.FromString(fields[2])

		baseFn = func(i [2]int) [2]int {
			i[0] = val - i[0]
			i[1] = val - i[1]
			return [2]int{i[1],i[0]}
		}
	}

	finalFn := func(i [2]int) (out [][2]int) {
		out = append(out, baseFn(i))
		return out
	}

	if len(fields) > 5 {
		val := ints.FromString(fields[len(fields)-1])
		operator := fields[len(fields)-2]

		finalFn = func(i [2]int) (out [][2]int) {
			if noMove, ok := split(i, val, operator); ok {
				out = append(out, noMove)
			}

			moved := baseFn(i)
			if newI, ok:= removeImpossibleVals(moved, val, operator); ok {
				out = append(out, newI)
			}

			return out
		}
	}

	return finalFn
}

func countIntervals(intervals [][2]int) (sum int) {
	for _, i := range intervals {
		sum += i[1] - i[0] + 1
	}

	return sum
}

func split(i [2]int, val int, operator string) ([2]int, bool) {
	if operator == ">" {
		if i[1] <= val {
			return i, true
		}

		if i[0] > val {
			return [2]int{}, false
		}

		return [2]int{i[0], val}, true
	}

	if i[0] >= val {
		return i, true
	}

	if i[1] < val {
		return [2]int{}, false
	}

	return [2]int{val, i[1]}, true
}

func removeImpossibleVals(i [2]int, val int, operator string) ([2]int, bool) {
	if operator == "<" {
		return removeHigherVals(i, val)
	}

	return removeLowerVals(i, val)
}

func removeLowerVals(interval [2]int, val int) ([2]int, bool) {
	if interval[1] <= val {
		return [2]int{}, false
	}

	if interval[0] > val {
		return interval, true
	}

	return [2]int{val+1, interval[1]}, true
}

func removeHigherVals(i [2]int, val int) ([2]int, bool) {
	if i[0] >= val {
		return [2]int{}, false 
	}

	if i[1] < val {
		return i, true
	}

	return [2]int{i[0], val-1}, true
}

func mergeIntervals(is [][2]int) (out [][2]int) {
	slices.SortFunc(is, func(a,b [2]int) int {
		if a[0] == b[0] {
			return a[1]-b[1]
		}

		return a[0] - b[0]
	})

	for i:=0; i<len(is); i++ {
		lower:= is[i][0]
		upper:= is[i][1]

		for i<len(is)-1 && is[i+1][0] <= upper+1 {
			i++
			upper = is[i][1] 
		}

		out = append(out, [2]int{lower,upper})
	}

	return out
}