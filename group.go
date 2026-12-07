package quack

import (
	"context"
	"fmt"
	"os"
	"regexp"

	"github.com/eliothedeman/check"
)

// Group is a node in a command tree. Create the root with NewApp.
type Group struct {
	name     string
	help     string
	commands map[string]*cmdCtx
	children map[string]*Group
	root     *cmdCtx
}

// NewApp returns a root group named name.
func NewApp(name string) *Group {
	return &Group{name: name}
}

// Help sets the description shown in generated help output.
func (g *Group) Help(msg string) *Group {
	g.help = msg
	return g
}

// Group adds a nested group and calls fn to populate it.
func (g *Group) Group(name string, fn func(g *Group)) *Group {
	child := new(Group)
	child.name = name
	if g.children == nil {
		g.children = make(map[string]*Group)
	}
	g.children[name] = child
	fn(child)
	return g
}

// Cmd adds a command. T is the struct whose exported Parsable fields become
// flags. A Help() string method on *T becomes the command description.
func (g *Group) Cmd[T any](name string, f func(context.Context, *T) error) *Group {
	t := new(T)
	cmd, err := extractCommand(name, t)
	if err != nil {
		cmd = &cmdCtx{name: name}
		cmd.fn = func(context.Context) error { return err }
	} else {
		cmd.fn = func(ctx context.Context) error { return f(ctx, t) }
	}

	if g.commands == nil {
		g.commands = make(map[string]*cmdCtx)
	}
	g.commands[name] = cmd
	return g
}

// Root adds an optional action that runs when no subcommand is selected.
// Flags shared with commands are available by embedding a common struct in
// both the root and command argument structs.
func (g *Group) Root[T any](f func(context.Context, *T) error) *Group {
	t := new(T)
	cmd, err := extractCommand(g.name, t)
	if err != nil {
		cmd = &cmdCtx{name: g.name}
		cmd.fn = func(context.Context) error { return err }
	} else {
		cmd.fn = func(ctx context.Context) error { return f(ctx, t) }
	}
	g.root = cmd
	return g
}

// RunE executes the command tree and returns any error.
func (g *Group) RunE(ctx context.Context, argOverride []string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	args := argList(argOverride)
	if argOverride == nil {
		args = argList(os.Args)
	}
	if args.firstIsExec() {
		args.pop()
	}
	return g.run(ctx, args)
}

// Run executes the command tree, printing errors to stderr and exiting 1.
func (g *Group) Run(ctx context.Context, argOverride []string) {
	if err := g.RunE(ctx, argOverride); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var (
	argPattern = regexp.MustCompile(`(--|-)(?P<name>\w+)`)
	nameIndex  = argPattern.SubexpIndex("name")
)

func matchArgName(raw string) string {
	if !argPattern.MatchString(raw) {
		return ""
	}

	matches := argPattern.FindStringSubmatch(raw)
	return matches[nameIndex]
}

type argList []string

func (a argList) isArg() bool {
	if len(a) == 0 {
		return false
	}
	return matchArgName(a[0]) != ""
}

func (a *argList) pop() string {
	check.GTE(len(*a), 1)
	out := (*a)[0]
	*a = (*a)[1:]
	return out
}

func (a *argList) firstIsExec() bool {
	if len(*a) == 0 {
		return false
	}
	exe, err := os.Executable()
	return err == nil && (*a)[0] == exe
}

func (a argList) hasHelp() bool {
	for _, arg := range a {
		if arg == "--" {
			return false
		}
		if arg == "--help" {
			return true
		}
		if arg == "-h" {
			return true
		}
	}
	return false
}

func (g *Group) run(ctx context.Context, args argList) error {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Print(g.fmtHelp())
		return nil
	}

	if len(args) > 0 && !args.isArg() {
		name := args[0]
		if c, ok := g.commands[name]; ok {
			return c.run(ctx, args[1:])
		}
		if c, ok := g.children[name]; ok {
			return c.run(ctx, args[1:])
		}
	}

	if g.root != nil {
		if len(args) > 0 && !args.isArg() && len(g.root.pos) == 0 && g.root.tail == nil {
			return fmt.Errorf("unknown command %q", args[0])
		}
		return g.root.run(ctx, args)
	}

	if len(args) == 0 {
		fmt.Print(g.fmtHelp())
		return nil
	}
	if args.isArg() {
		return fmt.Errorf("expected a command, got %q", args[0])
	}
	return fmt.Errorf("unknown command %q", args[0])
}
