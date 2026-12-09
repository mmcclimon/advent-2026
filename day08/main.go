package main

import (
	"fmt"
	"math"

	"github.com/mmcclimon/advent-2026/advent/assert"
)

const (
	// replace these with real values
	seed   = "abcde"
	start  = 60
	pwlen  = 8
	bignum = 100_000_000_000_000
)

func main() {
	assert.True(bignum+start+pwlen < math.MaxInt, "start within range")

	fmt.Println("part 1:", find(start))
	fmt.Println("part 2:", find(start+bignum))
}

func find(start int) string {
	var pw []byte
	for len(pw) < pwlen {
		c := findChar(start + len(pw))
		pw = append(pw, c)
	}

	return string(pw)
}

/*
thinky thoughts

              x       .                               .           v
    abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc

63rd character was added in iteration
	63 - 5 = 58 = 11th iteration, because
    66 is the 11th triangle number
		  58 (adjusted target) is 8 less than 66 (triangle)
so this is the 11th character + (66 - 58) = 19th character of the string
dceacbed

then we can iterate from the 19th character
*/

func findChar(target int) byte {
	// fmt.Println("FIND", target)
	target -= len(seed)

	// it might seem like this is worth memoizing, but it's super not.
	n, triangle := 1, 0
	for ; triangle < target; n++ {
		triangle = (n * (n + 1)) / 2
	}

	delta := triangle - target
	newTarget := n - 1 + delta

	if newTarget <= len(seed) {
		// fmt.Println("success!", string(seed[newTarget-1]))
		return seed[newTarget-1]
	}

	return findChar(newTarget)
}
