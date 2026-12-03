package cli

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"text/template"

	"github.com/jack-barr3tt/aocstuff/internal/solve"
)

//go:embed templates
var templates embed.FS

const aocstuffModule = "github.com/jack-barr3tt/aocstuff"

var goModTidy = func(dir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return err
		}
		return fmt.Errorf("%s", msg)
	}
	return nil
}

var aocstuffDep = defaultAocstuffDep

func (rt app) initYear(year int, dirFlag string) error {
	var err error
	root, rootErr := rt.findModuleRoot()
	currentModule := ""
	if rootErr == nil {
		currentModule, _ = readModulePath(root)
	}
	dest := dirFlag
	if dest == "" {
		parent := ""
		if rootErr == nil {
			parent = filepath.Dir(root)
		} else {
			parent, err = os.Getwd()
			if err != nil {
				return err
			}
		}
		dest = filepath.Join(parent, fmt.Sprintf("advent-of-code-%d", year))
	}
	taken, err := pathExists(dest)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%s already exists", dest)
	}
	version, replaceDir, err := aocstuffDep(root)
	if err != nil {
		return err
	}
	replace := ""
	if replaceDir != "" {
		rel, err := filepath.Rel(dest, replaceDir)
		if err != nil {
			return err
		}
		replace = filepath.ToSlash(rel)
	}
	spec := repoSpec{
		Year:       year,
		Dir:        dest,
		ModulePath: yearModulePath(currentModule, year),
		GoVersion:  localGoVersion(),
		Version:    version,
		Replace:    replace,
	}
	if err := writeYearRepo(spec); err != nil {
		return err
	}
	if err := goModTidy(dest); err != nil {
		return fmt.Errorf("go mod tidy: %w", err)
	}
	fmt.Fprintf(rt.stdout, "created %s\n", dest)
	return nil
}

func (rt app) addDay(requested int) error {
	root, err := rt.findModuleRoot()
	if err != nil {
		return err
	}
	modulePath, err := readModulePath(root)
	if err != nil {
		return err
	}
	day := requested
	if day == 0 {
		day, err = nextDay(root)
		if err != nil {
			return err
		}
	}
	dirName := fmt.Sprintf("%02d", day)
	dayDir := filepath.Join(root, dirName)
	taken, err := pathExists(dayDir)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("day %d already exists", day)
	}
	mainPath := filepath.Join(root, "main.go")
	mainSrc, err := os.ReadFile(mainPath)
	if err != nil {
		return fmt.Errorf("read main.go: %w", err)
	}
	files, err := dayStub(day)
	if err != nil {
		return err
	}
	if err := writeFiles(root, files); err != nil {
		return err
	}
	updated, err := addBlankImport(string(mainSrc), modulePath+"/"+dirName)
	if err != nil {
		return err
	}
	if err := os.WriteFile(mainPath, []byte(updated), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(rt.stdout, "added day %d\n", day)
	return rt.fetchDay(day, false)
}

type repoSpec struct {
	Year       int
	Dir        string
	ModulePath string
	GoVersion  string
	Version    string
	Replace    string
}

func writeYearRepo(spec repoSpec) error {
	if spec.Version == "" || spec.Version == "(devel)" {
		spec.Version = "v0.0.0"
	}
	gitignore, err := templateBytes("gitignore")
	if err != nil {
		return err
	}
	mod, err := render("go.mod.tmpl", struct {
		repoSpec
		Module string
	}{spec, aocstuffModule})
	if err != nil {
		return err
	}
	mainSrc, err := render("main.go.tmpl", spec)
	if err != nil {
		return err
	}
	harness, err := render("harness_test.go.tmpl", nil)
	if err != nil {
		return err
	}
	day, err := dayStub(1)
	if err != nil {
		return err
	}
	files := map[string][]byte{
		".gitignore":      gitignore,
		"go.mod":          mod,
		"main.go":         mainSrc,
		"harness_test.go": harness,
	}
	maps.Copy(files, day)
	return writeFiles(spec.Dir, files)
}

func dayStub(day int) (map[string][]byte, error) {
	src, err := render("day.go.tmpl", day)
	if err != nil {
		return nil, err
	}
	cases, err := templateBytes("cases.yaml")
	if err != nil {
		return nil, err
	}
	dir := fmt.Sprintf("%02d", day)
	return map[string][]byte{
		filepath.Join(dir, "day.go"):     src,
		filepath.Join(dir, "cases.yaml"): cases,
	}, nil
}

func templateBytes(name string) ([]byte, error) {
	return templates.ReadFile("templates/" + name)
}

func render(name string, data any) ([]byte, error) {
	raw, err := templateBytes(name)
	if err != nil {
		return nil, err
	}
	t, err := template.New(name).Parse(string(raw))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}
	out := buf.Bytes()
	if strings.HasSuffix(strings.TrimSuffix(name, ".tmpl"), ".go") {
		formatted, err := format.Source(out)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return formatted, nil
	}
	return out, nil
}

func addBlankImport(src, path string) (string, error) {
	line := "\t_ " + strconv.Quote(path)
	if strings.Contains(src, line) {
		return src, nil
	}
	start := strings.Index(src, "import (")
	if start < 0 {
		return "", fmt.Errorf("main.go has no import block")
	}
	rel := strings.Index(src[start:], "\n)")
	if rel < 0 {
		return "", fmt.Errorf("main.go import block is not closed")
	}
	at := start + rel
	updated := src[:at] + "\n" + line + src[at:]
	out, err := format.Source([]byte(updated))
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func nextDay(root string) (int, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0, err
	}
	max := 0
	for _, entry := range entries {
		n, ok := solve.DayNumber(entry.Name())
		if !entry.IsDir() || !ok {
			continue
		}
		if n > max {
			max = n
		}
	}
	if max >= 25 {
		return 0, fmt.Errorf("day 25 already exists")
	}
	return max + 1, nil
}

func readModulePath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("%s has no module path", filepath.Join(root, "go.mod"))
}

func yearModulePath(current string, year int) string {
	const marker = "/advent-of-code-"
	base := "github.com/jack-barr3tt/advent-of-code"
	if i := strings.LastIndex(current, marker); i >= 0 {
		base = current[:i] + "/advent-of-code"
	}
	return fmt.Sprintf("%s-%d", base, year)
}

func (rt app) puzzleYear(modulePath string) (int, error) {
	if rt.year >= 2015 {
		return rt.year, nil
	}
	match := regexp.MustCompile(`(\d{4})$`).FindStringSubmatch(modulePath)
	if match == nil {
		return 0, fmt.Errorf("year is not set")
	}
	year, err := strconv.Atoi(match[1])
	if err != nil || year < 2015 {
		return 0, fmt.Errorf("year is not set")
	}
	return year, nil
}

func localGoVersion() string {
	v := strings.TrimPrefix(runtime.Version(), "go")
	if i := strings.IndexByte(v, ' '); i >= 0 {
		v = v[:i]
	}
	if regexp.MustCompile(`^\d+\.\d+(\.\d+)?$`).MatchString(v) {
		return v
	}
	return "1.27.4"
}

func moduleDir(dir string) string {
	root, _ := findGoMod(dir)
	return root
}

func defaultAocstuffDep(moduleRoot string) (string, string, error) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "v0.0.0", "", nil
	}
	for _, dep := range info.Deps {
		if dep.Path != aocstuffModule {
			continue
		}
		version := dep.Version
		if version == "" {
			version = "v0.0.0"
		}
		if dep.Replace == nil {
			return version, "", nil
		}
		dir := dep.Replace.Path
		if !filepath.IsAbs(dir) && moduleRoot != "" {
			dir = filepath.Join(moduleRoot, dir)
		}
		if dep.Replace.Version != "" {
			version = dep.Replace.Version
		}
		return version, dir, nil
	}
	if info.Main.Path == aocstuffModule || strings.HasPrefix(info.Main.Path, aocstuffModule+"/") {
		if info.Main.Version != "" && info.Main.Version != "(devel)" {
			return info.Main.Version, "", nil
		}
		_, file, _, ok := runtime.Caller(0)
		if ok {
			return "v0.0.0", moduleDir(filepath.Dir(file)), nil
		}
	}
	return "v0.0.0", "", nil
}
