package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mmcclimon/advent-2026/advent/input"
	"github.com/mmcclimon/advent-2026/advent/mathx"
)

func main() {
	dirs := strings.TrimSpace(input.New().Slurp())

	fmt.Println("part 1:", part1(dirs))
	fmt.Println("part 2:", part2(dirs))
}

func part1(dirs string) int {
	pos := 'r'
	total := 0

	for _, next := range dirs {
		total += distFor(pos, next)
		pos = next
	}

	return total
}

func part2(dirs string) int {
	counts := make(map[rune]int, len(gamut))
	for _, c := range dirs {
		counts[c]++
	}

	pos := 'r'
	total := 0

	for len(counts) > 0 {
		opts := bestOptions(byte(pos), counts)
		next := rune(opts[0])

		total += distFor(pos, next)
		counts[next]--
		if counts[next] == 0 {
			delete(counts, next)
		}

		pos = next
	}

	return total
}

func bestOptions(c byte, counts map[rune]int) string {
	// rotate so the current position is at the end, then reverse it.
	rota := []byte("roygbv")
	for rota[5] != c {
		rota = append(rota[1:], rota[0])
	}

	slices.Reverse(rota)

	// ...and delete any irrelevant letters
	rota = slices.DeleteFunc(rota, func(c byte) bool {
		return counts[rune(c)] == 0
	})

	return string(rota)
}

var gamut = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func distFor(cur, next rune) int {
	dist := mathx.Mod(gamut[next]-gamut[cur], 6)
	if dist == 0 {
		return 6
	}

	return dist
}
