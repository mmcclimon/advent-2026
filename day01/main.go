package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/mmcclimon/advent-2026/advent/assert"
	"github.com/mmcclimon/advent-2026/advent/input"
)

func main() {
	counts := make(map[int]int)
	for n := range input.New().Ints() {
		counts[n]++
	}

	n := len(counts)
	assert.True(n >= 3, "have enough ids")

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		return -cmp.Compare(counts[a], counts[b])
	})

	fmt.Println("part 1:", ids[0]*ids[1]*ids[2])
	fmt.Println("part 2:", ids[n-1]*ids[n-2]*ids[n-3])
}
