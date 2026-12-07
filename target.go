package quack

import (
	"strconv"
	"time"

	"golang.org/x/exp/constraints"
)

// Parsable is implemented by flag values that can parse a command-line string.
type Parsable interface {
	Parse(raw string) error
}

// Bool is a boolean switch flag.
type Bool bool

// Parse implements Parsable.
func (b *Bool) Parse(raw string) error {
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return err
	}
	*b = Bool(v)
	return nil
}

// TypeName returns the placeholder used in help output.
func (*Bool) TypeName() string { return "bool" }

// IsBool marks the flag as taking no value.
func (*Bool) IsBool() bool { return true }

// Int is an int64 flag value.
type Int int64

// Parse implements Parsable.
func (i *Int) Parse(raw string) error {
	tmp, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return err
	}

	*i = Int(tmp)
	return nil
}

// As converts the value to T.
func (i *Int) As[T constraints.Integer | constraints.Float]() T {
	return T(*i)
}

// TypeName returns the placeholder used in help output.
func (*Int) TypeName() string { return "int" }

// Float is a float64 flag value.
type Float float64

// Parse implements Parsable.
func (f *Float) Parse(raw string) error {
	tmp, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return err
	}
	*f = Float(tmp)
	return nil
}

// TypeName returns the placeholder used in help output.
func (*Float) TypeName() string { return "float" }

// String is a string flag value.
type String string

// Parse implements Parsable.
func (s *String) Parse(raw string) error {
	*s = String(raw)
	return nil
}

// TypeName returns the placeholder used in help output.
func (*String) TypeName() string { return "string" }

// Duration is a time.Duration flag value.
type Duration time.Duration

// Parse implements Parsable.
func (d *Duration) Parse(raw string) error {
	tmp, err := time.ParseDuration(raw)
	if err != nil {
		return err
	}
	*d = Duration(tmp)
	return nil
}

// TypeName returns the placeholder used in help output.
func (*Duration) TypeName() string { return "duration" }
