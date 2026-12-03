package main

import (
	"fmt"

	"github.com/mmcclimon/advent-2026/advent/input"
)

type rowcol struct {
	r, c int
}

func main() {
	grid := make(map[rowcol]bool)

	for r, line := range input.New().EnumerateLines() {
		for c, char := range line {
			if char == '#' {
				grid[rowcol{r, c}] = true
			}
		}
	}

	// This was useful to double-check, but now I know they are, so.
	// assert.True(maxR == maxC, "non-square grid?")

	run(grid)
}

func run(grid map[rowcol]bool) {
	var total1, total2 int

	// brute force; stupid but works
	for c1 := range grid {
		for c2 := range grid {
			if c1 == c2 {
				continue
			}

			dr := c2.r - c1.r
			dc := c2.c - c1.c

			// If c1 and c2 are the "top" two corners, then these are the coordinates
			// for the "bottom" ones.
			c3 := rowcol{c2.r + dc, c2.c - dr}
			c4 := rowcol{c1.r + dc, c1.c - dr}

			if grid[c3] && grid[c4] {
				total2++

				if dr == 0 && c1.c < c2.c {
					// avoid over-counting for part 1
					total1++
				}
			}
		}
	}

	fmt.Println("part 1:", total1)

	// We quadruple-count all of part 2, but whatever, we can just adjust that because I don't feel
	// like generalizing the dupe check.
	fmt.Println("part 2:", total2/4)
}
