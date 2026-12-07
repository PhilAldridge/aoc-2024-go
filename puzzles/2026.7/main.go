package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/PhilAldridge/aoc-2024-go/pkg/files"
	"github.com/PhilAldridge/aoc-2024-go/pkg/ints"
	"github.com/mitchellh/go-z3"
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

func part1(name string) string {
	assignments := parseInput(name)

	return fmt.Sprintf("%g,%g", assignments["SHOVEL_x"], assignments["SHOVEL_y"])
}

func part2(name string) string {
	assignments := parseInput(name)

	return fmt.Sprintf("%g,%g", assignments["X_x"], assignments["X_y"])
}

// Midpoints of integer positions can be fractional, and go-z3 only offers an
// integer sort, so every coordinate is solved in units of 1/scale. go-z3 passes
// values through a 32-bit C int, so scale*coordinate must stay below 2^31.
const scale = 256

func parseInput(name string) map[string]float64 {
	config := z3.NewConfig()
	ctx := z3.NewContext(config)
	config.Close()
	defer ctx.Close()

	s := ctx.NewSolver()
	defer s.Close()

	variableMap := make(map[string]*z3.AST)

	rows := files.ReadLines(name)

	for _, row := range rows {
		split := strings.Fields(row)

		switch split[2] {
		case "at":
			vals := ints.FromDelimitedString(split[3], ",")

			x, y := registerVariables(ctx, split[0], variableMap)

			s.Assert(x.Eq(ctx.Int(vals[0]*scale, ctx.IntSort())))
			s.Assert(y.Eq(ctx.Int(vals[1]*scale, ctx.IntSort())))
		case "between":
			x0, y0 := registerVariables(ctx, split[0], variableMap)
			x3, y3 := registerVariables(ctx, split[3], variableMap)
			x5, y5 := registerVariables(ctx, split[5], variableMap)
			s.Assert(x0.Mul(ctx.Int(2, ctx.IntSort())).Eq(x3.Add(x5)))
			s.Assert(y0.Mul(ctx.Int(2, ctx.IntSort())).Eq(y3.Add(y5)))
		default:
			x0, y0 := registerVariables(ctx, split[0], variableMap)
			x4, y4 := registerVariables(ctx, split[4], variableMap)
			vals := ints.FromDelimitedString(split[2], ",")
			s.Assert(x0.Eq(x4.Add(ctx.Int(vals[0]*scale, ctx.IntSort()))))
			s.Assert(y0.Eq(y4.Add(ctx.Int(vals[1]*scale, ctx.IntSort()))))
		}

	}

	if s.Check() != z3.True {
		panic("unsolvable")
	}

	m := s.Model()
	defer m.Close()

	// Copy values out as Go numbers before the deferred Close calls free the
	// model and context; the returned ASTs would otherwise be dangling.
	result := make(map[string]float64)
	for k, v := range m.Assignments() {
		result[k] = float64(v.Int()) / scale
	}

	return result

}

func registerVariables(ctx *z3.Context, s string, variableMap map[string]*z3.AST) (*z3.AST, *z3.AST) {
	xString := s + "_x"
	x, ok := variableMap[xString]
	if !ok {
		x = ctx.Const(ctx.Symbol(xString), ctx.IntSort())
		variableMap[xString] = x
	}

	yString := s + "_y"
	y, ok := variableMap[yString]
	if !ok {
		y = ctx.Const(ctx.Symbol(yString), ctx.IntSort())
		variableMap[yString] = y
	}

	return x, y
}
