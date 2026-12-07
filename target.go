package quack

import (
	"strconv"
	"time"

	"golang.org/x/exp/constraints"
)

type Parsable interface {
	Parse(raw string) error
}

type Int int64

func (i *Int) Parse(raw string) error {
	tmp, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return err
	}

	*i = Int(tmp)
	return nil
}

func (i *Int) As[T constraints.Integer | constraints.Float]() T {
	return T(*i)
}

func (*Int) TypeName() string { return "int" }

type Float float64

func (f *Float) Parse(raw string) error {
	tmp, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return err
	}
	*f = Float(tmp)
	return nil
}

func (*Float) TypeName() string { return "float" }

type String string

func (s *String) Parse(raw string) error {
	*s = String(raw)
	return nil
}

func (*String) TypeName() string { return "string" }

type Duration time.Duration

func (d *Duration) Parse(raw string) error {
	tmp, err := time.ParseDuration(raw)
	*d = Duration(tmp)
	return err
}

func (*Duration) TypeName() string { return "duration" }
