package quack

import (
	"slices"
	"strings"
	"testing"
	"time"
)

type parseFixture struct {
	Name    String   `short:"n" long:"name" default:"world"`
	Count   Int      `long:"count" default:"2"`
	Wait    Duration `short:"w" long:"wait" default:"5s"`
	Region  String   `long:"region" default:"us-east-1" env:"QUACK_TEST_REGION"`
	Verbose Bool     `short:"v" long:"verbose"`
}

func newParseFixture(t *testing.T) (*cmdCtx, *parseFixture) {
	t.Helper()
	target := new(parseFixture)
	return mustCommand(t, target), target
}

func TestParseDefaults(t *testing.T) {
	cmd, got := newParseFixture(t)
	if err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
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
	if got.Verbose {
		t.Errorf("Verbose = true, want false")
	}
}

func TestParseFlags(t *testing.T) {
	cmd, got := newParseFixture(t)
	if err := cmd.parse([]string{"--name=alice", "-w", "1m", "-v"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Name != "alice" {
		t.Errorf("Name = %q, want alice", got.Name)
	}
	if got.Wait != Duration(time.Minute) {
		t.Errorf("Wait = %s, want 1m", time.Duration(got.Wait))
	}
	if !got.Verbose {
		t.Errorf("Verbose = false, want true")
	}
	if got.Count != 2 {
		t.Errorf("Count = %d, want default 2", got.Count)
	}
}

func TestParseBoolFalse(t *testing.T) {
	cmd, got := newParseFixture(t)
	if err := cmd.parse([]string{"--verbose=false"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Verbose {
		t.Errorf("Verbose = true, want false")
	}
}

type boolDefaultFixture struct {
	Verbose Bool `long:"verbose" default:"true"`
}

func TestParseBoolDefault(t *testing.T) {
	target := new(boolDefaultFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !target.Verbose {
		t.Fatal("Verbose = false, want default true")
	}
	if err := cmd.parse([]string{"--verbose=false"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Verbose {
		t.Fatal("Verbose = true, want explicit false")
	}
}

type boolPosFixture struct {
	Verbose Bool   `long:"verbose"`
	Name    String `arg:"1"`
}

func TestParseBoolDoesNotConsumeNext(t *testing.T) {
	target := new(boolPosFixture)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--verbose", "file"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !target.Verbose {
		t.Error("Verbose = false, want true")
	}
	if target.Name != "file" {
		t.Errorf("Name = %q, want file", target.Name)
	}
}

func TestParseEnv(t *testing.T) {
	t.Setenv("QUACK_TEST_REGION", "eu-west-1")

	cmd, got := newParseFixture(t)
	if err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Region != "eu-west-1" {
		t.Errorf("Region = %q, want env value eu-west-1", got.Region)
	}
}

func TestParseFlagOverridesEnv(t *testing.T) {
	t.Setenv("QUACK_TEST_REGION", "eu-west-1")

	cmd, got := newParseFixture(t)
	if err := cmd.parse([]string{"--region", "ap-south-1"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.Region != "ap-south-1" {
		t.Errorf("Region = %q, want explicit value ap-south-1", got.Region)
	}
}

type repeatFixture struct {
	Tags []String `short:"t" long:"tag" default:"seed" env:"QUACK_TEST_TAGS"`
	Nums []Int    `long:"num"`
}

func TestParseSliceDefault(t *testing.T) {
	target := new(repeatFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tags, []String{"seed"}) {
		t.Fatalf("Tags = %v, want [seed]", target.Tags)
	}
}

func TestParseSliceRepeated(t *testing.T) {
	target := new(repeatFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--tag", "a", "-t", "b", "--num", "1", "--num", "2"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tags, []String{"a", "b"}) {
		t.Fatalf("Tags = %v, want [a b]", target.Tags)
	}
	if !slices.Equal(target.Nums, []Int{1, 2}) {
		t.Fatalf("Nums = %v, want [1 2]", target.Nums)
	}
}

func TestParseSliceEnvOverridesDefault(t *testing.T) {
	t.Setenv("QUACK_TEST_TAGS", "env")
	target := new(repeatFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tags, []String{"env"}) {
		t.Fatalf("Tags = %v, want [env]", target.Tags)
	}
}

func TestParseSliceExplicitOverridesEnv(t *testing.T) {
	t.Setenv("QUACK_TEST_TAGS", "env")
	target := new(repeatFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--tag", "explicit"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tags, []String{"explicit"}) {
		t.Fatalf("Tags = %v, want [explicit]", target.Tags)
	}
}

type posFixture struct {
	Src  String   `arg:"1"`
	Dst  String   `arg:"2"`
	Rest []String `arg:"*"`
}

func TestParsePositionals(t *testing.T) {
	target := new(posFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"a", "b", "c", "d"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Src != "a" || target.Dst != "b" {
		t.Fatalf("fixed positionals = %q, %q; want a, b", target.Src, target.Dst)
	}
	if !slices.Equal(target.Rest, []String{"c", "d"}) {
		t.Fatalf("Rest = %v, want [c d]", target.Rest)
	}

	empty := new(posFixture)
	if err := mustCommand(t, empty).parse([]string{"a", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(empty.Rest) != 0 {
		t.Fatalf("Rest = %v, want empty", empty.Rest)
	}
}

type plusFixture struct {
	Files []String `arg:"+"`
}

func TestParsePositionalPlus(t *testing.T) {
	target := new(plusFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"a", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Files, []String{"a", "b"}) {
		t.Fatalf("Files = %v, want [a b]", target.Files)
	}

	empty := new(plusFixture)
	if err := mustCommand(t, empty).parse(nil); err == nil {
		t.Fatal("expected missing argument error")
	}
}

type onePosFixture struct {
	Name String `arg:"1"`
}

func TestParsePositionalMissing(t *testing.T) {
	cmd := mustCommand(t, new(onePosFixture))
	if err := cmd.parse(nil); err == nil || !strings.Contains(err.Error(), "missing argument") {
		t.Fatalf("parse error = %v, want missing argument", err)
	}
}

func TestParsePositionalUnexpected(t *testing.T) {
	cmd := mustCommand(t, new(onePosFixture))
	if err := cmd.parse([]string{"a", "b"}); err == nil || !strings.Contains(err.Error(), "unexpected argument") {
		t.Fatalf("parse error = %v, want unexpected argument", err)
	}
}

func TestParseDoubleDash(t *testing.T) {
	target := new(onePosFixture)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--", "--not-a-flag"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Name != "--not-a-flag" {
		t.Fatalf("Name = %q, want --not-a-flag", target.Name)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"--nope"}, "unknown flag"},
		{"empty flag name", []string{"--=x"}, "unknown flag"},
		{"missing value", []string{"--name"}, "needs a value"},
		{"bad int", []string{"--count", "many"}, "invalid value"},
		{"bad duration", []string{"--wait", "soon"}, "invalid value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, _ := newParseFixture(t)
			err := cmd.parse(tt.args)
			if err == nil {
				t.Fatalf("parse(%q) returned nil error", tt.args)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}
