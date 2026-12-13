package quack

import "testing"

// FuzzStringParse checks that String.Parse accepts every input verbatim.
// A plain Go string is the reference representation: no decoding, trimming, or
// validation happens for String, so Parse must always succeed and store raw.
func FuzzStringParse(f *testing.F) {
	seeds := []string{
		"",
		"hello",
		"with spaces",
		"--flag",
		"-",
		"0",
		"null\x00byte",
		"日本語",
		"line\nbreak",
		"tab\there",
		"\xff\xfe", // invalid UTF-8 must survive unchanged
		" leading and trailing ",
	}

	fuzzParse(
		f,
		func() Parsable { return new(String) },
		seeds,
		func(t *testing.T, target Parsable, raw string, err error) {
			if err != nil {
				t.Fatalf("String.Parse(%q) returned error: %v", raw, err)
			}

			// Standard-library reference: a string value is the raw bytes as-is.
			ref := raw
			if got := string(*target.(*String)); got != ref {
				t.Fatalf("String.Parse(%q) stored %q, want %q", raw, got, ref)
			}
		},
	)
}
