package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/mmcclimon/advent-2026/advent/input"
	"github.com/mmcclimon/advent-2026/advent/mathx"
)

func main() {
	total := 0
	sb := new(strings.Builder)

	for line := range input.New().Lines() {
		total += solve(line)
		sb.WriteString(line)
	}

	fmt.Println("part 1:", total)
	fmt.Println("part 2:", solve(sb.String()))
}

func solve(line string) int {
SEQLEN:
	for size := 1; size <= len(line); size++ {
		seq := bytes.Repeat([]byte{'?'}, size)

		for i, c := range line {
			pos := mathx.Mod(i, len(seq))

			switch {
			case seq[pos] == '?' && c != '?':
				seq[pos] = byte(c)

			case byte(c) != '?' && byte(c) != seq[pos]:
				// fmt.Printf("  mismatch, seq=%s, i=%d,, c=%c\n", string(seq), i, c)
				continue SEQLEN
			}
		}

		return len(seq)
	}

	panic("impossible?")
}
