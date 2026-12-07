package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {

	t.Run("Part 1", func(t *testing.T) {
		expected := "10185,13797"
		actual := part1("test-input.txt")
		assert.Equal(t, expected, actual)
	})



	t.Run("Actual", func(t *testing.T) {
		expected := "10185,13797"
		actual := part2("input.txt")
		assert.Equal(t, expected, actual)
	})

}
