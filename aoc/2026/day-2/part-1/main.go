package main

import (
	"github.com/joaomagfreitas/coding-challenges/aoc/input"
)

func main() {
	path := "roygbv"
	pro := input.Raw()
	d := 0
	pi := 0
	wi := 0

	for wi < len(pro) {
		w := pro[wi]

		for true {
			d++
			pi++

			if pi >= len(path) {
				pi = -1
				d -= 1
				continue
			}

			p := path[pi]
			if p == w {
				break
			}
		}

		wi++
	}

	println(d)
}
