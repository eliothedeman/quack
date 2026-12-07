package quack

import (
	"slices"
	"strings"
	"testing"
	"time"
)

type parseFixture struct {
	Name   String   `short:"n" long:"name" default:"world"`
	Count  Int      `long:"count" default:"2"`
	Wait   Duration `short:"w" long:"wait" default:"5s"`
	Region String   `long:"region" default:"us-east-1" env:"QUACK_TEST_REGION"`
}

func newParseFixture(t *testing.T) (*cmdCtx, *parseFixture) {
	t.Helper()
	target := new(parseFixture)
	cmd, err := extractCommand("parse", target)
	if err != nil {
		t.Fatalf("extractCommand: %v", err)
	}
	return cmd, target
}

func TestParseDefaults(t *testing.T) {
	cmd, got := newParseFixture(t)
	rest, err := cmd.parse(nil)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(rest) != 0 {
		t.Fatalf("rest = %q, want none", rest)
	}
	if got.Name != "world" {
		t.Errorf("Name = %q, want world", got.Name)
	}
	if got.Count != 2 {
		t.Errorf("Count = %d, want 2", got.Count)
	}
	if got.Wait != Duration(5*time.Second) {
		t.Errorf("Wait = %s, want 5s", time.Duration(got.Wait))
	}
	if got.Region != "us-east-1" {
		t.Errorf("Region = %q, want us-east-1", got.Region)
	}
}

func TestParseFlags(t *testing.T) {
	cmd, got := newParseFixture(t)
	rest, err := cmd.parse([]string{"--name=alice", "-w", "1m", "tail"})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Name != "alice" {
		t.Errorf("Name = %q, want alice", got.Name)
	}
	if got.Wait != Duration(time.Minute) {
		t.Errorf("Wait = %s, want 1m", time.Duration(got.Wait))
	}
	if got.Count != 2 {
		t.Errorf("Count = %d, want default 2", got.Count)
	}
	if !slices.Equal(rest, argList{"tail"}) {
		t.Errorf("rest = %q, want [tail]", rest)
	}
}

func TestParseEnv(t *testing.T) {
	t.Setenv("QUACK_TEST_REGION", "eu-west-1")

	cmd, got := newParseFixture(t)
	if _, err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Region != "eu-west-1" {
		t.Errorf("Region = %q, want env value eu-west-1", got.Region)
	}
}

func TestParseFlagOverridesEnv(t *testing.T) {
	t.Setenv("QUACK_TEST_REGION", "eu-west-1")

	cmd, got := newParseFixture(t)
	if _, err := cmd.parse([]string{"--region", "ap-south-1"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Region != "ap-south-1" {
		t.Errorf("Region = %q, want explicit value ap-south-1", got.Region)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"--nope"}, "unknown flag"},
		{"missing value", []string{"--name"}, "needs a value"},
		{"bad int", []string{"--count", "many"}, "invalid value"},
		{"bad duration", []string{"--wait", "soon"}, "invalid value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, _ := newParseFixture(t)
			_, err := cmd.parse(tt.args)
			if err == nil {
				t.Fatalf("parse(%q) returned nil error", tt.args)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}
