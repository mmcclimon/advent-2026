package main

import (
	"fmt"

	"github.com/mmcclimon/advent-2026/advent/assert"
	"github.com/mmcclimon/advent-2026/advent/input"
)

type rowcol struct {
	r, c int
}

func main() {
	grid := make(map[rowcol]bool)
	var maxR, maxC int

	for r, line := range input.New().EnumerateLines() {
		for c, char := range line {
			grid[rowcol{r, c}] = char == '#'
			maxC = c
		}
		maxR = r
	}

	assert.True(maxR == maxC, "non-square grid?")

	fmt.Println("part 1:", part1(grid, maxR))
	fmt.Println("part 2:", part2(grid, maxR))
}

func part1(grid map[rowcol]bool, maxSize int) int {
	total := 0

	for r := range maxSize {
		for c := range maxSize {
			ul := rowcol{r, c}
			if !grid[ul] {
				continue
			}

		SIZE:
			for size := 1; c+size <= maxSize; size++ {
				corners := squareCoords(ul, size)

				for _, corner := range corners {
					if !grid[corner] {
						continue SIZE
					}
				}

				// fmt.Printf("found at %v, size %d, check %v\n", ul, size, corners)
				total++
			}
		}
	}

	return total
}

func part2(grid map[rowcol]bool, maxSize int) int {
	return 0
}

func squareCoords(rc rowcol, size int) []rowcol {
	return []rowcol{
		{rc.r, rc.c + size},        // top right
		{rc.r + size, rc.c},        // bot left
		{rc.r + size, rc.c + size}, // bot right
	}
}
