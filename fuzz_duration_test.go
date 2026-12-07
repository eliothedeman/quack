package quack

import (
	"testing"
	"time"
)

// FuzzDurationParse checks that Duration.Parse agrees with time.ParseDuration,
// both on the returned error and on the assigned duration value (which is zero
// whenever parsing fails).
func FuzzDurationParse(f *testing.F) {
	seeds := []string{
		"",
		"0",
		"0s",
		"1ns",
		"1us",
		"1µs",
		"1ms",
		"1.5s",
		"-1.5s",
		"1h30m",
		"-1h30m",
		"1d",
		"1",
		"s",
		"1s2m",
		"9223372036854775807ns",
		"9223372036854775808ns",
		"+1s",
		"1h30m0.5s",
		"0.5ns",
		"-0s",
		" 1s",
		"1S",
		"1h-1m",
		"+",
		"-",
		"1.2.3s",
		"1e3s",
		"inf",
		"NaN",
		"99999999999999999999h",
		"0x1s",
	}

	fuzzParse(f, func() Parsable { return new(Duration) }, seeds,
		func(t *testing.T, target Parsable, raw string, err error) {
			t.Helper()

			want, wantErr := time.ParseDuration(raw)
			if (err != nil) != (wantErr != nil) {
				t.Fatalf("Duration.Parse(%q) error = %v, time.ParseDuration error = %v", raw, err, wantErr)
			}

			got := time.Duration(*target.(*Duration))
			if got != want {
				t.Fatalf("Duration.Parse(%q) = %v, time.ParseDuration = %v", raw, got, want)
			}
		})
}
