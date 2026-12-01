package main

import (
	"sort"
	"strconv"

	"github.com/joaomagfreitas/coding-challenges/aoc/input"
	"github.com/joaomagfreitas/stdx/errorsx"
	"github.com/joaomagfreitas/stdx/slicesx"
)

type ctr struct {
	id    int
	value int
}

func main() {
	ls := input.Lines()

	ids := slicesx.Map(ls, func(id string) int {
		return errorsx.Must(strconv.Atoi(id))
	})

	c := map[int]int{}
	for _, id := range ids {
		if ct, ok := c[id]; ok {
			c[id] = ct + 1
			continue
		}

		c[id] = 1
	}

	ctrs := []ctr{}
	for id, ct := range c {
		ctrs = append(ctrs, ctr{id: id, value: ct})
	}

	sort.Slice(ctrs, func(i, j int) bool {
		return ctrs[i].value > ctrs[j].value
	})

	println(ctrs[0].id * ctrs[1].id * ctrs[2].id)
}
