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
	fmt.Println("Part 1 answer: ", part1("input.txt"))
	split := time.Now()
	fmt.Println("Part 2 answer: ", part2("input.txt"))

	fmt.Println()
	fmt.Println("Part 1: ", split.Sub(start))
	fmt.Println("Part 2: ", time.Since(split))
}

func part1(name string) int {
	grid := parse(name)

	for passGrid(grid) {
		// printGrid(grid)
	}

	return countGrid(grid)
}

func part2(name string) int {
	grid := parse(name)

	for passGrid(grid) {
		// printGrid(grid)
	}

	return countGrid(grid)
}

func parse(name string) map[coords.Coord]Pipe {
	out := make(map[coords.Coord]Pipe)

	for i, row := range files.ReadLines(name) {
		for j, char := range row {
			p := coords.NewCoord(i, j)
			switch char {
			case '#':
				out[p] = 0
			case '.':
				out[p] = AllPipeBitmask
			case 'F':
				out[p] = PipeF
			case 'L':
				out[p] = PipeL
			case 'J':
				out[p] = PipeJ
			case '7':
				out[p] = Pipe7
			case '|':
				out[p] = PipeVertical
			case '-':
				out[p] = PipeHorizontal
			default:
				panic("unexpected char")
			}
		}
	}

	return out
}

func passGrid(grid map[coords.Coord]Pipe) (changes bool) {
	for pos, pipe := range grid {
		posChange := false
		if slices.Contains(AllPipes, pipe) || pipe == 0 {
			continue
		}

		if pipe&UpPipeBitmask != 0 {
			adjPipe:= grid[pos.Up(1)]

			if adjPipe&DownPipeBitmask == 0 {
				pipe &^= UpPipeBitmask
				posChange = true
			} else if adjPipe&DownPipeBitmask == adjPipe && pipe&UpPipeBitmask != pipe {
				pipe &= UpPipeBitmask
				posChange = true
			}
		}

		if pipe&DownPipeBitmask != 0 {
			adjPipe:= grid[pos.Down(1)]

			if adjPipe&UpPipeBitmask == 0 {
				pipe &^= DownPipeBitmask
				posChange = true
			} else if adjPipe&UpPipeBitmask == adjPipe && pipe&DownPipeBitmask != pipe {
				pipe &= DownPipeBitmask
				posChange = true
			}
		}

		if pipe&LeftPipeBitmask != 0 {
			adjPipe:= grid[pos.Left(1)]

			if adjPipe&RightPipeBitmask == 0 {
				pipe &^= LeftPipeBitmask
				posChange = true
			} else if adjPipe&RightPipeBitmask == adjPipe && pipe&LeftPipeBitmask != pipe {
				pipe &= LeftPipeBitmask
				posChange = true
			}
		}

		if pipe&RightPipeBitmask != 0 {
			adjPipe:= grid[pos.Right(1)]

			if adjPipe&LeftPipeBitmask == 0 {
				pipe &^= RightPipeBitmask
				posChange = true
			} else if adjPipe&LeftPipeBitmask == adjPipe && pipe&RightPipeBitmask != pipe {
				pipe &= RightPipeBitmask
				posChange = true
			}
		}

		if posChange {
			changes = true
			grid[pos] = pipe
		}
	}

	return changes
}

func countGrid(grid map[coords.Coord]Pipe) (total int) {
	for pos, pipe := range grid {
		if slices.Contains(AllPipes, pipe) {
			factor:= pos.I + (pos.J*1000) + 1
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

type Pipe int

const (
	PipeVertical Pipe = 1 << iota
	PipeHorizontal
	PipeF
	Pipe7
	PipeL
	PipeJ
)

var (
	AllPipes []Pipe = []Pipe{
		PipeVertical,
		PipeHorizontal,
		PipeF,
		Pipe7,
		PipeL,
		PipeJ,
	}

	AllPipeBitmask   Pipe = PipeVertical | PipeHorizontal | Pipe7 | PipeF | PipeJ | PipeL
	UpPipeBitmask         = PipeVertical | PipeJ | PipeL
	DownPipeBitmask       = PipeVertical | Pipe7 | PipeF
	LeftPipeBitmask       = PipeHorizontal | Pipe7 | PipeJ
	RightPipeBitmask      = PipeHorizontal | PipeF | PipeL
)

func (p Pipe) toByte() byte {
	switch p {
	case PipeVertical:
		return '|'
	case PipeHorizontal:
		return '-'
	case PipeF:
		return 'F'
	case Pipe7:
		return '7'
	case PipeL:
		return 'L'
	case PipeJ:
		return 'J'
	case 0:
		return '#'
	}

	return '.'
}

func printGrid(grid map[coords.Coord]Pipe) {
	i := 0

	for {
		j := 0
		row := []byte{}
		for {
			if pipe, ok := grid[coords.NewCoord(i, j)]; ok {
				row = append(row, pipe.toByte())
				j++
			} else {
				break
			}
		}

		if len(row) == 0 {
			break
		}

		fmt.Println(string(row))
		i++
	}

	fmt.Println()
}
