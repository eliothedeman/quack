package quack

import (
	"context"
	"strings"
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
	g.Cmd("greet", func(context.Context, *helpGreet) error { return nil })
	g.Group("remote", func(g *Group) {
		g.Help("Manage remotes.")
		g.Cmd("add", func(context.Context, *struct{}) error { return nil })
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

type helpPosArgs struct {
	Verbose Bool     `short:"v" long:"verbose" help:"verbose output"`
	Tags    []String `short:"t" long:"tag" help:"tag to apply"`
	Files   []String `arg:"*" help:"files to process"`
	Force   Bool     `long:"force" required:"true" help:"force the operation"`
}

func (*helpPosArgs) Help() string {
	return "Show everything."
}

func TestHelpArgumentsAndFlags(t *testing.T) {
	withoutColor(t)
	app := NewApp("test")
	app.Cmd("show", func(context.Context, *helpPosArgs) error { return nil })

	got := app.commands["show"].doc().render(80)
	argsPart, flagsPart, ok := strings.Cut(got, "\nFlags:\n")
	if !ok {
		t.Fatalf("help has no Flags section:\n%s", got)
	}
	for _, want := range []string{
		"Arguments:",
		"<files>...",
		"files to process",
	} {
		if !strings.Contains(argsPart, want) {
			t.Errorf("arguments section does not contain %q:\n%s", want, argsPart)
		}
	}
	for _, want := range []string{
		"--tag <string>...",
		"--force",
		"[required]",
		"-v, --verbose",
	} {
		if !strings.Contains(flagsPart, want) {
			t.Errorf("flags section does not contain %q:\n%s", want, flagsPart)
		}
	}
	if strings.Contains(argsPart, "--tag") || strings.Contains(argsPart, "--force") {
		t.Errorf("flag rendered inside arguments section:\n%s", argsPart)
	}
	if strings.Contains(flagsPart, "<files>") {
		t.Errorf("argument rendered inside flags section:\n%s", flagsPart)
	}
	if strings.Contains(got, "--verbose <bool>") {
		t.Errorf("bool flag rendered a type placeholder:\n%s", got)
	}
}

func TestHelpWithColor(t *testing.T) {
	styleName.EnableColor()
	styleTitle.EnableColor()
	t.Cleanup(func() {
		styleName.DisableColor()
		styleTitle.DisableColor()
	})

	got := newHelpApp().commands["greet"].doc().render(80)
	if !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ANSI styling in color-enabled help:\n%q", got)
	}
}

func TestNestedGroupHelp(t *testing.T) {
	withoutColor(t)
	got := newHelpApp().children["remote"].doc().render(80)
	for _, want := range []string{
		"Usage: remote <command>",
		"Manage remotes.",
		"add",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("nested group help does not contain %q:\n%s", want, got)
		}
	}
}

type rootHelpArgs struct {
	Verbose Bool `long:"verbose" help:"verbose output"`
}

func TestRootHelp(t *testing.T) {
	withoutColor(t)
	app := NewApp("test")
	app.Help("Root summary.")
	app.Root(func(context.Context, *rootHelpArgs) error { return nil })
	app.Cmd("run", func(context.Context, *struct{}) error { return nil })

	got := app.doc().render(80)
	for _, want := range []string{
		"Usage: test <command>",
		"Root summary.",
		"Commands:",
		"run",
		"Root flags:",
		"--verbose",
		"verbose output",
		"-h, --help",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("root help does not contain %q:\n%s", want, got)
		}
	}
}

type whitespaceHelpArgs struct {
	X String `long:"x" help:" "`
}

func TestHelpWhitespaceDescription(t *testing.T) {
	withoutColor(t)
	app := NewApp("test")
	app.Cmd("x", func(context.Context, *whitespaceHelpArgs) error { return nil })

	got := app.commands["x"].doc().render(80)
	if !strings.Contains(got, "--x") {
		t.Fatalf("help lost the label for whitespace-only help:\n%s", got)
	}
}
