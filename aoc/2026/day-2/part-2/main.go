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

	pro := []rune(input.Raw())
	prom := map[rune]int{}
	for _, w := range pro {
		if c, ok := prom[w]; ok {
			prom[w] = c + 1
			continue
		}

		prom[w] = 1
	}

	d := 0
	w := 'r'

	for len(prom) > 0 {
		bd := 0
		bw := w

		for _, p := range pattern {
			if _, ok := prom[p]; !ok {
				continue
			}

			if wd := wsm[w].distanceTo(wsm[p]); wd > bd {
				bd = wd
				bw = p
			}

		}

		d += bd + ((prom[bw] - 1) * len(pattern))
		w = bw
		delete(prom, w)
	}

	println(d)
}
