package main

import (
	"fmt"
	"strconv"
	"strings"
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
	rules := parseRules(name)

	prevMap := map[int]bool{0: true}

	for range 3 {
		nextMap := map[int]bool{}

		for prev := range prevMap {
			nextMap[prev] = true

			for _, rule := range rules {
				nextMap[rule(prev)] = true
			}
		}

		prevMap = nextMap
	}

	total := 0
	for val := range prevMap {
		total += val
	}

	return total
}

func part2(name string) int {
	rules := parseRules(name)

	prevMap := map[int]bool{0: true}

	for {
		nextMap := map[int]bool{}

		for prev := range prevMap {
			nextMap[prev] = true

			for _, rule := range rules {
				next := rule(prev)

				if next < 10000 {
					nextMap[rule(prev)] = true
				}

			}
		}

		if len(prevMap) == len(nextMap) {
			break
		}
		prevMap = nextMap
	}

	total := 0
	for val := range prevMap {
		total += val
	}

	return total
}

func parseRules(name string) (rules []func(prev int) int) {
	split := strings.Split(
		strings.ReplaceAll(
			strings.ReplaceAll(files.Read(name), "[", ""), "]", "",
		), " ",
	)

	for _, ruleString := range split {
		if len(ruleString) == 1 {
			rules = append(rules, func(prev int) int {
				return prev*10 + ints.FromString(ruleString)
			})
			continue
		}

		if ruleString[1] == '-' {
			vals := strings.Split(ruleString, "->")
			rules = append(rules, func(prev int) int {
				prevString := strconv.Itoa(prev)
				return ints.FromString(strings.ReplaceAll(prevString,
					vals[0], vals[1],
				))
			})
			continue
		}

		switch ruleString[0] {
		case '*':
			rules = append(rules, func(prev int) int {
				return prev * ints.FromString(ruleString[1:])
			})
		case '/':
			rules = append(rules, func(prev int) int {
				return prev / ints.FromString(ruleString[1:])
			})
		case 'b':
			rules = append(rules, func(prev int) int {
				return prev / 10
			})
		case 'o':
			rules = append(rules, func(prev int) int {
				return ints.FromString(strconv.FormatInt(int64(prev), 8))
			})
		default:
			panic("unhandled rule")
		}
	}

	return rules
}
