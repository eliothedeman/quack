package quack

import (
	"strings"
	"testing"
)

type extractArgs struct {
	Name     String
	HTTPPort Int    `long:"port"`
	Verbose  String `short:"v"`
	Ignored  bool
}

func TestExtractFlagNames(t *testing.T) {
	cmd, err := extractCommand("test", new(extractArgs))
	if err != nil {
		t.Fatalf("extractCommand: %v", err)
	}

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

type runArgs struct {
	Name String `long:"name" default:"world"`
}

func TestRunEDispatches(t *testing.T) {
	var got string
	app := NewApp("test")
	app.Cmd("greet", func(args *runArgs) error {
		got = string(args.Name)
		return nil
	})

	if err := app.RunE([]string{"greet", "--name", "alice"}); err != nil {
		t.Fatalf("RunE: %v", err)
	}
	if got != "alice" {
		t.Errorf("command saw Name = %q, want alice", got)
	}
}

func TestRunEUnknownCommand(t *testing.T) {
	app := NewApp("test")
	app.Cmd("ok", func(*struct{}) error { return nil })

	err := app.RunE([]string{"nope"})
	if err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("RunE error = %v, want unknown command", err)
	}
}

func TestRunEUnknownFlag(t *testing.T) {
	app := NewApp("test")
	app.Cmd("greet", func(*runArgs) error { return nil })

	err := app.RunE([]string{"greet", "--nope", "x"})
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("RunE error = %v, want unknown flag", err)
	}
}
