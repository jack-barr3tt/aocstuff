package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jack-barr3tt/aocstuff/internal/cases"
	"github.com/jack-barr3tt/aocstuff/internal/solve"
)

const userAgent = "github.com/jack-barr3tt/aocstuff"

// Config selects the Advent of Code year for commands that talk to the site.
// BaseURL overrides https://adventofcode.com when it is set.
type Config struct {
	Year    int
	BaseURL string
}

type app struct {
	registry   *solve.Registry
	year       int
	stdin      *os.File
	stdout     io.Writer
	stderr     io.Writer
	home       string
	moduleRoot string
	fetch      func(year, day int, session string) ([]byte, error)
}

// Run executes the aocstuff CLI. args are the arguments after the program name.
func Run(cfg Config, args []string) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "home directory: %v\n", err)
		return 1
	}
	return execute(app{
		registry: solve.Default,
		year:     cfg.Year,
		stdin:    os.Stdin,
		stdout:   os.Stdout,
		stderr:   os.Stderr,
		home:     home,
		fetch: func(year, day int, session string) ([]byte, error) {
			return fetchInput(nil, cfg.BaseURL, year, day, session)
		},
	}, args)
}

func (rt app) runDay(dayN, part int, caseName string) error {
	day, ok := rt.registry.Get(dayN)
	if !ok {
		return fmt.Errorf("day %d is not registered", dayN)
	}
	var input string
	if caseName == "" {
		data, err := os.ReadFile(filepath.Join(day.Dir, "input.txt"))
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		input = string(data)
	} else {
		text, err := cases.NamedInput(day.Dir, caseName)
		if err != nil {
			return err
		}
		input = text
	}
	parts, err := selectedParts(day.Solver, part)
	if err != nil {
		return err
	}
	for _, n := range parts {
		got, ok := solve.Format(day.Solver.Part(n)(string(input)))
		if !ok {
			return fmt.Errorf("part %d is not implemented", n)
		}
		fmt.Fprintln(rt.stdout, got)
	}
	return nil
}

// delegate runs the same command through the year repo, where the day packages
// are linked in. The installed aocstuff binary does not contain those packages.
func (rt app) delegate(command string, args []string) int {
	root, err := rt.findModuleRoot()
	if err != nil {
		fmt.Fprintln(rt.stderr, err)
		return 1
	}
	cmd := exec.Command("go", append([]string{"run", ".", command}, args...)...)
	cmd.Dir = root
	cmd.Stdin = rt.stdin
	cmd.Stdout = rt.stdout
	cmd.Stderr = rt.stderr
	cmd.Env = append(os.Environ(), "AOCSTUFF_INNER=1")
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		fmt.Fprintln(rt.stderr, err)
		return 1
	}
	return 0
}

func selectedParts(solver solve.Solver, part int) ([]int, error) {
	if part != 0 {
		if solver.Part(part) == nil {
			return nil, fmt.Errorf("part %d is not implemented", part)
		}
		return []int{part}, nil
	}
	var parts []int
	if solver.Part1 != nil {
		parts = append(parts, 1)
	}
	if solver.Part2 != nil {
		parts = append(parts, 2)
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("no parts are implemented")
	}
	return parts, nil
}
