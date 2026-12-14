package main

import (
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/coords"
	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
)

func main() {
	start := time.Now()
	fmt.Println("Part 1 answer: ", part1(os.Args[1]))
	split := time.Now()
	fmt.Println("Part 2 answer: ", part2("input"))

	fmt.Println()
	fmt.Println("Part 1: ", split.Sub(start))
	fmt.Println("Part 2: ", time.Since(split))
}

func part1(name string) int {
	rooms := parse(name)

	for range 8 {
		next := []room{}
		for _, r := range rooms {
			next = append(next, r.expand(rooms))
		}

		rooms = next
		tn, tc := 0, 0
		for _, r := range rooms {
			tn += len(r.nodes)
			for _, n := range r.nodes {
				tc += len(n.connections)
			}
		}
		fmt.Println("level", rooms[0].expansion, "nodes", tn, "conns", tc)
	}

	return getT(rooms).expand(rooms).shortestPath()
}

func part2(name string) int {
	return 0
}

func parse(name string) (rooms []room) {
	paragraphs := files.ReadParagraphs(name)

	for i := 0; i*4 < len(paragraphs); i++ {
		rooms = append(rooms, room{
			id:        paragraphs[i*4][0][6],
			nodes:     parseMundane(paragraphs[i*4+2]),
			recursive: paragraphs[i*4+1],
		})
	}

	return rooms
}

func parseMundane(grid []string) (ns []nodeType) {
	mid := len(grid) / 2
	end := len(grid) - 1

	entrances := [][2]int{
		{0, mid},
		{end, mid},
		{mid, 0},
		{mid, end},
	}

	for _, e := range entrances {
		c := getConnections(e[0], e[1], grid)
		if len(c) > 0 {
			ns = append(ns, nodeType{
				x: e[0], y: e[1], connections: c,
			})
		}
	}

	return ns
}

func getConnections(x, y int, grid []string) (cs []connectionType) {
	visited := map[coords.Coord]int{coords.NewCoord(y, x): 0}

	queue := []connectionType{{x: x, y: y, weight: 0}}

	for len(queue) > 0 {
		slices.SortFunc(queue, func(a, b connectionType) int { return a.weight - b.weight })

		next := queue[0]
		nextCoord := coords.NewCoord(next.y, next.x)
		queue = queue[1:]

		visited[nextCoord] = next.weight

		for _, adj := range nextCoord.GetAdjacent() {
			if adj.InInput(grid) && grid[adj.I][adj.J] == '.' {
				if _, ok := visited[adj]; !ok {
					c := connectionType{adj.J, adj.I, next.weight + 1}
					queue = append(queue, c)

					if c.x == 0 || c.y == 0 || c.x == len(grid)-1 || c.y == len(grid)-1 {
						cs = append(cs, c)
					}
				}
			}
		}
	}

	return cs
}

func getT(rooms []room) room {
	for _, r := range rooms {
		if r.id == 'T' {
			return r
		}
	}

	panic("noT")
}
