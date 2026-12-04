package cases

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Example is one sample from a day's cases.yaml.
// Part1 or Part2 is nil when that part has no expected answer.
type Example struct {
	Name      string
	Input     string
	InputFile string
	Part1     *string
	Part2     *string
}

type yamlCase struct {
	Name      string  `yaml:"name"`
	Input     *string `yaml:"input"`
	InputFile *string `yaml:"inputFile"`
	Part1     *answer `yaml:"part1"`
	Part2     *answer `yaml:"part2"`
}

type answer struct {
	text string
}

func (a *answer) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		return fmt.Errorf("answer must be a scalar")
	}
	if value.Tag == "!!null" {
		return fmt.Errorf("answer is null")
	}
	a.text = value.Value
	return nil
}

// ParseCases reads a cases.yaml document. A block scalar written with "|-"
// keeps its exact text and does not gain a trailing newline.
func ParseCases(data []byte) ([]Example, error) {
	var raw []yamlCase
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make([]Example, 0, len(raw))
	for i, item := range raw {
		name := item.Name
		if name == "" {
			name = fmt.Sprintf("case %d", i+1)
		}
		ex := Example{Name: name}
		switch {
		case item.Input != nil && item.InputFile != nil:
			return nil, fmt.Errorf("%s: set input or inputFile, not both", name)
		case item.Input != nil:
			ex.Input = *item.Input
		case item.InputFile != nil:
			if *item.InputFile == "" {
				return nil, fmt.Errorf("%s: inputFile is empty", name)
			}
			ex.InputFile = *item.InputFile
		default:
			return nil, fmt.Errorf("%s: missing input", name)
		}
		if item.Part1 != nil {
			text := item.Part1.text
			ex.Part1 = &text
		}
		if item.Part2 != nil {
			text := item.Part2.text
			ex.Part2 = &text
		}
		if ex.Part1 == nil && ex.Part2 == nil {
			return nil, fmt.Errorf("%s: missing part1 or part2", name)
		}
		out = append(out, ex)
	}
	return out, nil
}

// loadInput returns ok=false when an inputFile is missing.
func (ex Example) loadInput(dir string) (string, bool, error) {
	if ex.InputFile == "" {
		return ex.Input, true, nil
	}
	path := ex.InputFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return string(data), true, nil
}

// NamedInput reads cases.yaml in dir and returns the input for the named case.
// A missing inputFile is an error.
func NamedInput(dir, name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "cases.yaml"))
	if err != nil {
		return "", fmt.Errorf("read cases: %w", err)
	}
	examples, err := ParseCases(data)
	if err != nil {
		return "", fmt.Errorf("parse cases: %w", err)
	}
	for _, ex := range examples {
		if ex.Name != name {
			continue
		}
		text, ok, err := ex.loadInput(dir)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", fmt.Errorf("%s: input file not found", ex.Name)
		}
		return text, nil
	}
	return "", fmt.Errorf("case %q not found", name)
}
