package main

import (
	"cmp"
	"math"
	"slices"
)

type interval struct {
	lo, hi int
}

func (i interval) len() int {
	return i.hi - i.lo + 1
}

func (i interval) intersect(i2 interval) (interval, bool) {
	r := interval{max(i.lo, i2.lo), min(i.hi, i2.hi)}
	return r, r.lo <= r.hi
}

type intervals []interval

func (is intervals) merge() (merged intervals) {
	slices.SortFunc(is, func(a, b interval) int {
		return cmp.Compare(a.lo, b.lo)
	})

	for i := 0; i < len(is); i++ {
		lower := is[i].lo
		upper := is[i].hi

		for i < len(is)-1 && is[i+1].lo <= upper+1 {
			i++
			upper = max(is[i].hi, upper)
		}

		merged = append(merged, interval{lower, upper})
	}

	return merged
}

func (is intervals) len() (total int) {
	for _, i := range is {
		total += i.len()
	}

	return total
}

type condition struct {
	op  string
	val int
}

func (c condition) holds(acc int) bool {
	if c.op == ">" {
		return acc > c.val
	}

	return acc < c.val
}

func (c condition) trueRange() interval {
	if c.op == "<" {
		return interval{math.MinInt, c.val - 1}
	}

	return interval{c.val + 1, math.MaxInt}
}

func (c condition) falseRange() interval {
	if c.op == "<" {
		return interval{c.val, math.MaxInt}
	}

	return interval{math.MinInt, c.val}
}

type instruction struct {
	subtract bool
	val      int
	cond     *condition
}

func (in instruction) apply(acc int) int {
	if in.cond != nil && !in.cond.holds(acc) {
		return acc
	}

	if in.subtract {
		return in.val - acc
	}

	return acc + in.val
}

func (in instruction) inverse(to interval) interval {
	if in.subtract {
		return interval{in.val - to.hi, in.val - to.lo}
	}

	return interval{to.lo - in.val, to.hi - in.val}
}

func (in instruction) preimage(to interval) (from intervals) {
	if in.cond == nil {
		return intervals{in.inverse(to)}
	}

	// Interval outside of condition do not move
	if iv, ok := to.intersect(in.cond.falseRange()); ok {
		from = append(from, iv)
	}

	// Check interval with reversed operation applied
	// Append interval of this that would be within condition
	if iv, ok := in.inverse(to).intersect(in.cond.trueRange()); ok {
		from = append(from, iv)
	}

	return from
}

func (in instruction) stepBack(to intervals) (from intervals) {
	for _, i := range to {
		from = append(from, in.preimage(i)...)
	}

	return from.merge()
}

type instructions []instruction

func (ins instructions) applyAll(acc int) int {
	for _, in := range ins {
		acc = in.apply(acc)
	}

	return acc
}
