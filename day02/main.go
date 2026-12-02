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
		next := bestOption(pos, counts)
		total += distFor(pos, next)

		pos = next
		counts[next]--
		if counts[next] == 0 {
			delete(counts, next)
		}
	}

	return total
}

func bestOption(c rune, counts map[rune]int) rune {
	rota := []rune("vbgyor") // NB reversed

	// ensure the current position is first
	idx := slices.Index(rota, c)
	rota = append(rota[idx:], rota[0:idx]...)

	for _, c := range rota {
		if counts[c] > 0 {
			return c
		}
	}

	panic("unreachable")
}

// Look, I know I could just use strings.IndexRune and it doesn't matter at all,
// but it makes me feel icky to do all those string looksups when we already know
// the answer.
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
