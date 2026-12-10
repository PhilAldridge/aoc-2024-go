package main

import (
	"fmt"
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
		product *= score
	}

	return product
}

func getRobotsToShelter(grid []string) (total int) {
	robots := getCharPositions(grid, '@')
	scoreMap := gridScoring(grid)

	for _, r := range robots {
		total += scoreMap[r]
	}

	return total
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

	visited[string(stateBytes(robots))] = 0

	min := robotsScore(robots, scoreMap)

	queue := map[int][]QItem{min: {{
		robots: robots,
		score:  min,
	}}}

	moves := getMoves(grid)

	for {
		queueBit := queue[min]
		for len(queueBit) == 0 {
			min++
			queueBit = queue[min]
		}

		state := queueBit[0]
		queue[min] = queueBit[1:]

		state.moves++

		for dirIdx := range 4 {
			testRobots := make([]coords.Coord, len(state.robots))
			for i, r := range state.robots {
				testRobots[i] = moves[r][dirIdx]
			}

			keyState := string(stateBytes(testRobots))

			if m, ok := visited[keyState]; ok && m <= state.moves {
				continue
			}

			visited[keyState] = state.moves
			next := QItem{
				robots: testRobots,
				moves:  state.moves,
				score:  robotsScore(testRobots, scoreMap),
			}

			nextMin := next.moves + next.score

			queue[nextMin] = append(queue[nextMin], next)

			if next.score == 0 {
				return next.moves
			}
		}
	}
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

func getMoves(grid []string) map[coords.Coord][4]coords.Coord {
	out := make(map[coords.Coord][4]coords.Coord)

	for i, row := range grid {
		for j, char := range row {
			if char == '#' {
				continue
			}
			pos := coords.NewCoord(i, j)

			nexts := [4]coords.Coord{}

			for i, d := range coords.DirectionsInOrder {
				nextPos := pos.Add(d)

				if nextPos.InInput(grid) && grid[nextPos.I][nextPos.J] != '#' {
					nexts[i] = nextPos
				} else {
					nexts[i] = pos
				}
			}

			out[pos] = nexts
		}
	}

	return out
}

func stateBytes(robots []coords.Coord) (out []byte) {
	for _, r := range robots {
		out = append(out, byte(r.I), ',', byte(r.J), ',')
	}

	return out
}
