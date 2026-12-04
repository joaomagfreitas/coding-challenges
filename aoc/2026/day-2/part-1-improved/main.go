package main

import (
	"github.com/joaomagfreitas/coding-challenges/aoc/input"
	"github.com/joaomagfreitas/stdx/slicesx"
)

const pattern = "roygbv"

type waypoint struct {
	color    rune
	position int
}

func (w1 waypoint) distanceTo(w2 waypoint) int {
	if w1.position < w2.position {
		return w2.position - w1.position
	}

	return len(pattern) - (w1.position - w2.position)
}

func main() {
	ws := slicesx.MapIndexed([]rune(pattern), func(p int, c rune) waypoint {
		return waypoint{
			color:    c,
			position: p,
		}
	})

	wsm := map[rune]waypoint{}
	for _, w := range ws {
		wsm[w.color] = w
	}

	pro := input.Raw()
	w1 := ws[0]
	d := 0

	for _, m := range pro {
		w2 := wsm[m]
		d += w1.distanceTo(w2)

		w1 = w2
	}

	println(d)
}
