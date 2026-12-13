package quack

import (
	"slices"
	"strings"
	"testing"
	"time"
)

type port int

type primitiveParsable int

func (p *primitiveParsable) Parse(raw string) error {
	*p = primitiveParsable(len(raw))
	return nil
}

type primitiveScalarArgs struct {
	Name    string        `long:"name" default:"world"`
	Count   int           `long:"count"`
	Big     int64         `long:"big"`
	Small   int8          `long:"small"`
	Port    port          `long:"port" env:"QUACK_TEST_PORT"`
	Size    uint16        `long:"size"`
	Total   uint64        `long:"total"`
	Ratio   float32       `long:"ratio"`
	Weight  float64       `long:"weight"`
	Timeout time.Duration `long:"timeout" default:"5s"`
	Verbose bool          `short:"v" long:"verbose"`
}

func TestBindPrimitiveScalars(t *testing.T) {
	t.Setenv("QUACK_TEST_PORT", "8080")

	target := new(primitiveScalarArgs)
	cmd := mustCommand(t, target)
	err := cmd.parse([]string{
		"--count", "-3",
		"--big", "9000000000",
		"--small", "-8",
		"--size", "65535",
		"--total", "18446744073709551615",
		"--ratio", "0.5",
		"--weight", "2.25",
		"--timeout", "1m30s",
		"--verbose",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if target.Name != "world" {
		t.Errorf("Name = %q, want default world", target.Name)
	}
	if target.Count != -3 {
		t.Errorf("Count = %d, want -3", target.Count)
	}
	if target.Big != 9000000000 {
		t.Errorf("Big = %d, want 9000000000", target.Big)
	}
	if target.Small != -8 {
		t.Errorf("Small = %d, want -8", target.Small)
	}
	if target.Port != 8080 {
		t.Errorf("Port = %d, want env value 8080", target.Port)
	}
	if target.Size != 65535 {
		t.Errorf("Size = %d, want 65535", target.Size)
	}
	if target.Total != 18446744073709551615 {
		t.Errorf("Total = %d, want max uint64", target.Total)
	}
	if target.Ratio != 0.5 {
		t.Errorf("Ratio = %v, want 0.5", target.Ratio)
	}
	if target.Weight != 2.25 {
		t.Errorf("Weight = %v, want 2.25", target.Weight)
	}
	if target.Timeout != 90*time.Second {
		t.Errorf("Timeout = %s, want 1m30s", target.Timeout)
	}
	if !target.Verbose {
		t.Error("Verbose = false, want true")
	}
}

func TestPrimitiveHelpMetadata(t *testing.T) {
	type args struct {
		Count int           `long:"count"`
		Scale float64       `long:"scale"`
		Wait  time.Duration `long:"wait"`
		Port  port          `long:"port"`
		Verb  bool          `long:"verb"`
		Tags  []string      `long:"tag"`
	}
	cmd := mustCommand(t, new(args))

	want := map[string]string{
		"count": "int",
		"scale": "float64",
		"wait":  "duration",
		"port":  "int",
		"verb":  "bool",
		"tag":   "string",
	}
	if len(cmd.flags) != len(want) {
		t.Fatalf("flags = %d, want %d", len(cmd.flags), len(want))
	}
	for _, f := range cmd.flags {
		if f.typeName != want[f.long] {
			t.Errorf("%s typeName = %q, want %q", f.long, f.typeName, want[f.long])
		}
	}
	if f := cmd.findFlag("verb"); f == nil || !f.boolFlag {
		t.Error("bool primitive was not classified as a switch")
	}
	if f := cmd.findFlag("tag"); f == nil || !f.repeated {
		t.Error("primitive slice was not classified as repeated")
	}
}

func TestPrimitiveBoolSwitch(t *testing.T) {
	type args struct {
		Verbose bool   `long:"verbose" default:"true"`
		Name    string `arg:"1"`
	}

	target := new(args)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--verbose", "file"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !target.Verbose {
		t.Error("Verbose = false, want true")
	}
	if target.Name != "file" {
		t.Errorf("Name = %q, want the following token", target.Name)
	}

	target = new(args)
	cmd = mustCommand(t, target)
	if err := cmd.parse([]string{"--verbose=false", "file"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Verbose {
		t.Error("Verbose = true, want explicit false")
	}

	target = new(args)
	cmd = mustCommand(t, target)
	if err := cmd.parse([]string{"file"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !target.Verbose {
		t.Error("Verbose = false, want default true")
	}
}

func TestBindPrimitiveSlices(t *testing.T) {
	type args struct {
		Tags  []string  `long:"tag" default:"seed"`
		Ports []int     `long:"port"`
		Rates []float64 `long:"rate"`
	}

	defaulted := new(args)
	if err := mustCommand(t, defaulted).parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(defaulted.Tags, []string{"seed"}) {
		t.Fatalf("Tags = %v, want [seed]", defaulted.Tags)
	}

	target := new(args)
	cmd := mustCommand(t, target)
	err := cmd.parse([]string{
		"--tag", "a", "--tag", "b",
		"--port", "1", "--port", "2",
		"--rate", "1.5", "--rate", "2",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tags, []string{"a", "b"}) {
		t.Errorf("Tags = %v, want [a b] (default replaced)", target.Tags)
	}
	if !slices.Equal(target.Ports, []int{1, 2}) {
		t.Errorf("Ports = %v, want [1 2]", target.Ports)
	}
	if !slices.Equal(target.Rates, []float64{1.5, 2}) {
		t.Errorf("Rates = %v, want [1.5 2]", target.Rates)
	}
}

func TestBindPrimitivePositionals(t *testing.T) {
	type args struct {
		Count int      `arg:"1"`
		Name  string   `arg:"2"`
		Rest  []string `arg:"*"`
	}
	target := new(args)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"7", "ada", "x", "y"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Count != 7 {
		t.Errorf("Count = %d, want 7", target.Count)
	}
	if target.Name != "ada" {
		t.Errorf("Name = %q, want ada", target.Name)
	}
	if !slices.Equal(target.Rest, []string{"x", "y"}) {
		t.Errorf("Rest = %v, want [x y]", target.Rest)
	}
}

func TestPrimitiveResetBetweenParses(t *testing.T) {
	type args struct {
		Count int      `long:"count" default:"2"`
		Tags  []string `long:"tag"`
	}
	target := new(args)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--count", "5", "--tag", "a"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := cmd.parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Count != 2 {
		t.Errorf("Count = %d, want the default reapplied", target.Count)
	}
	if len(target.Tags) != 0 {
		t.Errorf("Tags = %v, want empty", target.Tags)
	}
}

func TestPrimitiveParsableWins(t *testing.T) {
	type args struct {
		Value primitiveParsable `long:"value"`
	}
	target := new(args)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--value", "abcd"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Value != 4 {
		t.Errorf("Value = %d, want 4 (Parsable must win over the primitive binder)", target.Value)
	}
}

func TestPrimitiveParseErrors(t *testing.T) {
	type args struct {
		Count int           `long:"count"`
		Small int8          `long:"small"`
		U     uint16        `long:"u"`
		Ratio float64       `long:"ratio"`
		Wait  time.Duration `long:"wait"`
	}
	tests := []struct {
		name  string
		flag  string
		value string
	}{
		{"int", "--count", "many"},
		{"int8 overflow", "--small", "128"},
		{"uint negative", "--u", "-1"},
		{"float", "--ratio", "nope"},
		{"duration", "--wait", "soon"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := mustCommand(t, new(args))
			err := cmd.parse([]string{tt.flag, tt.value})
			if err == nil || !strings.Contains(err.Error(), "invalid value") {
				t.Fatalf("parse error = %v, want invalid value", err)
			}
		})
	}
}
