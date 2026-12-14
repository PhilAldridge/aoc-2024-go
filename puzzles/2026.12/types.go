package main

import (
	"math"
	"slices"

	"github.com/PhilAldridge/aoc-2024-go/pkg/coords"
	"github.com/PhilAldridge/aoc-2024-go/pkg/ints"
)

type room struct {
	id        byte
	expansion int
	nodes     []nodeType
	recursive []string
}

type nodeType struct {
	x, y        int
	connections []connectionType
}

type nodeTypes []nodeType

// removes inner nodes to simplify the graph
func (nts nodeTypes) merge(size int) (out nodeTypes) {
	for _, n := range nts {
		if (n.x == 0 || n.x == size-1) || (n.y == 0 || n.y == size-1) {
			connected := nts.connectToOuterNodes(n, size)
			if len(connected.connections) > 0 {
				out = append(out, connected)
			}

		}
	}

	return out
}

func (nts nodeTypes) connectToOuterNodes(start nodeType, size int) (out nodeType) {
	visited := map[coords.Coord]int{coords.Coord{I: start.x, J: start.y}: 0}

	queue := append([]connectionType{}, start.connections...)

	for len(queue) > 0 {
		slices.SortFunc(queue, func(a, b connectionType) int { return a.weight - b.weight })

		next := queue[0]
		queue = queue[1:]

		if _, ok := visited[coords.Coord{I: next.x, J: next.y}]; ok {
			continue
		}

		visited[coords.Coord{I: next.x, J: next.y}] = next.weight

		i := slices.IndexFunc(nts, func(nt nodeType) bool {
			return nt.x == next.x && nt.y == next.y
		})

		if i == -1 {
			panic("lost connection")
		}

		for _, c := range nts[i].connections {
			c.weight += next.weight

			if _, ok := visited[coords.Coord{I: c.x, J: c.y}]; !ok {
				queue = append(queue, c)
			}
		}

		for _, n := range nts.getAdjacents(next.x, next.y) {
			c := connectionType{n.x, n.y, next.weight + 1}
			if _, ok := visited[coords.Coord{I: c.x, J: c.y}]; !ok {
				queue = append(queue, c)
			}
		}
	}

	cons := []connectionType{}

	for k, v := range visited {
		if k.I == start.x && k.J == start.y {
			continue
		}
		if (k.I == 0 || k.I == size-1) || (k.J == 0 || k.J == size-1) {
			cons = append(cons, connectionType{
				x: k.I, y: k.J, weight: v,
			})
		}
	}

	start.connections = cons
	return start
}

func (nts nodeTypes) getAdjacents(x, y int) (out nodeTypes) {
	for _, n := range nts {
		if ints.Abs(n.x-x)+ints.Abs(n.y-y) == 1 {
			out = append(out, n)
		}
	}

	return out
}

type connectionType struct {
	x, y   int
	weight int
}

// do a recursive expansion
// merge adjGraphs, removing inner nodes
func (r room) expand(rooms []room) room {
	return room{
		id:        r.id,
		expansion: r.expansion + 1,
		recursive: r.recursive,
		nodes:     collectRecursiveNodes(r.recursive, rooms),
	}
}

// Shortest path from x = 0 to max x
func (r room) shortestPath() int {
	min := math.MaxInt

	for _, n := range r.nodes {
		if n.x != 0 {
			continue
		}

		for _, con := range n.connections {
			if con.x == r.size()-1 && con.weight < min {
				min = con.weight
			}
		}
	}

	return min
}

func (r room) size() int {
	return ints.Pow(len(r.recursive), r.expansion+1)
}

// collect and format nodes from a recursive pattern, removing nodes from the middle
func collectRecursiveNodes(recursive []string, rooms []room) (out nodeTypes) {
	size := rooms[0].size()

	for i, row := range recursive {
		for j := range row {
			idx := slices.IndexFunc(rooms, func(r room) bool {
				return r.id == row[j]
			})

			if idx == -1 {
				panic("no room at the inn")
			}

			xOffset := j * size
			yOffset := i * size

			for _, n := range rooms[idx].nodes {
				out = append(out, n.offset(xOffset, yOffset))
			}
		}
	}

	return out.merge(size * len(recursive))
}

func (n nodeType) offset(x, y int) (out nodeType) {
	out.x = n.x + x
	out.y = n.y + y
	for i := range n.connections {
		out.connections = append(out.connections, connectionType{
			x:      n.connections[i].x + x,
			y:      n.connections[i].y + y,
			weight: n.connections[i].weight,
		})
	}

	return out
}
