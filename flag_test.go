package quack

import (
	"testing"
	"time"
)

func TestIntParse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Int
		wantErr bool
	}{
		{"zero", "0", 0, false},
		{"negative", "-12", -12, false},
		{"empty", "", 0, true},
		{"float", "0.1", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Int(99)
			err := got.Parse(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %t", tt.raw, err, tt.wantErr)
			}
			want := tt.want
			if tt.wantErr {
				want = 99
			}
			if got != want {
				t.Fatalf("Parse(%q) = %d, want %d", tt.raw, got, want)
			}
		})
	}
}

func TestBoolParse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Bool
		wantErr bool
	}{
		{"true", "true", true, false},
		{"false", "false", false, false},
		{"one", "1", true, false},
		{"zero", "0", false, false},
		{"empty", "", false, true},
		{"text", "yes", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Bool(true)
			err := got.Parse(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %t", tt.raw, err, tt.wantErr)
			}
			want := tt.want
			if tt.wantErr {
				want = true
			}
			if got != want {
				t.Fatalf("Parse(%q) = %t, want %t", tt.raw, got, want)
			}
		})
	}
}

func TestFloatParse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Float
		wantErr bool
	}{
		{"decimal", "1.5", 1.5, false},
		{"negative", "-2", -2, false},
		{"empty", "", 0, true},
		{"text", "nope", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Float(99)
			err := got.Parse(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %t", tt.raw, err, tt.wantErr)
			}
			want := tt.want
			if tt.wantErr {
				want = 99
			}
			if got != want {
				t.Fatalf("Parse(%q) = %v, want %v", tt.raw, got, want)
			}
		})
	}
}

func TestStringParse(t *testing.T) {
	got := String("old")
	if err := got.Parse("new value"); err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got != "new value" {
		t.Fatalf("Parse = %q, want %q", got, "new value")
	}
}

func TestDurationParse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Duration
		wantErr bool
	}{
		{"hours", "1h30m", Duration(90 * time.Minute), false},
		{"invalid", "1d", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Duration(99)
			err := got.Parse(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, wantErr %t", tt.raw, err, tt.wantErr)
			}
			want := tt.want
			if tt.wantErr {
				want = 99
			}
			if got != want {
				t.Fatalf("Parse(%q) = %v, want %v", tt.raw, got, want)
			}
		})
	}
}

func TestFlagLabel(t *testing.T) {
	tests := []struct {
		name string
		f    flag
		want string
	}{
		{"short and long", flag{short: "o", long: "output", typeName: "string"}, "-o, --output <string>"},
		{"long only", flag{long: "output", typeName: "string"}, "    --output <string>"},
		{"bool", flag{short: "v", long: "verbose", boolFlag: true}, "-v, --verbose"},
		{"repeated", flag{long: "tag", typeName: "string", repeated: true}, "    --tag <string>..."},
		{"unnamed", flag{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f.label(); got != tt.want {
				t.Fatalf("label() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFlagDescription(t *testing.T) {
	f := flag{
		help:       "output path",
		required:   true,
		env:        "OUT",
		rawDefault: "out.txt",
		typeName:   "string",
	}
	want := `output path [required] [env: OUT] [default: "out.txt"]`
	if got := f.description(); got != want {
		t.Fatalf("description() = %q, want %q", got, want)
	}
}

func TestMatchesArgRejectsEmpty(t *testing.T) {
	f := flag{long: "name"}
	if f.matchesArg("") {
		t.Fatal("matchesArg accepted an empty flag name")
	}
}
