package input

import (
	"flag"
	"os"

	"github.com/joaomagfreitas/stdx/errorsx"
)

var input string

var inputFlag = flag.String("input", "", "input.txt")

func init() {
	flag.Parse()

	if len(*inputFlag) > 0 {
		input = string(errorsx.Must(os.ReadFile(*inputFlag)))
		return
	}

	if len(flag.Arg(0)) == 0 {
		input = string(errorsx.Must(os.ReadFile("input.txt")))
		return
	}

	if _, err := os.Stat(flag.Arg(0)); os.IsNotExist(err) {
		input = flag.Arg(0)
		return
	}

	input = string(errorsx.Must(os.ReadFile(flag.Arg(0))))
}
