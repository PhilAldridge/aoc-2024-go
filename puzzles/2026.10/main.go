package main

import (
	"fmt"
	"math"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/coords"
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
	scoreMap := gridScoring(grid)
	visited := make(map[string]bool)

	robots := getCharPositions(grid, '@')
	rScores := robotScores(robots, scoreMap)
	rTotal := ints.Sum(rScores)

	visited[fmt.Sprint(robots)] = true

	moves := 0

	for rTotal > 0 {
		nextRobots := make([]coords.Coord, len(robots))
		best := math.MaxInt

		for _, dir := range coords.DirectionsInOrder {
			testRobots := make([]coords.Coord, len(robots))
			testScore := 0
			for i, r := range robots {
				oldScore := scoreMap[r]
				movedR := r.Add(dir)
				if score, ok := scoreMap[movedR]; ok {
					testRobots[i] = movedR
					if score < oldScore {
						testScore--
					}
				} else {
					testRobots[i] = r
				}
			}

			if testScore < best && !visited[fmt.Sprint(testRobots)] {
				best = testScore
				nextRobots = testRobots
			}
		}

		moves++
		robots = nextRobots
		rScores = robotScores(robots, scoreMap)
		rTotal = ints.Sum(rScores)
		visited[fmt.Sprint(robots)] = true
	}

	return moves
}

func robotScores(robots []coords.Coord, scoreMap map[coords.Coord]int) (scores []int) {
	for _, r := range robots {
		scores = append(scores, scoreMap[r])
	}

	return scores
}
