package quack

import (
	"strconv"
	"testing"
)

// FuzzBoolParse checks Bool.Parse against strconv.ParseBool.
func FuzzBoolParse(f *testing.F) {
	fuzzParse(f, func() Parsable { return new(Bool) }, []string{
		"", "true", "false", "1", "0", "t", "f", "T", "F",
		"TRUE", "FALSE", "yes", "no", "2",
	}, func(t *testing.T, target Parsable, raw string, err error) {
		want, wantErr := strconv.ParseBool(raw)
		if (err != nil) != (wantErr != nil) {
			t.Fatalf("Parse(%q) error = %v, strconv error = %v", raw, err, wantErr)
		}
		got := bool(*target.(*Bool))
		if err != nil {
			if got {
				t.Fatalf("Parse(%q) failed but left true", raw)
			}
			return
		}
		if got != want {
			t.Fatalf("Parse(%q) = %t, want %t", raw, got, want)
		}
	})
}
