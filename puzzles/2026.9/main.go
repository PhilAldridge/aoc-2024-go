package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
)

func main() {
	viz := flag.Bool("viz", false, "animate the part 2 search in the terminal")
	input := flag.String("input", "test-input.txt", "input file for -viz")
	delay := flag.Duration("delay", 80*time.Millisecond, "pause between frames for -viz")
	every := flag.Int("every", 1, "draw only every Nth step for -viz (use a big number for input.txt)")
	flag.Parse()

	if *viz {
		visualise(*input, *delay, *every)
		return
	}

	start := time.Now()
	fmt.Println("Part 1 answer: ", part1("input.txt"))
	split := time.Now()
	fmt.Println("Part 2 answer: ", part2("input.txt"))

	fmt.Println()
	fmt.Println("Part 1: ", split.Sub(start))
	fmt.Println("Part 2: ", time.Since(split))
}

func part1(name string) int {
	grid := parse(name)

	grid.propagate()

	return grid.count()
}

func part2(name string) int {
	g, ok := solve(parse(name))
	if !ok {
		panic("no solution")
	}
	return g.count()
}

func parse(name string) Grid {
	lines := files.ReadLines(name)
	grid := make(Grid, len(lines))

	for i, line := range lines {
		grid[i] = make([]Pipe, len(line))
		for j, char := range line {
			p, ok := charToPipe[char]
			if !ok {
				panic(fmt.Sprintf("unexpected char %q at %d,%d", char, i, j))
			}
			grid[i][j] = p
		}
	}

	return grid
}

// propagate returns false if some cell has no options left
func (g Grid) propagate() bool {
	for {
		if !g.matchNeighbours() {
			return false
		}
		if !g.pruneLoops() {
			return true
		}
	}
}

// Rule 1 (your part 1): each side of a cell must agree with the neighbour on that side
func (g Grid) matchNeighbours() bool {
	changed := true
	for changed {
		changed = false
		for i := range g {
			for j, p := range g[i] {
				if p == Wall {
					continue
				}
				orig := p
				for _, d := range dirs {
					n := g.at(i+d.di, j+d.dj)
					switch {
					case n&d.theirs == 0: // neighbour can't open towards us
						p &^= d.mine
					case n&^d.theirs == 0: // neighbour must open towards us
						p &= d.mine
					}
				}
				if p == 0 {
					return false
				}
				if p != orig {
					g[i][j] = p
					changed = true
				}
			}
		}
	}
	return true
}

// Rule 2: if both ends of one fixed fragment point into the same unknown cell,
// that cell can't take the pipe joining them, because that would close a loop
// too early. The exception is when it's the last unknown cell.
func (g Grid) pruneLoops() (changed bool) {
	unknowns := 0
	for _, row := range g {
		for _, p := range row {
			if p != Wall && !p.isFixed() {
				unknowns++
			}
		}
	}
	if unknowns <= 1 {
		return false
	}

	for i := range g {
		for j, p := range g[i] {
			if !p.isFixed() {
				continue
			}
			exitA, inward, ok := g.endOfFragment(i, j)
			if !ok {
				continue
			}
			bi, bj, exitB := g.walkToOtherEnd(i, j, inward)

			xi, xj := i+exitA.di, j+exitA.dj
			if xi != bi+exitB.di || xj != bj+exitB.dj {
				continue
			}
			closing := exitA.theirs & exitB.theirs // the one pipe that opens towards both ends
			if g[xi][xj]&closing != 0 {
				g[xi][xj] &^= closing
				changed = true
			}
		}
	}
	return changed
}

// solve returns the completed grid, or ok=false if there's no valid completion
func solve(g Grid) (Grid, bool) {
	return search(g, 0)
}

func search(g Grid, depth int) (Grid, bool) {
	if !g.propagate() {
		return nil, false
	}

	switch g.loopCheck() {
	case loopTooSmall:
		return nil, false
	case loopComplete:
		emit(g, event{kind: evSolved, i: -1, j: -1, depth: depth})
		return g, true
	}

	bi, bj := g.mostConstrained()
	options := g[bi][bj]
	for _, p := range []Pipe{PipeVertical, PipeHorizontal, PipeF, Pipe7, PipeL, PipeJ} {
		if options&p == 0 {
			continue
		}
		g2 := g.clone()
		g2[bi][bj] = p
		emit(g2, event{kind: evGuess, i: bi, j: bj, pipe: p, depth: depth + 1})
		if res, ok := search(g2, depth+1); ok {
			return res, true
		}
		emit(g, event{kind: evReject, i: bi, j: bj, pipe: p, depth: depth})
	}
	return nil, false
}
