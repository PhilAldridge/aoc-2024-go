package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/coords"
	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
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
	grids := files.ReadParagraphs(name)

	product := 1
	for _, grid := range grids {
		product *= getRobotsToShelter(grid)
	}

	return product
}

func part2(name string) int {
	grids := files.ReadParagraphs(name)

	product := 1

	for _, grid := range grids {
		product *= getBroadcastScore(grid)
	}

	return product
}

func getRobotsToShelter(grid []string) (total int) {
	robots := getCharPositions(grid, '@')

	for _, r := range robots {
		total += getRobotToShelter(grid, r)
	}

	return total
}

func getRobotToShelter(grid []string, robot coords.Coord) int {
	queue := map[coords.Coord]bool{robot: true}
	visited := map[coords.Coord]int{robot: 0}

	for {
		nextQueue := map[coords.Coord]bool{}
		for p := range queue {
			d := visited[p] + 1

			for _, adj := range p.GetAdjacent() {
				if !adj.InInput(grid) || grid[adj.I][adj.J] == '#' {
					continue
				}

				if _, ok := visited[adj]; ok {
					continue
				}

				visited[adj] = d
				nextQueue[adj] = true

				if grid[adj.I][adj.J] == 'S' {
					return d
				}
			}
		}

		queue = nextQueue
	}
}

func getCharPositions(grid []string, character rune) (p []coords.Coord) {
	for i, row := range grid {
		for j, char := range row {
			if char == character {
				p = append(p, coords.NewCoord(i, j))
			}
		}
	}

	return p
}

func gridScoring(grid []string) map[coords.Coord]int {
	shelters := getCharPositions(grid, 'S')

	scoreMap := make(map[coords.Coord]int)
	queue := make(map[coords.Coord]bool)

	for _, s := range shelters {
		scoreMap[s] = 0
		queue[s] = true
	}

	for len(queue) > 0 {
		nextQ := make(map[coords.Coord]bool)

		for p := range queue {
			d := scoreMap[p] + 1

			for _, adj := range p.GetAdjacent() {
				if _, ok := scoreMap[adj]; ok {
					continue
				}

				if !adj.InInput(grid) || grid[adj.I][adj.J] == '#' {
					continue
				}

				scoreMap[adj] = d
				nextQ[adj] = true
			}
		}

		queue = nextQ
	}

	return scoreMap
}

func getBroadcastScore(grid []string) int {
	visited := make(map[string]bool)

	robots := getCharPositions(grid, '@')
	shelters := getCharPositions(grid, 'S')

	visited[fmt.Sprint(robots)] = true
	queue := [][]coords.Coord{robots}

	moves := 0

	for {
		nextQueue := [][]coords.Coord{}
		moves++

		for _, rs := range queue {
			for _, dir := range coords.DirectionsInOrder {
				testRobots := make([]coords.Coord, len(rs))
				for i, r := range rs {
					movedR := r.Add(dir)
					if movedR.InInput(grid) && grid[movedR.I][movedR.J] != '#' {
						testRobots[i] = movedR
					} else {
						testRobots[i] = r
					}
				}

				if visited[fmt.Sprint(testRobots)] {
					continue
				}

				if robotsAtShelters(testRobots, shelters) {
					return moves
				}

				nextQueue = append(nextQueue, testRobots)
				visited[fmt.Sprint(testRobots)] = true
			}
		}

		queue = nextQueue
	}
}

func robotsAtShelters(robots, shelters []coords.Coord) bool {
	for _, r := range robots {
		if !slices.ContainsFunc(shelters, func(s coords.Coord) bool {
			return r.Equals(s)
		}) {
			return false
		}
	}

	return true
}

func robotScores(robots []coords.Coord, scoreMap map[coords.Coord]int) (scores []int) {
	for _, r := range robots {
		scores = append(scores, scoreMap[r])
	}

	return scores
}
