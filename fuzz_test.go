package quack

import "testing"

// fuzzParse drives a flag type's Parse method with arbitrary strings. Each
// type supplies its constructor, seed corpus, and a contract check.
func fuzzParse(
	f *testing.F,
	newTarget func() Parsable,
	seeds []string,
	check func(t *testing.T, target Parsable, raw string, err error),
) {
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		target := newTarget()
		check(t, target, raw, target.Parse(raw))
	})
}
