package quack

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

type extractArgs struct {
	Name     String
	HTTPPort Int    `long:"port"`
	Verbose  String `short:"v"`
	ignored  bool
}

func TestExtractFlagNames(t *testing.T) {
	cmd := mustCommand(t, new(extractArgs))

	got := make(map[string][2]string, len(cmd.flags))
	for _, f := range cmd.flags {
		got[f.long] = [2]string{f.long, f.short}
	}

	want := map[string][2]string{
		"name":    {"name", ""},
		"port":    {"port", ""},
		"verbose": {"verbose", "v"},
	}
	for name, w := range want {
		g, ok := got[name]
		if !ok {
			t.Fatalf("missing flag %q; got %v", name, got)
		}
		if g != w {
			t.Errorf("flag %q = %v, want %v", name, g, w)
		}
	}
	if _, ok := got["ignored"]; ok {
		t.Errorf("non-Parsable field was extracted as a flag")
	}
}

func TestFlagName(t *testing.T) {
	tests := []struct {
		field string
		want  string
	}{
		{"Name", "name"},
		{"HTTPPort", "http-port"},
		{"MaxRetries", "max-retries"},
		{"APIClientID", "api-client-id"},
		{"Max_Retries", "max-retries"},
		{"IDs", "ids"},
		{"URLs", "urls"},
		{"APIs", "apis"},
		{"OAuth", "oauth"},
		{"IPv4", "ipv4"},
		{"X", "x"},
	}
	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			if got := flagName(tt.field); got != tt.want {
				t.Errorf("flagName(%q) = %q, want %q", tt.field, got, tt.want)
			}
		})
	}
}

func TestExtractConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		err  func() error
		want string
	}{
		{
			"zero position",
			func() error {
				_, err := extractCommand("test", new(struct {
					X String `arg:"0"`
				}))
				return err
			},
			"invalid arg position",
		},
		{
			"position gap",
			func() error {
				_, err := extractCommand("test", new(struct {
					A String `arg:"1"`
					B String `arg:"3"`
				}))
				return err
			},
			"contiguous",
		},
		{
			"fixed slice",
			func() error {
				_, err := extractCommand("test", new(struct {
					X []String `arg:"1"`
				}))
				return err
			},
			"fixed positionals must be scalar",
		},
		{
			"scalar tail",
			func() error {
				_, err := extractCommand("test", new(struct {
					X String `arg:"*"`
				}))
				return err
			},
			"requires a slice",
		},
		{
			"two tails",
			func() error {
				_, err := extractCommand("test", new(struct {
					A []String `arg:"*"`
					B []String `arg:"+"`
				}))
				return err
			},
			"multiple variadic",
		},
		{
			"arg and long",
			func() error {
				_, err := extractCommand("test", new(struct {
					X String `arg:"1" long:"x"`
				}))
				return err
			},
			"cannot be combined",
		},
		{
			"required with default",
			func() error {
				_, err := extractCommand("test", new(struct {
					X String `long:"x" required:"true" default:"d"`
				}))
				return err
			},
			"required cannot",
		},
		{
			"required with empty default",
			func() error {
				_, err := extractCommand("test", new(struct {
					X String `long:"x" required:"true" default:""`
				}))
				return err
			},
			"required cannot",
		},
		{
			"required with empty env",
			func() error {
				_, err := extractCommand("test", new(struct {
					X String `long:"x" required:"true" env:""`
				}))
				return err
			},
			"required cannot",
		},
		{
			"duplicate long",
			func() error {
				_, err := extractCommand("test", new(struct {
					A String `long:"x"`
					B String `long:"x"`
				}))
				return err
			},
			"duplicate flag",
		},
		{
			"non-parsable slice",
			func() error {
				_, err := extractCommand("test", new(struct {
					X []struct{} `long:"x"`
				}))
				return err
			},
			"do not implement Parsable",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.err()
			if err == nil {
				t.Fatal("expected config error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

type runArgs struct {
	Name String `long:"name" default:"world"`
}

func TestExtractPositionalStructure(t *testing.T) {
	type args struct {
		Src  String   `arg:"1"`
		Dst  String   `arg:"2"`
		Rest []String `arg:"*"`
	}
	cmd := mustCommand(t, new(args))

	if len(cmd.pos) != 2 || cmd.pos[0].arg != 1 || cmd.pos[1].arg != 2 {
		t.Fatalf("pos = %+v, want positions 1 and 2", cmd.pos)
	}
	if cmd.tail == nil || !cmd.tail.tail || cmd.tail.tailRequired {
		t.Fatalf("tail = %+v, want optional tail", cmd.tail)
	}
}

func TestRunENilUsesArgsWithoutProgramName(t *testing.T) {
	oldArgs := os.Args
	os.Args = []string{"./quack-test", "greet", "--name", "alice"}
	t.Cleanup(func() { os.Args = oldArgs })

	var got string
	app := NewApp("test")
	app.Cmd("greet", func(_ context.Context, args *runArgs) error {
		got = string(args.Name)
		return nil
	})

	if err := app.RunE(context.Background(), nil); err != nil {
		t.Fatalf("RunE(nil): %v", err)
	}
	if got != "alice" {
		t.Fatalf("Name = %q, want alice", got)
	}
}

func TestHyphenatedCommand(t *testing.T) {
	var called bool
	app := NewApp("test")
	app.Cmd("my-command", func(context.Context, *struct{}) error {
		called = true
		return nil
	})

	if err := app.RunE(context.Background(), []string{"my-command"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if !called {
		t.Fatal("hyphenated command was not dispatched")
	}
}

func TestRunEDispatches(t *testing.T) {
	var got string
	app := NewApp("test")
	app.Cmd("greet", func(_ context.Context, args *runArgs) error {
		got = string(args.Name)
		return nil
	})

	if err := app.RunE(context.Background(), []string{"greet", "--name", "alice"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if got != "alice" {
		t.Errorf("command saw Name = %q, want alice", got)
	}
}

func TestRunEUnknownCommand(t *testing.T) {
	app := NewApp("test")
	app.Cmd("ok", func(context.Context, *struct{}) error { return nil })

	err := app.RunE(context.Background(), []string{"nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("RunE error = %v, want unknown command", err)
	}
}

func TestRunEUnknownFlag(t *testing.T) {
	app := NewApp("test")
	app.Cmd("greet", func(context.Context, *runArgs) error { return nil })

	err := app.RunE(context.Background(), []string{"greet", "--nope", "x"})
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("RunE error = %v, want unknown flag", err)
	}
}

type requiredArgs struct {
	Name String `long:"name" required:"true"`
}

func TestRequiredFlag(t *testing.T) {
	app := NewApp("test")
	app.Cmd("x", func(context.Context, *requiredArgs) error { return nil })

	if err := app.RunE(context.Background(), []string{"x"}); err == nil {
		t.Fatal("expected required flag error")
	}
	if err := app.RunE(context.Background(), []string{"x", "--name", "a"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
}

type requiredSliceArgs struct {
	Tags []String `long:"tag" required:"true"`
}

func TestRequiredSlice(t *testing.T) {
	var got []String
	app := NewApp("test")
	app.Cmd("x", func(_ context.Context, args *requiredSliceArgs) error {
		got = args.Tags
		return nil
	})

	if err := app.RunE(context.Background(), []string{"x"}); err == nil {
		t.Fatal("expected required slice error")
	}
	if err := app.RunE(context.Background(), []string{"x", "--tag", "a", "--tag", "b"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if !slices.Equal(got, []String{"a", "b"}) {
		t.Fatalf("Tags = %v, want [a b]", got)
	}
}

type validateArgs struct {
	Name String `long:"name"`
}

func (a *validateArgs) Validate() error {
	if a.Name == "bad" {
		return errors.New("bad name")
	}
	return nil
}

func TestValidate(t *testing.T) {
	app := NewApp("test")
	app.Cmd("x", func(context.Context, *validateArgs) error { return nil })

	if err := app.RunE(context.Background(), []string{"x", "--name", "bad"}); err == nil {
		t.Fatal("expected validation error")
	}
	if err := app.RunE(context.Background(), []string{"x", "--name", "good"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
}

type contextKey struct{}

func TestContextPassed(t *testing.T) {
	ctx := context.WithValue(context.Background(), contextKey{}, "value")
	var got any
	app := NewApp("test")
	app.Cmd("x", func(ctx context.Context, _ *struct{}) error {
		got = ctx.Value(contextKey{})
		return nil
	})

	if err := app.RunE(ctx, []string{"x"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if got != "value" {
		t.Fatalf("context value = %v, want value", got)
	}
}

type CommonArgs struct {
	Verbose Bool `short:"v" long:"verbose"`
}

type embeddedArgs struct {
	CommonArgs
	Name String `long:"name"`
}

func TestEmbeddedFlags(t *testing.T) {
	var verbose bool
	app := NewApp("test")
	app.Cmd("x", func(_ context.Context, args *embeddedArgs) error {
		verbose = bool(args.Verbose)
		return nil
	})

	if err := app.RunE(context.Background(), []string{"x", "--verbose", "--name", "n"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if !verbose {
		t.Fatal("embedded --verbose was not bound")
	}
}

type rootArgs struct {
	CommonArgs
}

func TestRootAction(t *testing.T) {
	var verbose bool
	app := NewApp("test")
	app.Root(func(_ context.Context, args *rootArgs) error {
		verbose = bool(args.Verbose)
		return nil
	})

	if err := app.RunE(context.Background(), []string{"--verbose"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if !verbose {
		t.Fatal("root action did not receive --verbose")
	}
}

func TestRootDoesNotRunForCommand(t *testing.T) {
	var rootCalled, commandCalled bool
	app := NewApp("test")
	app.Root(func(context.Context, *rootArgs) error {
		rootCalled = true
		return nil
	})
	app.Cmd("run", func(context.Context, *struct{}) error {
		commandCalled = true
		return nil
	})

	if err := app.RunE(context.Background(), []string{"run"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if rootCalled || !commandCalled {
		t.Fatalf("rootCalled=%t commandCalled=%t", rootCalled, commandCalled)
	}
}

func TestRootUnknownCommand(t *testing.T) {
	app := NewApp("test")
	app.Root(func(context.Context, *rootArgs) error { return nil })

	err := app.RunE(context.Background(), []string{"nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("RunE error = %v, want unknown command", err)
	}
}

func mustCommand[T any](t *testing.T, target *T) *cmdCtx {
	t.Helper()
	cmd, err := extractCommand("test", target)
	if err != nil {
		t.Fatalf("extractCommand: %v", err)
	}
	return cmd
}
