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
	"context"
	"fmt"

	"github.com/eliothedeman/quack"
)

type greetArgs struct {
	Name  string `short:"n" long:"name" default:"world" help:"who to greet"`
	Times int    `short:"t" long:"times" default:"1" help:"how many greetings"`
}

func (*greetArgs) Help() string { return "Greet someone." }

func main() {
	app := quack.NewApp("greet")
	app.Help("A tiny greeting CLI.")
	app.Cmd("hello", func(_ context.Context, args *greetArgs) error {
		for range args.Times {
			fmt.Printf("Hello, %s!\n", args.Name)
		}
		return nil
	})
	app.Run(context.Background(), nil)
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

`Run` and `RunE` take a context and an argument slice. A `nil` slice uses `os.Args[1:]`; an explicit slice must exclude the program name.

## Command groups

`Group` adds a nested command group. `Help` sets the description shown in the parent's command list.

```go
app.Group("remote", func(g *quack.Group) {
	g.Help("Manage remotes.")
	g.Cmd("add", func(ctx context.Context, args *remoteAddArgs) error {
		// add the remote
		return nil
	})
})
```

The first argument at each level must be the command; flags follow it. There are no pre-command/global flags. The example above is invoked as `greet remote add`.

## Flags

Flags come from exported fields on the command struct. Primitive Go types bind directly: `string`, `bool`, every signed and unsigned integer kind, `float32`, `float64`, and `time.Duration` (parsed as Go duration syntax such as `30s` or `1h30m`). Slices of those primitives become repeatable flags. Any other type must implement `Parsable`, `flag.Value`, or `encoding.TextUnmarshaler`. The `quack.String`, `quack.Int`, `quack.Float`, `quack.Duration`, and `quack.Bool` aliases remain available and parse the same way.

| Tag | Meaning |
| --- | --- |
| `short:"n"` | Single-character alias. |
| `long:"name"` | Long name. Defaults to the kebab-case field name (`HTTPPort` → `--http-port`). |
| `help:"..."` | Description shown in help. |
| `default:"..."` | Value parsed before command-line flags. |
| `env:"APP_NAME"` | Environment variable used when the flag is not provided explicitly. |
| `required:"true"` | The flag must be provided explicitly. Cannot be combined with `default` or `env`. |

Values apply in this order: explicit flag, then environment variable, then default.

```go
type deployArgs struct {
	Service  string        `short:"s" long:"service" default:"api" help:"service to deploy"`
	Replicas int           `long:"replicas" default:"3" help:"number of replicas"`
	Timeout  time.Duration `long:"timeout" default:"30s" help:"rollout timeout"`
	Region   string        `long:"region" env:"SHIP_REGION" default:"us-east-1" help:"target region"`
	Verbose  bool          `short:"v" long:"verbose" help:"verbose output"`
}
```

Flags accept `--name value`, `--name=value`, `-n value`, and `-n=value`. Bool flags are switches: `--verbose` or `--verbose=false`; a following token is not consumed. `--` stops flag parsing.

### Repeated flags

Slice fields become repeatable flags. Each occurrence contributes one value:

```go
Tags []string `short:"t" long:"tag" help:"tag to apply"`
```

```text
deploy --tag blue --tag stable
```

`default` and `env` supply one initial value; the first explicit flag replaces it, and later occurrences append.

## Positional arguments

Use `arg` to bind positionals on the command struct:

```go
type copyArgs struct {
	Source string   `arg:"1" help:"source file"`
	Target string   `arg:"2" help:"target file"`
	Extra  []string `arg:"*" help:"additional files"`
}
```

| Tag | Meaning |
| --- | --- |
| `arg:"N"` | Fixed positional at 1-based index N. Scalar only. |
| `arg:"*"` | Zero or more remaining positionals. Slice only. |
| `arg:"+"` | One or more remaining positionals. Slice only. |

Fixed indices must be contiguous from 1. There can be at most one `*` or `+` field, and it consumes the tail after the fixed positions. Extra positionals error if no tail is declared. `--` sends everything after it to the positional arguments.

Positionals reject `long`, `short`, `default`, `env`, and `required`; `arg:"+"` is implicitly required.

## Shared flags and root actions

Shared flags are not inherited implicitly. To make a set of flags available to multiple commands, embed an exported struct in each arg struct:

```go
type CommonArgs struct {
	Verbose bool `short:"v" long:"verbose" help:"verbose output"`
}

type deployArgs struct {
	CommonArgs
	Service quack.String `long:"service" default:"api"`
}
```

`Root` adds an optional action that runs when no subcommand is selected:

```go
type rootArgs struct {
	CommonArgs
}

app.Root(func(ctx context.Context, args *rootArgs) error {
	fmt.Println("choose a command")
	return nil
})
```

Root flags apply only to the root action. Commands get the shared flags by embedding `CommonArgs`; flags are not parsed before the command. If no root action exists, running with no arguments prints help.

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

```go
type deployArgs struct {
	Strategy Strategy `long:"strategy"`
}
```

With that field, help renders `--strategy <mode>`.

### Standard Go interfaces

Flag fields can also implement `flag.Value` or `encoding.TextUnmarshaler`. Quack checks in this order:

1. `quack.Parsable`
2. `flag.Value` (`Set(string) error`, `String() string`)
3. `encoding.TextUnmarshaler` (`UnmarshalText([]byte) error`)

That means standard-library types implementing one of these interfaces work without a wrapper:

```go
import "net/netip"

type listenArgs struct {
	Addr netip.Addr `long:"addr" help:"listen address"`
}
```

`*netip.Addr` implements `encoding.TextUnmarshaler`, so help renders `--addr` and parsing fills the field directly. The same works for slices, such as `[]netip.Addr`.

For `flag.Value`, an optional `IsBoolFlag() bool` makes the flag a valueless switch:

```go
type level int

func (l *level) String() string { return fmt.Sprint(*l) }
func (l *level) Set(raw string) error {
	// validate and assign
	return nil
}
```

`Parsable` wins when a type implements several interfaces. `TypeName()` still controls the help placeholder. Stateful `flag.Value` fields are reset to their zero value (or via a `Reset()` method) before defaults, environment values, and the first explicit flag are applied.

The primitive binder is the fallback: a named type with a primitive underlying type, such as `type Port int`, parses as that primitive unless it implements one of the interfaces above.

## Validation

Implement `Validate() error` on the command struct. It runs after flags, defaults, environment values, positionals, and required checks, and before the command function:

```go
func (a *deployArgs) Validate() error {
	if a.Replicas < 1 {
		return fmt.Errorf("replicas must be positive")
	}
	return nil
}
```

## Context and errors

Command functions receive a `context.Context`. `RunE` returns errors; `Run` prints the error to stderr and exits with status 1:

```go
if err := app.RunE(ctx, nil); err != nil {
	log.Fatal(err)
}
```

The second argument is the argument list excluding the program name. `nil` uses `os.Args[1:]`.

## Example

[`examples/ship`](examples/ship/main.go) is a complete deployment-planner example covering nested groups, typed and repeated flags, positionals, defaults, environment overrides, shared embedded flags, a root action, a custom parser, generated help, context, and command errors.

```bash
go run ./examples/ship --help
go run ./examples/ship deploy plan -s billing -r 5 --cpu 0.75 -t 45s --strategy canary
go run ./examples/ship deploy targets api web billing
SHIP_REGION=eu-west-1 go run ./examples/ship deploy plan --strategy canary
```

## Limitations

- Positionals have no defaults or environment-variable sources.
- No short-flag clusters (`-vv`), attached short values (`-nfoo`), or `--no-*` negation.
- No command aliases, hidden commands/flags, shell completion, or man-page generation.
