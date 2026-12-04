# aocstuff

Advent of Code harness and CLI. A year repo registers each day, keeps samples in `cases.yaml`, and uses this module to run them and fetch inputs.

## Install

```
go install github.com/jack-barr3tt/aocstuff/cmd/aocstuff@latest
```

## Commands

```
aocstuff init <year>
aocstuff day [day]
aocstuff run <day> [--part 1|2] [--case name]
aocstuff fetch <day> [--force]
aocstuff session
```

`init` creates an `advent-of-code-<year>` repo with a day 1 stub. `day` adds the next day, or the day you name, and downloads its input. `run` prints a day's answers from `input.txt`, or from a named case in `cases.yaml` when `--case` is set. `fetch` downloads that input. `session` saves your Advent of Code session cookie to `~/.config/aocstuff/.env`. The cookie is read from a prompt, never from an argument.
