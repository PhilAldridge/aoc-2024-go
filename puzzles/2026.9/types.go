package main

import (
	"math/bits"
	"slices"
)

type Pipe uint8

const (
	PipeVertical   Pipe = 1 << iota // |
	PipeHorizontal                  // -
	PipeF
	Pipe7
	PipeL
	PipeJ
)

func (p Pipe) isFixed() bool { return p != 0 && p&(p-1) == 0 }

const (
	Wall    Pipe = 0                                                             // '#': nothing allowed
	Unknown      = PipeVertical | PipeHorizontal | PipeF | Pipe7 | PipeL | PipeJ // '.'

	// pipes that have an opening on each side
	OpenUp    = PipeVertical | PipeL | PipeJ
	OpenDown  = PipeVertical | PipeF | Pipe7
	OpenLeft  = PipeHorizontal | Pipe7 | PipeJ
	OpenRight = PipeHorizontal | PipeF | PipeL
)

var charToPipe = map[rune]Pipe{
	'#': Wall,
	'.': Unknown,
	'|': PipeVertical,
	'-': PipeHorizontal,
	'F': PipeF,
	'7': Pipe7,
	'L': PipeL,
	'J': PipeJ,
}

type Grid [][]Pipe

// at treats anything off the grid as a wall, so you never need to check bounds
func (g Grid) at(i, j int) Pipe {
	if i < 0 || i >= len(g) || j < 0 || j >= len(g[i]) {
		return Wall
	}
	return g[i][j]
}

// clone is used when backtracking
func (g Grid) clone() Grid {
	out := make(Grid, len(g))
	for i := range g {
		out[i] = slices.Clone(g[i])
	}
	return out
}

func (g Grid) count() (total int) {
	for i, row := range g {
		for j, pipe := range row {
			if !pipe.isFixed() {
				continue
			}

			factor := i + (j * 1000) + 1
			switch pipe {
			case PipeVertical:
				total += factor * 2
			case PipeHorizontal:
				total += factor * 3
			case PipeF:
				total += factor * 5
			case Pipe7:
				total += factor * 7
			case PipeL:
				total += factor * 11
			case PipeJ:
				total += factor * 13
			}

		}
	}
	return total
}

// endOfFragment: a fixed cell is an end if exactly one of its two openings leads to a
// fixed cell. Returns the side leading out to the unknown cell and the side leading
// back into the fragment.
func (g Grid) endOfFragment(i, j int) (exit, inward dir, ok bool) {
	var open []dir
	for _, d := range dirs {
		if g[i][j]&d.mine != 0 {
			open = append(open, d)
		}
	}
	aFixed := g.at(i+open[0].di, j+open[0].dj).isFixed()
	bFixed := g.at(i+open[1].di, j+open[1].dj).isFixed()
	switch {
	case aFixed && !bFixed:
		return open[1], open[0], true
	case !aFixed && bFixed:
		return open[0], open[1], true
	}
	return dir{}, dir{}, false
}

// walkToOtherEnd follows the fragment and returns the far end and its exit side
func (g Grid) walkToOtherEnd(i, j int, d dir) (int, int, dir) {
	for {
		i, j = i+d.di, j+d.dj
		for _, next := range dirs {
			// take the opening that isn't the side we came in by
			if g[i][j]&next.mine != 0 && next.mine != d.theirs {
				d = next
				break
			}
		}
		if !g.at(i+d.di, j+d.dj).isFixed() {
			return i, j, d
		}
	}
}

// mostConstrained returns the unknown cell with the fewest options left
func (g Grid) mostConstrained() (int, int) {
	best, bi, bj := 99, -1, -1
	for i := range g {
		for j, p := range g[i] {
			if p == Wall || p.isFixed() {
				continue
			}
			if n := bits.OnesCount8(uint8(p)); n < best {
				best, bi, bj = n, i, j
				if n == 2 {
					return bi, bj // can't do better than 2
				}
			}
		}
	}
	return bi, bj
}

// loopCheck looks for a closed loop of fixed cells
func (g Grid) loopCheck() loopResult {
	cells := 0
	for _, row := range g {
		for _, p := range row {
			if p != Wall {
				cells++
			}
		}
	}

	seen := make([][]bool, len(g))
	for i := range g {
		seen[i] = make([]bool, len(g[i]))
	}

	for si := range g {
		for sj, p := range g[si] {
			if !p.isFixed() || seen[si][sj] {
				continue
			}
			// walk one way until we leave the fixed cells or get back to the start
			var d dir
			for _, d = range dirs {
				if p&d.mine != 0 {
					break
				}
			}
			i, j, length := si, sj, 0
			for {
				seen[i][j] = true
				length++
				i, j = i+d.di, j+d.dj
				if i == si && j == sj {
					if length == cells {
						return loopComplete
					}
					return loopTooSmall
				}
				if !g.at(i, j).isFixed() {
					break // open fragment, so not a loop
				}
				for _, next := range dirs {
					if g[i][j]&next.mine != 0 && next.mine != d.theirs {
						d = next
						break
					}
				}
			}
		}
	}
	return loopNone
}

// towards it, and the pipes in the neighbour that open back towards us
type dir struct {
	di, dj int
	mine   Pipe
	theirs Pipe
}

var dirs = []dir{
	{-1, 0, OpenUp, OpenDown},
	{1, 0, OpenDown, OpenUp},
	{0, -1, OpenLeft, OpenRight},
	{0, 1, OpenRight, OpenLeft},
}

type loopResult int

const (
	loopNone     loopResult = iota // no closed loop yet
	loopTooSmall                   // a closed loop that misses some cells: dead end
	loopComplete                   // one loop through every non-wall cell: solved
)
