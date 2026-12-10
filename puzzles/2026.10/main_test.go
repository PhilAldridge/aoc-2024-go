package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {

	t.Run("Part 1", func(t *testing.T) {
		expected := 48384
		actual := part1("test-input.txt")
		assert.Equal(t, expected, actual)
	})

}

func TestPart2(t *testing.T) {

	t.Run("Part 2", func(t *testing.T) {
		expected := 21*16*34
		actual := part2("test-input.txt")
		assert.Equal(t, expected, actual)
	})

	t.Run("Actual", func(t *testing.T) {
		expected := 21*16*34
		actual := part2("inputlast")
		assert.Equal(t, expected, actual)
	})

}
