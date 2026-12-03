// Package aocstuff is a reusable Advent of Code harness.
//
// A year repo registers each day with [MustRegister], commits a cases.yaml
// next to that package, and links the days into a short main that calls [Run].
package aocstuff

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jack-barr3tt/aocstuff/internal/cases"
	"github.com/jack-barr3tt/aocstuff/internal/cli"
	"github.com/jack-barr3tt/aocstuff/internal/solve"
)

// Part solves one half of a day. A nil Part is not written yet.
// A non-nil Part that returns a nil result is also not written yet.
// A numeric zero is a real answer.
type Part = solve.Part

// Solver is the pair of parts for one day.
type Solver = solve.Solver

// Config selects the Advent of Code year for commands that talk to the site.
type Config = cli.Config

// MustRegister records a day. It uses the caller's source file to find the
// day directory, so input files and cases.yaml resolve no matter the working
// directory. It panics if the day number is already registered.
func MustRegister(number int, solver Solver) {
	_, file, _, ok := runtime.Caller(1)
	if !ok {
		panic("aocstuff: MustRegister cannot locate the caller")
	}
	solve.Default.Add(number, solver, filepath.Dir(file))
}

// Run executes the aocstuff CLI. args are the arguments after the program name.
func Run(cfg Config, args []string) int {
	return cli.Run(cfg, args)
}

// TestAll runs every registered day's cases.yaml.
func TestAll(t *testing.T) {
	t.Helper()
	cases.TestAll(t)
}
