package quack

import (
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/eliothedeman/check"
)

func NewApp(name string) *Group {
	return &Group{
		name: name,
	}
}

type Group struct {
	name     string
	help     string
	commands map[string]*cmdCtx
	children map[string]*Group
}

func (g *Group) Help(msg string) *Group {
	g.help = msg
	return g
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

func (a argList) isCmd() bool {
	if len(a) == 0 {
		return false
	}
	return matchArgName(a[0]) == ""
}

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
	if err != nil {
		log.Panicf("Unable to get the current executable: %s", err)
	}
	return (*a)[0] == exe
}

func (a *argList) popPair() (string, string) {
	check.GTE(len(*a), 2)
	return a.pop(), a.pop()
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

func (g *Group) run(args argList) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(g.fmtHelp())
		return nil
	}
	if args.isArg() {
		return fmt.Errorf("expected a command, got %q", args[0])
	}

	cmd := args.pop()
	if c, ok := g.commands[cmd]; ok {
		return c.run(args)
	}

	if c, ok := g.children[cmd]; ok {
		return c.run(args)
	}
	return fmt.Errorf("unknown command %q", cmd)
}

func (g *Group) Run(argOverride []string) {
	args := argList(argOverride)
	if argOverride == nil {
		args = argList(os.Args)
	}
	if args.firstIsExec() {
		args.pop()
	}
	if err := g.run(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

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

func (g *Group) Cmd[T any](name string, f func(args *T) error) *Group {
	t := new(T)
	cmd, err := extractCommand(name, t)
	if err != nil {
		cmd = &cmdCtx{name: name}
	}
	cmd.fn = func([]string) error {
		if err != nil {
			return err
		}
		return f(t)
	}

	if g.commands == nil {
		g.commands = make(map[string]*cmdCtx)
	}
	g.commands[name] = cmd

	return g
}
