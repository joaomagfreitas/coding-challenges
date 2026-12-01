package input

import (
	"bufio"
	"strings"
)

func Lines() []string {
	sc := bufio.NewScanner(strings.NewReader(input))

	var ls []string
	for sc.Scan() {
		ls = append(ls, sc.Text())
	}

	return ls
}
