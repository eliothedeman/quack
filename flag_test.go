package quack

import (
	"errors"
	"strconv"
	"testing"

	"github.com/eliothedeman/check"
)

type ptr[T any, TP interface {
	*T
	Parsable
}] struct {
	inner T
}

type basicCase[T comparable] struct {
	name  string
	input string
	want  T
	err   error
}

func (b basicCase[T]) run(t *testing.T) {
	t.Run(b.name, func(t *testing.T) {
		var x T
		err := any(&x).(Parsable).Parse(b.input)
		if !errors.Is(err, errors.Unwrap(b.err)) {
			t.Errorf("Unexpected error type '%s' want '%s'", err, b.err)
		}
		check.Eq(x, b.want)
	})
}
func errSyntax() error {
	return &strconv.NumError{
		Func: "strconv.ParseInt",
		Err:  strconv.ErrSyntax,
	}

}

func TestParseBasicTypes(t *testing.T) {
	tests := []basicCase[Int]{
		{
			"empty",
			"",
			Int(0),
			errSyntax(),
		},
		{
			"one",
			"1",
			Int(1),
			nil,
		},
		{
			"float",
			"0.1",
			Int(0),
			errSyntax(),
		},
		{
			"float",
			"0.1",
			Int(0),
			errSyntax(),
		},
	}
	for _, tc := range tests {
		tc.run(t)
	}

}
