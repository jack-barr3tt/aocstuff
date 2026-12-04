package cli

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/alecthomas/kong"
)

const description = `Advent of Code runner for a year repo.

The session cookie is read from a prompt or from AOC_SESSION in ~/.config/aocstuff/.env, never from an argument.`

type grammar struct {
	Init    initCmd    `cmd:"" help:"Create a sibling advent-of-code-<year> repo with a day 1 stub."`
	Day     dayCmd     `cmd:"" help:"Add the next day, or the day you name, and download its input."`
	Run     runCmd     `cmd:"" help:"Print the implemented parts for a registered day, using that day's input.txt or a named case."`
	Fetch   fetchCmd   `cmd:"" help:"Download the puzzle input."`
	Session sessionCmd `cmd:"" help:"Save a new session cookie."`
}

type yearArg int

func (y yearArg) Validate() error {
	if y < 2015 || y > 2100 {
		return fmt.Errorf("year must be a number from 2015 to 2100")
	}
	return nil
}

type dayArg int

func (d dayArg) Validate() error {
	if d < 1 || d > 25 {
		return fmt.Errorf("day must be a number from 1 to 25")
	}
	return nil
}

type initCmd struct {
	Year yearArg `arg:"" help:"Year from 2015 to 2100."`
	Dir  string  `help:"Directory to create."`
}

func (c *initCmd) Run(rt *app) error {
	return rt.initYear(int(c.Year), c.Dir)
}

type dayCmd struct {
	Day int `arg:"" optional:"" help:"Day from 1 to 25. Defaults to the next day."`
}

func (c *dayCmd) Validate() error {
	if c.Day != 0 && (c.Day < 1 || c.Day > 25) {
		return fmt.Errorf("day must be a number from 1 to 25")
	}
	return nil
}

func (c *dayCmd) Run(rt *app) error {
	return rt.addDay(c.Day)
}

type runCmd struct {
	Day  dayArg `arg:"" help:"Day from 1 to 25."`
	Part int    `help:"Run only this part (1 or 2)."`
	Case string `help:"Run this named case from cases.yaml instead of input.txt."`
}

func (c *runCmd) Validate() error {
	if c.Part != 0 && c.Part != 1 && c.Part != 2 {
		return fmt.Errorf("--part must be 1 or 2")
	}
	return nil
}

func (c *runCmd) Run(rt *app) error {
	if len(rt.registry.Snapshot()) == 0 && os.Getenv("AOCSTUFF_INNER") == "" {
		args := []string{strconv.Itoa(int(c.Day))}
		if c.Part != 0 {
			args = append(args, "--part", strconv.Itoa(c.Part))
		}
		if c.Case != "" {
			args = append(args, "--case", c.Case)
		}
		if code := rt.delegate("run", args); code != 0 {
			return exitStatus(code)
		}
		return nil
	}
	return rt.runDay(int(c.Day), c.Part, c.Case)
}

type fetchCmd struct {
	Day   dayArg `arg:"" help:"Day from 1 to 25."`
	Force bool   `help:"Overwrite an existing input.txt."`
}

func (c *fetchCmd) Run(rt *app) error {
	return rt.fetchDay(int(c.Day), c.Force)
}

type sessionCmd struct {
	Cookie string `arg:"" optional:"" hidden:""`
}

func (c *sessionCmd) Run(rt *app) error {
	if c.Cookie != "" {
		fmt.Fprintln(rt.stderr, "usage: aocstuff session")
		fmt.Fprintln(rt.stderr, "the session cookie is read from the terminal, not from an argument")
		return exitStatus(2)
	}
	if _, err := rt.promptAndSave(); err != nil {
		if errors.Is(err, errNotTerminal) {
			return errors.New("aocstuff session needs a terminal")
		}
		return fmt.Errorf("session: %w", err)
	}
	fmt.Fprintln(rt.stdout, "saved session")
	return nil
}

type exitStatus int

func (s exitStatus) Error() string { return "" }
func (s exitStatus) ExitCode() int { return int(s) }

func execute(rt app, args []string) int {
	exited := false
	code := 0
	parser, err := kong.New(&grammar{},
		kong.Name("aocstuff"),
		kong.Description(description),
		kong.Writers(rt.stdout, rt.stderr),
		kong.Exit(func(status int) {
			exited = true
			code = status
		}),
		kong.UsageOnError(),
	)
	if err != nil {
		fmt.Fprintln(rt.stderr, err)
		return 1
	}
	ctx, err := parser.Parse(args)
	if exited {
		return code
	}
	if err != nil {
		parser.FatalIfErrorf(err)
		if code == 80 {
			return 2
		}
		if code != 0 {
			return code
		}
		return 2
	}
	if err := ctx.Run(&rt); err != nil {
		var status exitStatus
		if errors.As(err, &status) {
			return int(status)
		}
		fmt.Fprintln(rt.stderr, err)
		return 1
	}
	return 0
}
