package quack

import (
	"strconv"
	"testing"
)

func FuzzIntParse(f *testing.F) {
	seeds := []string{
		"", "0", "-0", "1", "-1", "+1", " 1", "1 ", "1.0", "0x10", "1e3",
		"9223372036854775807", "-9223372036854775808", "9223372036854775808",
		"1_000", "07", "1e", "+", "-", "--1", "  42  ", "\t7", "1\n", "0b101",
		"-9223372036854775809", "18446744073709551616",
	}
	fuzzParse(f, func() Parsable {
		return new(Int)
	}, seeds, func(t *testing.T, target Parsable, raw string, err error) {
		want, wantErr := strconv.ParseInt(raw, 10, 64)
		if (err != nil) != (wantErr != nil) {
			t.Fatalf("Parse(%q) error = %v, want error %v", raw, err, wantErr)
		}
		if err != nil {
			if got := *target.(*Int); got != 0 {
				t.Fatalf("Parse(%q) left value %d after error, want 0", raw, got)
			}
			return
		}
		if got := int64(*target.(*Int)); got != want {
			t.Fatalf("Parse(%q) = %d, want %d", raw, got, want)
		}
	})
}
