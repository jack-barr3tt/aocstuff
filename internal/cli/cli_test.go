package cli_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/creack/pty"
	"github.com/jack-barr3tt/aocstuff/internal/cases"
	"github.com/jack-barr3tt/aocstuff/internal/cli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunCommand(t *testing.T) {
	root := t.TempDir()
	writeRunRepo(t, root)
	t.Chdir(root)
	finish := capture(t)

	code := cli.Run(cli.Config{}, []string{"run", "2", "--part", "1"})
	stdout, stderr := finish()
	require.Zero(t, code, stderr)
	require.Equal(t, "2\n", stdout)

	finish = capture(t)
	code = cli.Run(cli.Config{}, []string{"run", "--part", "2", "02"})
	stdout, stderr = finish()
	require.Zero(t, code, stderr)
	require.Equal(t, "hi\n", stdout)
}

func TestRunNamedCase(t *testing.T) {
	root := t.TempDir()
	writeRunRepo(t, root)
	t.Chdir(root)

	finish := capture(t)
	code := cli.Run(cli.Config{}, []string{"run", "2", "--case", "short", "--part", "1"})
	stdout, stderr := finish()
	require.Zero(t, code, stderr)
	require.Equal(t, "2\n", stdout)

	finish = capture(t)
	code = cli.Run(cli.Config{}, []string{"run", "2", "--case", "from file"})
	stdout, stderr = finish()
	require.Zero(t, code, stderr)
	require.Equal(t, "4\nabcd\n", stdout)

	finish = capture(t)
	code = cli.Run(cli.Config{}, []string{"run", "2", "--case", "missing"})
	_, stderr = finish()
	require.NotZero(t, code)
	require.Contains(t, stderr, `case "missing" not found`)
}

func TestRunSkipsUnimplementedPart(t *testing.T) {
	root := t.TempDir()
	writeRunRepo(t, root)
	t.Chdir(root)
	finish := capture(t)

	code := cli.Run(cli.Config{}, []string{"run", "1"})
	stdout, stderr := finish()
	require.Zero(t, code, stderr)
	require.Equal(t, "4\n", stdout)

	finish = capture(t)
	code = cli.Run(cli.Config{}, []string{"run", "1", "--part", "2"})
	_, stderr = finish()
	require.NotZero(t, code)
	require.Contains(t, stderr, "not implemented")
}

func TestFetchWritesInput(t *testing.T) {
	var cookies, agents []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies = append(cookies, r.Header.Get("Cookie"))
		agents = append(agents, r.Header.Get("User-Agent"))
		if r.URL.Path != "/2026/day/2/input" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("payload\n"))
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	writeModule(t, root, "module example.com/advent-of-code-2026\n\ngo 1.27.4\n")
	t.Chdir(root)
	home := useHome(t)
	writeSession(t, home, "stored-session")
	cfg := cli.Config{Year: 2026, BaseURL: srv.URL}
	finish := capture(t)

	code := cli.Run(cfg, []string{"fetch", "2"})
	stdout, stderr := finish()
	require.Zero(t, code, stderr)
	body, err := os.ReadFile(filepath.Join(root, "02", "input.txt"))
	require.NoError(t, err)
	require.Equal(t, "payload\n", string(body))
	require.Equal(t, []string{"session=stored-session"}, cookies)
	require.Equal(t, []string{"github.com/jack-barr3tt/aocstuff"}, agents)
	require.NotContains(t, stdout+stderr, "stored-session")

	finish = capture(t)
	code = cli.Run(cfg, []string{"fetch", "2"})
	_, stderr = finish()
	require.NotZero(t, code, stderr)

	finish = capture(t)
	code = cli.Run(cfg, []string{"fetch", "2", "--force"})
	_, stderr = finish()
	require.Zero(t, code, stderr)
}

func TestFetchRepromptsWhenSessionExpires(t *testing.T) {
	var cookies []string
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		cookies = append(cookies, r.Header.Get("Cookie"))
		if calls == 1 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Please log in to get your puzzle input.\n"))
			return
		}
		_, _ = w.Write([]byte("fresh\n"))
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	writeModule(t, root, "module example.com/advent-of-code-2026\n\ngo 1.27.4\n")
	t.Chdir(root)
	home := useHome(t)
	writeSession(t, home, "expired-session")
	withTerminal(t, "new-session\n")
	finish := capture(t)

	code := cli.Run(cli.Config{Year: 2026, BaseURL: srv.URL}, []string{"fetch", "3"})
	stdout, stderr := finish()
	require.Zero(t, code, stderr)
	require.NotContains(t, stdout+stderr, "expired-session")
	require.NotContains(t, stdout+stderr, "new-session")
	require.Contains(t, stderr, "session expired")
	require.Equal(t, []string{"session=expired-session", "session=new-session"}, cookies)
	require.Equal(t, "new-session", readSession(t, home))
	body, err := os.ReadFile(filepath.Join(root, "03", "input.txt"))
	require.NoError(t, err)
	require.Equal(t, "fresh\n", string(body))
}

func TestFetchNotFoundKeepsSession(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	writeModule(t, root, "module example.com/advent-of-code-2026\n\ngo 1.27.4\n")
	t.Chdir(root)
	home := useHome(t)
	writeSession(t, home, "kept-session")
	finish := capture(t)

	code := cli.Run(cli.Config{Year: 2026, BaseURL: srv.URL}, []string{"fetch", "1"})
	_, stderr := finish()
	require.NotZero(t, code)
	require.Contains(t, stderr, "not available")
	require.Equal(t, "kept-session", readSession(t, home))
}

func TestFetchNeedsTerminalWhenSessionMissing(t *testing.T) {
	root := t.TempDir()
	writeModule(t, root, "module example.com/advent-of-code-2026\n\ngo 1.27.4\n")
	t.Chdir(root)
	useHome(t)
	finish := capture(t)

	code := cli.Run(cli.Config{Year: 2026}, []string{"fetch", "1"})
	_, stderr := finish()
	require.NotZero(t, code)
	require.Contains(t, stderr, "aocstuff session")
}

func TestSessionCommand(t *testing.T) {
	home := useHome(t)
	withTerminal(t, "  hidden-cookie \n")
	finish := capture(t)

	code := cli.Run(cli.Config{}, []string{"session"})
	stdout, stderr := finish()
	require.Zero(t, code, stderr)
	require.NotContains(t, stdout+stderr, "hidden-cookie")
	require.Equal(t, "hidden-cookie", readSession(t, home))
	path := sessionPath(home)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	dirInfo, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())

	finish = capture(t)
	code = cli.Run(cli.Config{}, []string{"session", "hidden-cookie"})
	stdout, stderr = finish()
	require.NotZero(t, code)
	require.NotContains(t, stdout+stderr, "hidden-cookie")
}

func TestInitWritesYearRepo(t *testing.T) {
	parent := t.TempDir()
	module := filepath.Join(parent, "advent-of-code-2026")
	require.NoError(t, os.Mkdir(module, 0o755))
	writeModule(t, module, "module github.com/jack-barr3tt/advent-of-code-2026\n\ngo 1.27.4\n")
	t.Chdir(module)
	finish := capture(t)

	code := cli.Run(cli.Config{}, []string{"init", "2027"})
	_, stderr := finish()
	require.Zero(t, code, stderr)
	dest := filepath.Join(parent, "advent-of-code-2027")
	for _, name := range []string{".gitignore", "go.mod", "main.go", "harness_test.go", "01/day.go", "01/cases.yaml"} {
		assert.FileExists(t, filepath.Join(dest, name))
	}
	mod, err := os.ReadFile(filepath.Join(dest, "go.mod"))
	require.NoError(t, err)
	text := string(mod)
	require.Contains(t, text, "module github.com/jack-barr3tt/advent-of-code-2027\n")
	rel := replacePath(t, text)
	target := rel
	if !filepath.IsAbs(target) {
		target = filepath.Join(dest, rel)
	}
	replaced, err := os.ReadFile(filepath.Join(target, "go.mod"))
	require.NoError(t, err, text)
	require.Contains(t, string(replaced), "module github.com/jack-barr3tt/aocstuff\n")
	mainSrc, err := os.ReadFile(filepath.Join(dest, "main.go"))
	require.NoError(t, err)
	require.Contains(t, string(mainSrc), `_ "github.com/jack-barr3tt/advent-of-code-2027/01"`)
	require.Contains(t, string(mainSrc), "Year: 2027")
	daySrc, err := os.ReadFile(filepath.Join(dest, "01", "day.go"))
	require.NoError(t, err)
	require.Contains(t, string(daySrc), "package day01")
	require.Contains(t, string(daySrc), "MustRegister(1,")
	data, err := os.ReadFile(filepath.Join(dest, "01", "cases.yaml"))
	require.NoError(t, err)
	parsed, err := cases.ParseCases(data)
	require.NoError(t, err)
	require.Empty(t, parsed)

	finish = capture(t)
	code = cli.Run(cli.Config{}, []string{"init", "2027"})
	_, stderr = finish()
	require.NotZero(t, code, stderr)
}

func TestDayAddsNextDayAndDownloadsInput(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.Path + " " + r.Header.Get("Cookie")
		if r.URL.Path != "/2026/day/3/input" || r.Header.Get("Cookie") != "session=stored-session" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("puzzle\n"))
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	writeStubYear(t, root)
	for _, name := range []string{"01", "02"} {
		require.NoError(t, os.Mkdir(filepath.Join(root, name), 0o755))
	}
	t.Chdir(root)
	home := useHome(t)
	writeSession(t, home, "stored-session")
	finish := capture(t)

	code := cli.Run(cli.Config{Year: 2026, BaseURL: srv.URL}, []string{"day"})
	_, stderr := finish()
	require.Zero(t, code, "%s\n%s", stderr, got)
	mainSrc, err := os.ReadFile(filepath.Join(root, "main.go"))
	require.NoError(t, err)
	require.Contains(t, string(mainSrc), `_ "example.com/advent-of-code-2026/03"`)
	daySrc, err := os.ReadFile(filepath.Join(root, "03", "day.go"))
	require.NoError(t, err)
	require.Contains(t, string(daySrc), "package day03")
	require.Contains(t, string(daySrc), "MustRegister(3,")
	input, err := os.ReadFile(filepath.Join(root, "03", "input.txt"))
	require.NoError(t, err)
	require.Equal(t, "puzzle\n", string(input))

	finish = capture(t)
	code = cli.Run(cli.Config{Year: 2026, BaseURL: srv.URL}, []string{"day", "3"})
	_, stderr = finish()
	require.NotZero(t, code, stderr)
}

func TestDayKeepsFilesWhenInputIsUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	t.Cleanup(srv.Close)

	root := t.TempDir()
	writeStubYear(t, root)
	t.Chdir(root)
	home := useHome(t)
	writeSession(t, home, "stored-session")
	finish := capture(t)

	code := cli.Run(cli.Config{Year: 2026, BaseURL: srv.URL}, []string{"day", "1"})
	_, stderr := finish()
	require.NotZero(t, code)
	require.Contains(t, stderr, "not available")
	require.FileExists(t, filepath.Join(root, "01", "day.go"))
	require.NoFileExists(t, filepath.Join(root, "01", "input.txt"))
}

func writeRunRepo(t *testing.T, root string) {
	t.Helper()
	aoc := repoRoot(t)
	writeModule(t, root, "module example.com/advent-of-code-2026\n\ngo 1.27.4\n\nrequire github.com/jack-barr3tt/aocstuff v0.0.0\n\nreplace github.com/jack-barr3tt/aocstuff => "+filepath.ToSlash(aoc)+"\n")
	mainSrc := `package main

import (
	"os"

	"github.com/jack-barr3tt/aocstuff"
	_ "example.com/advent-of-code-2026/01"
	_ "example.com/advent-of-code-2026/02"
)

func main() {
	os.Exit(aocstuff.Run(aocstuff.Config{}, os.Args[1:]))
}
`
	day1 := `package day01

import "github.com/jack-barr3tt/aocstuff"

func part1(input string) any { return len(input) }

func init() {
	aocstuff.MustRegister(1, aocstuff.Solver{Part1: part1})
}
`
	day2 := `package day02

import "github.com/jack-barr3tt/aocstuff"

func part1(input string) any { return len(input) }
func part2(input string) any { return input }

func init() {
	aocstuff.MustRegister(2, aocstuff.Solver{Part1: part1, Part2: part2})
}
`
	files := map[string]string{
		"main.go":       mainSrc,
		"01/day.go":     day1,
		"01/input.txt":  "hihi",
		"02/day.go":     day2,
		"02/input.txt":  "hi",
		"02/sample.txt": "abcd",
		"02/cases.yaml": "- name: short\n  input: ab\n  part1: 2\n- name: from file\n  inputFile: sample.txt\n  part1: 4\n  part2: abcd\n",
	}
	for name, contents := range files {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(contents), 0o644))
	}
	tidy(t, root)
}

func tidy(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func writeStubYear(t *testing.T, root string) {
	t.Helper()
	writeModule(t, root, "module example.com/advent-of-code-2026\n\ngo 1.27.4\n")
	mainSrc := `package main

import (
	"os"

	"github.com/jack-barr3tt/aocstuff"
	_ "example.com/advent-of-code-2026/01"
	_ "example.com/advent-of-code-2026/02"
)

func main() {
	os.Exit(aocstuff.Run(aocstuff.Config{Year: 2026}, os.Args[1:]))
}
`
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(mainSrc), 0o644))
}

func writeModule(t *testing.T, root, goMod string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(root, 0o755))
	if goMod == "" {
		return
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte(goMod), 0o644))
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent)
		dir = parent
	}
}

func useHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return home
}

func sessionPath(home string) string {
	return filepath.Join(home, ".config", "aocstuff", ".env")
}

func writeSession(t *testing.T, home, secret string) {
	t.Helper()
	path := sessionPath(home)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("AOC_SESSION="+secret+"\n"), 0o600))
}

func readSession(t *testing.T, home string) string {
	t.Helper()
	data, err := os.ReadFile(sessionPath(home))
	require.NoError(t, err)
	for _, line := range strings.Split(string(data), "\n") {
		if value, ok := strings.CutPrefix(line, "AOC_SESSION="); ok {
			return strings.Trim(value, `"`)
		}
	}
	require.Failf(t, "session file", "%s", data)
	return ""
}

func replacePath(t *testing.T, goMod string) string {
	t.Helper()
	for _, line := range strings.Split(goMod, "\n") {
		const prefix = "replace github.com/jack-barr3tt/aocstuff => "
		if value, ok := strings.CutPrefix(line, prefix); ok {
			return strings.TrimSpace(value)
		}
	}
	require.Failf(t, "go.mod has no replace", "%s", goMod)
	return ""
}

func withTerminal(t *testing.T, input string) {
	t.Helper()
	master, slave, err := pty.Open()
	require.NoError(t, err)
	_, err = io.WriteString(master, input)
	require.NoError(t, err)
	old := os.Stdin
	os.Stdin = slave
	t.Cleanup(func() {
		os.Stdin = old
		master.Close()
		slave.Close()
	})
}

func capture(t *testing.T) func() (string, string) {
	t.Helper()
	outR, outW, err := os.Pipe()
	require.NoError(t, err)
	errR, errW, err := os.Pipe()
	require.NoError(t, err)
	oldOut, oldErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	var outBuf, errBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&outBuf, outR)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&errBuf, errR)
	}()
	var once sync.Once
	var stdout, stderr string
	finish := func() (string, string) {
		once.Do(func() {
			outW.Close()
			errW.Close()
			os.Stdout, os.Stderr = oldOut, oldErr
			wg.Wait()
			stdout = outBuf.String()
			stderr = errBuf.String()
		})
		return stdout, stderr
	}
	t.Cleanup(func() { finish() })
	return finish
}
