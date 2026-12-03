// Command aocstuff is the Advent of Code CLI.
package main

import (
	"os"

	"github.com/jack-barr3tt/aocstuff"
)

func main() {
	os.Exit(aocstuff.Run(aocstuff.Config{}, os.Args[1:]))
}
