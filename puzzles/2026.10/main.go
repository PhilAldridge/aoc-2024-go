package main

import (
	"fmt"
	"math"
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
		score := getBroadcastScore(grid)
		fmt.Println(score)
		product *= score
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

type QItem struct {
	robots       []coords.Coord
	moves, score int
}

func sortQ(a, b QItem) int {
	return a.score + a.moves - b.score - b.moves
}

func getBroadcastScore(grid []string) int {
	visited := make(map[string]int)

	robots := getCharPositions(grid, '@')
	scoreMap := gridScoring(grid)

	visited[fmt.Sprint(robots)] = 0
	queue := []QItem{{
		robots: robots,
		score:  robotsScore(robots, scoreMap),
	}}

	lowerBound := math.MaxInt

	for len(queue) > 0 {
		slices.SortFunc(queue, sortQ)
		state := queue[0]
		queue = queue[1:]

		if state.moves+state.score >= lowerBound {
			continue
		}

		state.moves++

		for _, dir := range coords.DirectionsInOrder {
			testRobots := make([]coords.Coord, len(state.robots))
			for i, r := range state.robots {
				movedR := r.Add(dir)
				if movedR.InInput(grid) && grid[movedR.I][movedR.J] != '#' {
					testRobots[i] = movedR
				} else {
					testRobots[i] = r
				}
			}

			if m, ok := visited[fmt.Sprint(testRobots)]; ok && m <= state.moves {
				continue
			}

			visited[fmt.Sprint(testRobots)] = state.moves
			next := QItem{
				robots: testRobots,
				moves:  state.moves,
				score:  robotsScore(testRobots, scoreMap),
			}

			if next.moves+next.score < lowerBound {
				queue = append(queue, next)
			}

			if next.score == 0 {
				lowerBound = state.moves

				newQueue := []QItem{}
				for _, item := range queue {
					if item.moves+item.score < lowerBound {
						newQueue = append(newQueue, item)
					}
				}

				queue = newQueue
			}
		}
	}

	return lowerBound
}

func robotsScore(robots []coords.Coord, scoreMap map[coords.Coord]int) (score int) {
	for _, r := range robots {
		rScore := scoreMap[r]
		if rScore > score {
			score = rScore
		}
	}

	return score
}
