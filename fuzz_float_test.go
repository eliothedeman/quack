package quack

import (
	"math"
	"strconv"
	"testing"
)

// FuzzFloatParse checks Float.Parse against strconv.ParseFloat.
func FuzzFloatParse(f *testing.F) {
	fuzzParse(
		f,
		func() Parsable { return new(Float) },
		[]string{
			"", "0", "-0", "0.0", "1.5", "-1.5", ".5", "5.",
			"1e309", "-1e309", "NaN", "nan", "Inf", "+Inf", "-Inf",
			"Infinity", "0x1p-2", "1_000.5", " 1",
		},
		func(t *testing.T, target Parsable, raw string, err error) {
			want, wantErr := strconv.ParseFloat(raw, 64)
			if (err != nil) != (wantErr != nil) {
				t.Fatalf("Parse(%q) error = %v, strconv error = %v", raw, err, wantErr)
			}
			if err != nil {
				if got := *target.(*Float); got != 0 {
					t.Fatalf("Parse(%q) failed but left target = %v, want 0", raw, got)
				}
				return
			}
			got := float64(*target.(*Float))
			if math.Float64bits(got) != math.Float64bits(want) {
				t.Fatalf("Parse(%q) = %v (%#x), want %v (%#x)", raw, got, math.Float64bits(got), want, math.Float64bits(want))
			}
		},
	)
}
