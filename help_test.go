package quack

import (
	"testing"

	"github.com/fatih/color"
)

type helpGreet struct {
	Name  String `short:"n" long:"name" default:"world" help:"who to greet when the command runs"`
	Times Int    `long:"times" help:"how many times"`
}

func (*helpGreet) Help() string {
	return "Greet someone over and over until they run away."
}

func newHelpApp() *Group {
	g := NewApp("quack")
	g.Help("A tiny CLI for testing help output.")
	g.Cmd("greet", func(args *helpGreet) error { return nil })
	g.Group("remote", func(g *Group) {
		g.Help("Manage remotes.")
		g.Cmd("add", func(args *struct{}) error { return nil })
	})
	return g
}

func withoutColor(t *testing.T) {
	t.Helper()
	old := color.NoColor
	color.NoColor = true
	t.Cleanup(func() { color.NoColor = old })
}

func TestGroupHelp(t *testing.T) {
	withoutColor(t)
	got := newHelpApp().doc().render(80)
	want := `Usage: quack <command>

A tiny CLI for testing help output.

Commands:
  greet   Greet someone over and over until they run away.
  remote  Manage remotes.
`
	if got != want {
		t.Errorf("group help:\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCommandHelpWraps(t *testing.T) {
	withoutColor(t)
	got := newHelpApp().commands["greet"].doc().render(56)
	want := `Usage: greet [flags]

Greet someone over and over until they run away.

Flags:
  -n, --name <string>  who to greet when the command
                       runs [default: "world"]
      --times <int>    how many times
  -h, --help           Show help
`
	if got != want {
		t.Errorf("command help:\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestCommandHelpNarrow(t *testing.T) {
	withoutColor(t)
	got := newHelpApp().commands["greet"].doc().render(40)
	want := `Usage: greet [flags]

Greet someone over and over until they
run away.

Flags:
  -n, --name <string>
    who to greet when the command runs
    [default: "world"]
      --times <int>
    how many times
  -h, --help
    Show help
`
	if got != want {
		t.Errorf("narrow command help:\n got:\n%s\nwant:\n%s", got, want)
	}
}
