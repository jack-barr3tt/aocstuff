package cases_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jack-barr3tt/aocstuff/internal/cases"
	"github.com/jack-barr3tt/aocstuff/internal/solve"
	"github.com/stretchr/testify/require"
)

func TestParseCases(t *testing.T) {
	data := []byte(`
- name: grid
  input: |-
    ab
    cd
  part1: 16
- name: word
  input: obbvb
  part1: "abc"
- name: only part 2
  input: x
  part2: 9
- name: both
  input: y
  part1: 1
  part2: 2
- name: from file
  inputFile: input.txt
  part1: 3
`)
	parsed, err := cases.ParseCases(data)
	require.NoError(t, err)
	require.Len(t, parsed, 5)
	require.Equal(t, "ab\ncd", parsed[0].Input)
	require.Equal(t, p("16"), parsed[0].Part1)
	require.Nil(t, parsed[0].Part2)
	require.Equal(t, p("abc"), parsed[1].Part1)
	require.Nil(t, parsed[2].Part1)
	require.Equal(t, p("9"), parsed[2].Part2)
	require.Equal(t, p("1"), parsed[3].Part1)
	require.Equal(t, p("2"), parsed[3].Part2)
	require.Equal(t, "input.txt", parsed[4].InputFile)
}

func TestParseCasesRejectsShape(t *testing.T) {
	for _, doc := range []string{
		"- name: bare\n  part1: 1\n",
		"- name: both inputs\n  input: a\n  inputFile: b\n  part1: 1\n",
		"- name: no parts\n  input: a\n",
		"- name: empty file\n  inputFile: \"\"\n  part1: 1\n",
		"# just a comment\n",
	} {
		parsed, err := cases.ParseCases([]byte(doc))
		if strings.HasPrefix(doc, "#") {
			require.NoError(t, err)
			require.Empty(t, parsed)
			continue
		}
		require.Error(t, err)
	}
}

func TestNamedInput(t *testing.T) {
	root := t.TempDir()
	writeCase(t, root, "01", "- name: short\n  input: ab\n  part1: 2\n- name: from file\n  inputFile: sample.txt\n  part1: 4\n- name: gone\n  inputFile: nope.txt\n  part1: 1\n")
	require.NoError(t, os.WriteFile(filepath.Join(root, "01", "sample.txt"), []byte("abcd"), 0o644))
	dir := filepath.Join(root, "01")

	got, err := cases.NamedInput(dir, "short")
	require.NoError(t, err)
	require.Equal(t, "ab", got)

	got, err = cases.NamedInput(dir, "from file")
	require.NoError(t, err)
	require.Equal(t, "abcd", got)

	_, err = cases.NamedInput(dir, "gone")
	require.Error(t, err)
	require.Contains(t, err.Error(), "input file not found")

	_, err = cases.NamedInput(dir, "missing")
	require.Error(t, err)
	require.Contains(t, err.Error(), `case "missing" not found`)
}

func TestHarness(t *testing.T) {
	root := t.TempDir()
	writeCase(t, root, "01", "- name: obbvb\n  input: obbvb\n  part1: 16\n")
	part2 := false
	solve.Default.Add(1, solve.Solver{
		Part1: func(string) any { return 16 },
		Part2: func(string) any {
			part2 = true
			return 1
		},
	}, filepath.Join(root, "01"))

	writeCase(t, root, "02", "- name: file\n  inputFile: input.txt\n  part1: 6\n")
	require.NoError(t, os.WriteFile(filepath.Join(root, "02", "input.txt"), []byte("hello\n"), 0o644))
	solve.Default.Add(2, solve.Solver{
		Part1: func(input string) any { return len(input) },
	}, filepath.Join(root, "02"))

	writeCase(t, root, "03", "- name: missing\n  inputFile: nope.txt\n  part1: 1\n")
	called := false
	solve.Default.Add(3, solve.Solver{
		Part1: func(string) any {
			called = true
			return 1
		},
	}, filepath.Join(root, "03"))

	cases.TestAll(t)
	require.False(t, part2)
	require.False(t, called)
}

func TestHarnessFailure(t *testing.T) {
	if dir := os.Getenv("AOC_DIR"); dir != "" {
		failHarness(t, os.Getenv("AOC_HARNESS"), dir)
		return
	}
	assertHarnessFails(t, "mismatch", func(dir string) {
		writeCase(t, dir, "01", "- name: obbvb\n  input: obbvb\n  part1: 16\n")
	}, "want 16")
	assertHarnessFails(t, "unimplemented", func(dir string) {
		writeCase(t, dir, "01", "- name: later\n  input: x\n  part1: 1\n")
	}, "not implemented")
	assertHarnessFails(t, "unregistered", func(dir string) {
		writeCase(t, dir, "01", "- name: ok\n  input: x\n  part1: 1\n")
		for _, name := range []string{"02", "cmd"} {
			require.NoError(t, os.Mkdir(filepath.Join(dir, name), 0o755))
		}
		require.NoError(t, os.WriteFile(filepath.Join(dir, "02", "day.go"), []byte("package day02\n"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "cmd", "main.go"), []byte("package main\n"), 0o644))
	}, "not registered")
}

func assertHarnessFails(t *testing.T, kind string, setup func(string), want string) {
	t.Helper()
	dir := t.TempDir()
	setup(dir)
	cmd := exec.Command(os.Args[0], "-test.run", "^TestHarnessFailure$")
	cmd.Env = append(os.Environ(), "AOC_DIR="+dir, "AOC_HARNESS="+kind)
	out, err := cmd.CombinedOutput()
	require.Error(t, err, string(out))
	require.Contains(t, string(out), want)
}

func failHarness(t *testing.T, kind, dir string) {
	day := filepath.Join(dir, "01")
	switch kind {
	case "mismatch":
		solve.Default.Add(1, solve.Solver{Part1: func(string) any { return 15 }}, day)
	case "unimplemented":
		solve.Default.Add(1, solve.Solver{Part1: func(string) any { return nil }}, day)
	case "unregistered":
		solve.Default.Add(1, solve.Solver{Part1: func(string) any { return 1 }}, day)
	default:
		require.Failf(t, "unknown harness case", "%s", kind)
	}
	cases.TestAll(t)
}

func writeCase(t *testing.T, root, day, yaml string) {
	t.Helper()
	dir := filepath.Join(root, day)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cases.yaml"), []byte(yaml), 0o644))
}

func p(s string) *string { return &s }
