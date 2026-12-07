# quack

![GoDoc](https://godoc.org/github.com/eliothedeman/quack?status.svg)
![Test](https://github.com/eliothedeman/quack/actions/workflows/test.yml/badge.svg)

Build Go CLIs by declaring a command tree and a struct for each command's flags.

## Install

```bash
go get github.com/eliothedeman/quack
```

## Quick start

```go
package main

import (
	"fmt"

	"github.com/eliothedeman/quack"
)

type greetArgs struct {
	Name  quack.String `short:"n" long:"name" default:"world" help:"who to greet"`
	Times quack.Int    `short:"t" long:"times" default:"1" help:"how many greetings"`
}

func (*greetArgs) Help() string { return "Greet someone." }

func main() {
	app := quack.NewApp("greet")
	app.Help("A tiny greeting CLI.")
	app.Cmd("hello", func(args *greetArgs) error {
		for range args.Times.As[int]() {
			fmt.Printf("Hello, %s!\n", args.Name)
		}
		return nil
	})
	app.Run(nil)
}
```

```text
$ greet hello
Hello, world!

$ greet hello -n Ada -t 2
Hello, Ada!
Hello, Ada!

$ greet hello --help
Usage: hello [flags]

Greet someone.

Flags:
  -n, --name <string>  who to greet [default: "world"]
  -t, --times <int>    how many greetings [default: 1]
  -h, --help           Show help
```

## Command groups

`Group` adds a nested command group. `Help` sets the description shown in the parent's command list.

```go
app.Group("remote", func(g *quack.Group) {
	g.Help("Manage remotes.")
	g.Cmd("add", func(args *remoteAddArgs) error {
		// add the remote
		return nil
	})
})
```

A command is selected by the first non-flag argument at each level, so the example above is invoked as `greet remote add`.

## Flags

Flags come from exported fields on the command struct. Supported built-in types are `quack.String`, `quack.Int`, `quack.Float`, and `quack.Duration`. Any type implementing `Parsable` also works.

| Tag | Meaning |
| --- | --- |
| `short:"n"` | Single-character alias. |
| `long:"name"` | Long name. Defaults to the kebab-case field name (`HTTPPort` → `--http-port`). |
| `help:"..."` | Description shown in help. |
| `default:"..."` | Value parsed before command-line flags. |
| `env:"APP_NAME"` | Environment variable used when the flag is not provided explicitly. |

Values apply in this order: explicit flag, then environment variable, then default.

```go
type deployArgs struct {
	Service  quack.String   `short:"s" long:"service" default:"api" help:"service to deploy"`
	Replicas quack.Int      `long:"replicas" default:"3" help:"number of replicas"`
	Timeout  quack.Duration `long:"timeout" default:"30s" help:"rollout timeout"`
	Region   quack.String   `long:"region" env:"SHIP_REGION" default:"us-east-1" help:"target region"`
}
```

Flags accept `--name value`, `--name=value`, `-n value`, and `-n=value`. `--` stops flag parsing.

## Custom types

Implement `Parsable` to define your own flag values. An optional `TypeName()` method controls the placeholder shown in help.

```go
type Strategy string

func (s *Strategy) Parse(raw string) error {
	switch raw {
	case "rolling", "bluegreen", "canary":
		*s = Strategy(raw)
		return nil
	}
	return fmt.Errorf("unknown strategy %q", raw)
}

func (*Strategy) TypeName() string { return "mode" }
```

With that field, help renders `--strategy <mode>`.

## Help and errors

Help is generated for every group and command, including `-h` / `--help`, wrapped descriptions, and the detected terminal width. Group and command descriptions come from `Group.Help` and a `Help() string` method on the command struct.

Command functions return errors. `Run` prints the error to stderr and exits with status 1. Use `RunE` if you want to handle errors yourself:

```go
if err := app.RunE(nil); err != nil {
	log.Fatal(err)
}
```

## Example

[`examples/ship`](examples/ship/main.go) is a complete deployment-planner example covering nested groups, typed flags, defaults, environment overrides, custom parsers, generated help, and command errors.

```bash
go run ./examples/ship
go run ./examples/ship deploy plan -h
SHIP_REGION=eu-west-1 go run ./examples/ship deploy plan -s billing -r 5 --cpu 0.75 -t 45s --strategy canary
```

## Limitations

- Named flags only; positional and repeated/slice arguments are not implemented yet.
- The v2 API replaces the old Cobra and urfave/cli bindings.
