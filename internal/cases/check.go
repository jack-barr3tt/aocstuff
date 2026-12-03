package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jack-barr3tt/aocstuff/internal/solve"
)

type outcome int

const (
	outcomePass outcome = iota
	outcomeFail
	outcomeSkip
)

func evalExample(dir string, solver solve.Solver, ex Example) (outcome, string) {
	input, ok, err := ex.loadInput(dir)
	if err != nil {
		return outcomeFail, err.Error()
	}
	if !ok {
		return outcomeSkip, fmt.Sprintf("%s: input file not found", ex.Name)
	}
	for _, part := range []struct {
		n    int
		want *string
	}{
		{1, ex.Part1},
		{2, ex.Part2},
	} {
		if part.want == nil {
			continue
		}
		fn := solver.Part(part.n)
		if fn == nil {
			return outcomeFail, fmt.Sprintf("%s: part %d is not implemented", ex.Name, part.n)
		}
		got, ok := solve.Format(fn(input))
		if !ok {
			return outcomeFail, fmt.Sprintf("%s: part %d is not implemented", ex.Name, part.n)
		}
		if got != *part.want {
			return outcomeFail, fmt.Sprintf("%s: part %d = %s, want %s", ex.Name, part.n, got, *part.want)
		}
	}
	return outcomePass, ""
}

// TestAll runs every registered day's cases.yaml.
// A numbered directory that contains Go files and was not registered fails the test.
func TestAll(t *testing.T) {
	t.Helper()
	days := solve.Default.Snapshot()
	if len(days) == 0 {
		t.Fatal("no days registered")
	}
	roots := map[string][]solve.Day{}
	for _, day := range days {
		root := filepath.Dir(day.Dir)
		roots[root] = append(roots[root], day)
	}
	for root, registered := range roots {
		missing, err := unregisteredDays(root, registered)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range missing {
			t.Errorf("%s: day %d has Go files and is not registered", root, n)
		}
	}
	for _, day := range days {
		t.Run(fmt.Sprintf("day%02d", day.Number), func(t *testing.T) {
			path := filepath.Join(day.Dir, "cases.yaml")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
			cases, err := ParseCases(data)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			for _, ex := range cases {
				t.Run(ex.Name, func(t *testing.T) {
					outcome, msg := evalExample(day.Dir, day.Solver, ex)
					switch outcome {
					case outcomeSkip:
						t.Skip(msg)
					case outcomeFail:
						t.Error(msg)
					}
				})
			}
		})
	}
}

func unregisteredDays(root string, registered []solve.Day) ([]int, error) {
	known := map[int]struct{}{}
	for _, day := range registered {
		known[day.Number] = struct{}{}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var missing []int
	for _, entry := range entries {
		n, ok := solve.DayNumber(entry.Name())
		if !entry.IsDir() || !ok {
			continue
		}
		hasGo, err := dirHasGo(filepath.Join(root, entry.Name()))
		if err != nil {
			return nil, err
		}
		if !hasGo {
			continue
		}
		if _, ok := known[n]; !ok {
			missing = append(missing, n)
		}
	}
	return missing, nil
}

func dirHasGo(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			return true, nil
		}
	}
	return false, nil
}
