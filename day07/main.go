package main

import (
	"fmt"
	"strings"

	"github.com/mmcclimon/advent-2026/advent/assert"
	"github.com/mmcclimon/advent-2026/advent/conv"
	"github.com/mmcclimon/advent-2026/advent/input"
)

type coord struct {
	id       string
	raw      string
	resolved bool
	x        int
	y        int
}

func main() {
	m := make(map[string]*coord)

	for line := range input.New().Lines() {
		id, rest, ok := strings.Cut(line, " is ")
		assert.True(ok, "nonsensical line")

		m[id] = &coord{id: id, raw: rest}
		fmt.Println(id)
	}

	return

	// x, y := m["SHOVEL"].resolve(m)
	// fmt.Printf("part 1: %d,%d\n", x, y)

	x, y := m["X"].resolve(m)
	fmt.Printf("part 2: %d,%d\n", x, y)
}

func (c *coord) resolve(m map[string]*coord) (int, int) {
	fmt.Println("RESOLVE", c.id)
	if c.resolved {
		// we're done, maybe this returns (x, y)
		return c.x, c.y
	}

	if s, ok := strings.CutPrefix(c.raw, "at "); ok {
		l, r, _ := strings.Cut(s, ",")
		c.x = conv.Atoi(l)
		c.y = conv.Atoi(r)
		c.resolved = true
		return c.x, c.y
	}

	if s, ok := strings.CutPrefix(c.raw, "between "); ok {
		l, r, _ := strings.Cut(s, " and ")
		ax, ay := m[l].resolve(m)
		bx, by := m[r].resolve(m)
		c.x = (ax + bx) / 2
		c.y = (ay + by) / 2
		c.resolved = true
		return c.x, c.y
	}

	// relative case
	s, other, ok := strings.Cut(c.raw, " from ")
	assert.True(ok, "relative case")
	l, r, _ := strings.Cut(s, ",")
	ax, ay := m[other].resolve(m)
	c.x = ax + conv.Atoi(l)
	c.y = ay + conv.Atoi(r)
	c.resolved = true
	return c.x, c.y
}
