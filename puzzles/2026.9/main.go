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
	}

	return countGrid(grid)
}

func part2(name string) int {
	grid := parse(name)

	for passGrid(grid) {
	}

	completes := getCompleteSectors(grid)
	incompletes := getIncompleteSectors(grid, completes)

	fmt.Println(len(incompletes))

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
			adjPipe := grid[pos.Up(1)]

			if adjPipe&DownPipeBitmask == 0 {
				pipe &^= UpPipeBitmask
				posChange = true
			} else if adjPipe&DownPipeBitmask == adjPipe && pipe&UpPipeBitmask != pipe {
				pipe &= UpPipeBitmask
				posChange = true
			}
		}

		if pipe&DownPipeBitmask != 0 {
			adjPipe := grid[pos.Down(1)]

			if adjPipe&UpPipeBitmask == 0 {
				pipe &^= DownPipeBitmask
				posChange = true
			} else if adjPipe&UpPipeBitmask == adjPipe && pipe&DownPipeBitmask != pipe {
				pipe &= DownPipeBitmask
				posChange = true
			}
		}

		if pipe&LeftPipeBitmask != 0 {
			adjPipe := grid[pos.Left(1)]

			if adjPipe&RightPipeBitmask == 0 {
				pipe &^= LeftPipeBitmask
				posChange = true
			} else if adjPipe&RightPipeBitmask == adjPipe && pipe&LeftPipeBitmask != pipe {
				pipe &= LeftPipeBitmask
				posChange = true
			}
		}

		if pipe&RightPipeBitmask != 0 {
			adjPipe := grid[pos.Right(1)]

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
			factor := pos.I + (pos.J * 1000) + 1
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

// get list of sectors (connected paths), list of incomplete sectors (chunks where unknown)
func getCompleteSectors(grid map[coords.Coord]Pipe) []completeSector {
	completes := []completeSector{}
	checked := map[coords.Coord]bool{}

	for pos, pipe := range grid {
		if checked[pos] {
			continue
		}

		if slices.Contains(AllPipes, pipe) {
			checked[pos] = true
			completeConnections := map[coords.Coord]Pipe{}
			toCheck := []coords.Coord{pos}

			for len(toCheck) > 0 {
				next := []coords.Coord{}

				for _, nPos := range toCheck {
					nPipe := grid[nPos]
					for _, adjPos := range possibleAdjacents(nPos, nPipe) {
						if !checked[adjPos] {
							adjPipe := grid[adjPos]
							if adjPipe != 0 {
								if slices.Contains(AllPipes, adjPipe) {
									next = append(next, adjPos)
									checked[adjPos] = true
								} else {
									completeConnections[nPos] = nPipe
								}
							}
						}
					}
				}

				toCheck = next
			}

			completes = append(completes, completeSector{
				connectingPositions: completeConnections,
			})
		}
	}

	return completes
}

func getIncompleteSectors(grid map[coords.Coord]Pipe, completeSectors []completeSector) []incompleteSector {
	incompletes := []incompleteSector{}
	checked := map[coords.Coord]bool{}

	for pos, pipe := range grid {
		if checked[pos] {
			continue
		}

		if pipe != 0 && !slices.Contains(AllPipes, pipe) {
			checked[pos] = true
			completeConnections := map[int][]coords.Coord{}
			positions := map[coords.Coord]Pipe{pos: pipe}
			toCheck := []coords.Coord{pos}

			for len(toCheck) > 0 {
				next := []coords.Coord{}

				for _, nPos := range toCheck {
					nPipe := grid[nPos]
					for _, adjPos := range possibleAdjacents(nPos, nPipe) {
						if !checked[adjPos] {
							adjPipe := grid[adjPos]
							if adjPipe != 0 {
								if !slices.Contains(AllPipes, adjPipe) {
									next = append(next, adjPos)
									checked[adjPos] = true
									positions[adjPos] = adjPipe
								} else {
									i := slices.IndexFunc(completeSectors, func(cs completeSector) bool {
										bitMask := directionToBitmask(nPos, adjPos)

										return cs.connectingPositions[adjPos]&bitMask != 0
									})
									if i != -1 {
										completeConnections[i] = append(completeConnections[i], adjPos)
									}
								}
							}
						}
					}
				}

				toCheck = next
			}

			incompletes = append(incompletes, incompleteSector{
				positions:   positions,
				connections: completeConnections,
			})
		}
	}

	return incompletes
}

// for each incomplete sector try out all possibilities so that no loops created
// if there is only one possibility
// add it to grid
func completeIncompleteSector(is incompleteSector, css completeSectorMap) (map[coords.Coord]Pipe, bool) {
	possibleCompletions := getPossibleCompletions(is, css)

	if len(possibleCompletions) == 0 {
		panic("impossible route created")
	}

	if len(possibleCompletions) != 1 {
		return nil, false
	}

	return nil, true
}

func getPossibleCompletions(is incompleteSector, css completeSectorMap) (possibleCompletions []possibleCompletion) {
	// Base case, nothing left to connect
	if len(is.connections) == 0 {
		for _, pipe := range is.positions {
			if !slices.Contains(AllPipes, pipe) {
				return []possibleCompletion{}
			}
		}

		return []possibleCompletion{{
			gridVals: is.positions,
		}}
	}

	// Pick a connection
	for i := range is.connections {
		for pos, pipe := range css[i].connectingPositions {
			// Find next space of connection
			for _, adj := range possibleAdjacents(pos, pipe) {
				adjPipe := is.positions[adj]
				if adjPipe == 0 {
					continue
				}

				// Loop through possible pipes to place there
				// TODO check pipe connects to pos,pipe
				for _, pipeChosen := range AllPipes {
					if adjPipe&pipeChosen == 0 {
						continue
					}

					// Clone is with new pipe
					newIs:= incompleteSector{
						positions: make(map[coords.Coord]Pipe),
						connections: make(map[int][]coords.Coord),
					}

					for oldPos, oldPipe:= range is.positions {
						if !oldPos.Equals(adj) {
							newIs.positions[oldPos] = oldPipe
						}
					}

					// TODO check if merge occurred
					mergeIndex:= -1

					for oldId, oldConnections := range is.connections {
						if oldId != i && oldId != mergeIndex {
							newIs.connections[oldId] = oldConnections
							continue
						}

						if mergeIndex == -1 {
							for _, oldConnection:= range oldConnections {
								if oldConnection.Equals(pos) {
									newIs.connections[i] = append(newIs.connections[i], adj)
								} else {
									newIs.connections[i] = append(newIs.connections[i], oldConnection)
								}
							}
						}

						// TODO deal with merges
					}

					// runGetPossibleCompletions with new is
					// TODO this doesn't work. Make incompleteSector.connections be inside the positions
					possibleCompletionsFromChosen := getPossibleCompletions(newIs, css)

					for _, pc:= range possibleCompletionsFromChosen {
						if mergeIndex != -1 {
							pc.sectorsToMerge = append(pc.sectorsToMerge, []int{i,mergeIndex})
						}

						possibleCompletions = append(possibleCompletions, pc)
					}
				}
			}

			break
		}

		break
	}

	return possibleCompletions
}

// update complete sectors by combining joined sectors into one. ConnectingPositions are the two combined minus those in incomplete sector
// update incomplete sectors by
// removing solved sector
// replacing removed complete sector ID with merged sector ID
// repeat until no incomplete sectors left

type completeSector struct {
	connectingPositions map[coords.Coord]Pipe
}

type completeSectorMap map[int]completeSector

type incompleteSector struct {
	positions   map[coords.Coord]Pipe
	connections map[int][]coords.Coord
}

type possibleCompletion struct {
	gridVals       map[coords.Coord]Pipe
	sectorsToMerge [][]int
}

func possibleAdjacents(pos coords.Coord, pipe Pipe) (as []coords.Coord) {
	if pipe&UpPipeBitmask != 0 {
		as = append(as, pos.Up(1))
	}
	if pipe&DownPipeBitmask != 0 {
		as = append(as, pos.Down(1))
	}
	if pipe&LeftPipeBitmask != 0 {
		as = append(as, pos.Left(1))
	}
	if pipe&RightPipeBitmask != 0 {
		as = append(as, pos.Right(1))
	}

	return as
}

func directionToBitmask(pos, adj coords.Coord) Pipe {
	if pos.Up(1).Equals(adj) {
		return DownPipeBitmask
	}
	if pos.Down(1).Equals(adj) {
		return UpPipeBitmask
	}
	if pos.Left(1).Equals(adj) {
		return RightPipeBitmask
	}
	if pos.Right(1).Equals(adj) {
		return LeftPipeBitmask
	}

	panic("oops")

}
