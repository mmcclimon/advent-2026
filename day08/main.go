package main

import (
	"fmt"
	"slices"
)

const (
	// replace these with real values
	seed  = "abcde"
	start = 60
	pwlen = 8
)

func main() {
	s := []byte(seed)
	for i := 0; len(s) < start+pwlen; i++ {
		xlen := i + 1
		extension := slices.Clone(s[i : i+xlen])
		slices.Reverse(extension)
		// fmt.Printf("step %d: i=%d, xlen=%d, ext=%s, s=%s\n", i+1, i, xlen, string(extension), string(s))
		s = append(s, extension...)
	}

	fmt.Println("part 1:", string(s[start-1:start-1+pwlen]))
}
