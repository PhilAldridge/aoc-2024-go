package main

import (
	"fmt"
	"math/bits"
	"os"
	"os/signal"
	"strings"
	"time"
)

type eventKind int

const (
	evGuess  eventKind = iota // trying a pipe in a cell
	evReject                  // that pipe led to a dead end
	evSolved                  // found the single loop
)

type event struct {
	kind  eventKind
	i, j  int
	pipe  Pipe
	depth int
}

// trace is nil unless -viz is on, so normal runs and tests pay almost nothing
var trace func(g Grid, e event)

func emit(g Grid, e event) {
	if trace != nil {
		trace(g, e)
	}
}

const (
	ansiReset   = "\x1b[0m"
	ansiWall    = "\x1b[90m"      // dark grey
	ansiGiven   = "\x1b[1;37m"    // bold white: pipe from the input
	ansiDeduced = "\x1b[36m"      // cyan: pipe found by propagation or guessing
	ansiUnknown = "\x1b[2;37m"    // dim: cell still undecided
	ansiGuess   = "\x1b[1;30;43m" // black on yellow: the pipe being tried
	ansiReject  = "\x1b[1;37;41m" // white on red: a pipe that failed
	ansiStatus  = "\x1b[1m"
	viewRows    = 40 // the real input is 139 rows, so show a window around the action
	viewCols    = 120
)

var pipeGlyph = map[Pipe]rune{
	PipeVertical:   '│',
	PipeHorizontal: '─',
	PipeF:          '┌',
	Pipe7:          '┐',
	PipeL:          '└',
	PipeJ:          '┘',
}

func visualise(name string, delay time.Duration, every int) {
	given := parse(name)

	// put the cursor back if Ctrl-C is pressed mid-animation
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	go func() {
		<-sig
		fmt.Print(ansiReset + "\x1b[?25h\n")
		os.Exit(130)
	}()

	fmt.Print("\x1b[2J\x1b[?25l") // clear screen, hide cursor
	defer fmt.Print("\x1b[?25h")

	guesses, rejects, step := 0, 0, 0
	trace = func(g Grid, e event) {
		switch e.kind {
		case evGuess:
			guesses++
		case evReject:
			rejects++
		}
		step++
		if e.kind != evSolved && step%every != 0 {
			return
		}
		status := fmt.Sprintf("depth %3d   guesses %6d   dead ends %6d", e.depth, guesses, rejects)
		fmt.Print(render(g, given, e, status))
		if e.kind == evReject {
			time.Sleep(delay * 2) // let the red flash register
		} else {
			time.Sleep(delay)
		}
	}

	start := time.Now()
	g, ok := solve(given.clone())
	trace = nil

	if !ok {
		fmt.Println("\nno solution found")
		return
	}
	fmt.Printf("\nsolved in %s (including animation). Part 2 answer: %d\n", time.Since(start).Round(time.Millisecond), g.count())
}

func render(g, given Grid, e event, status string) string {
	var b strings.Builder
	b.WriteString("\x1b[H") // cursor to top-left: redraw in place, no flicker

	top, left := window(len(g), e.i, viewRows), window(len(g[0]), e.j, viewCols)
	bottom, right := min(top+viewRows, len(g)), min(left+viewCols, len(g[0]))

	for i := top; i < bottom; i++ {
		colour := ""
		for j := left; j < right; j++ {
			c, ch := cellStyle(g, given, e, i, j)
			if c != colour {
				b.WriteString(ansiReset + c)
				colour = c
			}
			b.WriteRune(ch)
		}
		b.WriteString(ansiReset + "\x1b[K\n")
	}

	b.WriteString("\n" + ansiStatus + status + ansiReset + "\x1b[K\n")
	b.WriteString(ansiGiven + "│ given  " + ansiDeduced + "│ deduced  " + ansiGuess + "│" + ansiReset +
		" trying  " + ansiReject + "│" + ansiReset + " dead end  " + ansiUnknown + "4" + ansiReset +
		" options left\x1b[K\n")
	return b.String()
}

// window picks the first row/column to show so that focus stays in view
func window(size, focus, view int) int {
	if size <= view || focus < 0 {
		return 0
	}
	return max(0, min(focus-view/2, size-view))
}

func cellStyle(g, given Grid, e event, i, j int) (string, rune) {
	p := g[i][j]

	if i == e.i && j == e.j {
		switch e.kind {
		case evGuess:
			return ansiGuess, pipeGlyph[e.pipe]
		case evReject:
			return ansiReject, pipeGlyph[e.pipe]
		}
	}

	switch {
	case p == Wall:
		return ansiWall, '█'
	case p.isFixed() && given[i][j].isFixed():
		return ansiGiven, pipeGlyph[p]
	case p.isFixed():
		return ansiDeduced, pipeGlyph[p]
	case p == Unknown:
		return ansiUnknown, '·'
	default:
		return ansiUnknown, rune('0' + bits.OnesCount8(uint8(p)))
	}
}
