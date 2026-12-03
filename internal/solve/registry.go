// Package solve stores the day solvers registered by a year repo.
package solve

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
)

// Part solves one half of a day. A nil Part is not written yet.
// A non-nil Part that returns a nil result is also not written yet.
// A numeric zero is a real answer.
type Part func(input string) any

// Solver is the pair of parts for one day.
type Solver struct {
	Part1 Part
	Part2 Part
}

// Day is a registered solution and the directory it was registered from.
type Day struct {
	Number int
	Dir    string
	Solver Solver
}

// Registry is the set of days linked into one program.
type Registry struct {
	mu   sync.Mutex
	days []Day
}

// Default is the registry used by the CLI and the test harness.
var Default = &Registry{}

// Add records a day. It panics if the day number is already registered.
func (r *Registry) Add(number int, solver Solver, dir string) {
	if number < 1 {
		panic(fmt.Sprintf("aocstuff: day number %d is out of range", number))
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, day := range r.days {
		if day.Number == number {
			panic(fmt.Sprintf("aocstuff: day %d is already registered", number))
		}
	}
	r.days = append(r.days, Day{Number: number, Dir: dir, Solver: solver})
}

// Snapshot returns the registered days in day-number order.
func (r *Registry) Snapshot() []Day {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]Day(nil), r.days...)
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}

// Get returns the day with the given number.
func (r *Registry) Get(number int) (Day, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, day := range r.days {
		if day.Number == number {
			return day, true
		}
	}
	return Day{}, false
}

// Part returns the function for part 1 or part 2.
func (s Solver) Part(n int) Part {
	switch n {
	case 1:
		return s.Part1
	case 2:
		return s.Part2
	default:
		return nil
	}
}

// Format renders a part result for comparison and printing.
// The boolean is false when the result is nil.
func Format(v any) (string, bool) {
	if v == nil {
		return "", false
	}
	return fmt.Sprint(v), true
}

// DayNumber reports n when name is a numbered day directory such as "01".
func DayNumber(name string) (int, bool) {
	if name == "" {
		return 0, false
	}
	for _, r := range name {
		if r < '0' || r > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(name)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}
