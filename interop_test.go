package quack

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type textValue struct {
	Text string
}

func (t *textValue) UnmarshalText(raw []byte) error {
	if string(raw) == "bad" {
		return errors.New("bad text")
	}
	t.Text = string(raw)
	return nil
}

func (*textValue) TypeName() string { return "text" }

type flagValueString struct {
	Values []string
}

func (f *flagValueString) String() string { return strings.Join(f.Values, ",") }

func (f *flagValueString) Set(raw string) error {
	if raw == "bad" {
		return errors.New("bad flag value")
	}
	f.Values = append(f.Values, raw)
	return nil
}

type boolValueFlag bool

func (b *boolValueFlag) String() string { return strconv.FormatBool(bool(*b)) }

func (b *boolValueFlag) Set(raw string) error {
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return err
	}
	*b = boolValueFlag(v)
	return nil
}

func (*boolValueFlag) IsBoolFlag() bool { return true }

type namedSlice []string

func (n *namedSlice) String() string { return strings.Join(*n, ",") }

func (n *namedSlice) Set(raw string) error {
	*n = append(*n, raw)
	return nil
}

type allValue struct {
	Via string
}

func (a *allValue) Parse(raw string) error {
	a.Via = "parse:" + raw
	return nil
}

func (a *allValue) Set(raw string) error {
	a.Via = "set:" + raw
	return nil
}

func (a *allValue) String() string { return a.Via }

func (a *allValue) UnmarshalText(raw []byte) error {
	a.Via = "text:" + string(raw)
	return nil
}

type setAndText struct {
	Via string
}

func (s *setAndText) String() string { return s.Via }

func (s *setAndText) Set(raw string) error {
	s.Via = "set:" + raw
	return nil
}

func (s *setAndText) UnmarshalText(raw []byte) error {
	s.Via = "text:" + string(raw)
	return nil
}

func TestBindTextUnmarshaler(t *testing.T) {
	type args struct {
		Endpoint textValue `long:"endpoint"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--endpoint", "https://example.com"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Endpoint.Text != "https://example.com" {
		t.Fatalf("Endpoint = %q", target.Endpoint.Text)
	}
	if cmd.flags[0].typeName != "text" {
		t.Fatalf("typeName = %q, want text", cmd.flags[0].typeName)
	}
}

func TestBindFlagValue(t *testing.T) {
	type args struct {
		Tag flagValueString `long:"tag"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--tag", "a", "--tag", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tag.Values, []string{"a", "b"}) {
		t.Fatalf("Tag = %v, want [a b]", target.Tag.Values)
	}
}

func TestFlagValueDefaultReset(t *testing.T) {
	type args struct {
		Tag flagValueString `long:"tag" default:"seed"`
	}

	defaulted := new(args)
	if err := mustCommand(t, defaulted).parse(nil); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(defaulted.Tag.Values, []string{"seed"}) {
		t.Fatalf("Tag = %v, want [seed]", defaulted.Tag.Values)
	}

	target := new(args)
	cmd := mustCommand(t, target)
	if err := cmd.parse([]string{"--tag", "a", "--tag", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal(target.Tag.Values, []string{"a", "b"}) {
		t.Fatalf("Tag = %v, want [a b] (default replaced, values appended)", target.Tag.Values)
	}
}

func TestBindFlagValueBool(t *testing.T) {
	type args struct {
		Verbose boolValueFlag `long:"verbose"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--verbose"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !bool(target.Verbose) {
		t.Fatal("Verbose = false, want true")
	}

	target = new(args)
	cmd = mustCommand(t, target)
	if err := cmd.parse([]string{"--verbose=false"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if bool(target.Verbose) {
		t.Fatal("Verbose = true, want false")
	}
}

func TestBindFlagValueBoolDoesNotConsume(t *testing.T) {
	type args struct {
		Verbose boolValueFlag `long:"verbose"`
		Name    String        `arg:"1"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--verbose", "false"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !bool(target.Verbose) {
		t.Fatal("Verbose = false, want true")
	}
	if target.Name != "false" {
		t.Fatalf("Name = %q, want positional false", target.Name)
	}
}

func TestBindNamedSliceFlagValue(t *testing.T) {
	type args struct {
		Tags namedSlice `long:"tag"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--tag", "a", "--tag", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal([]string(target.Tags), []string{"a", "b"}) {
		t.Fatalf("Tags = %v, want [a b]", target.Tags)
	}
	if cmd.flags[0].repeated {
		t.Fatal("named slice flag.Value was treated as a repeated slice field")
	}
}

func TestBindNamedSlicePositionalTail(t *testing.T) {
	type args struct {
		Tags namedSlice `arg:"*"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if cmd.tail == nil {
		t.Fatal("named slice was not classified as the positional tail")
	}
	if err := cmd.parse([]string{"a", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !slices.Equal([]string(target.Tags), []string{"a", "b"}) {
		t.Fatalf("Tags = %v, want [a b]", target.Tags)
	}
}

func TestBindSliceOfTextUnmarshaler(t *testing.T) {
	type args struct {
		Endpoints []textValue `long:"endpoint"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--endpoint", "a", "--endpoint", "b"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(target.Endpoints) != 2 || target.Endpoints[0].Text != "a" || target.Endpoints[1].Text != "b" {
		t.Fatalf("Endpoints = %+v, want a then b", target.Endpoints)
	}
}

func TestBindPrecedence(t *testing.T) {
	type args struct {
		Value allValue `long:"value"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--value", "x"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Value.Via != "parse:x" {
		t.Fatalf("Via = %q, want parse:x (Parsable must win)", target.Value.Via)
	}
}

func TestBindFlagValueBeforeText(t *testing.T) {
	type args struct {
		Value setAndText `long:"value"`
	}
	target := new(args)
	cmd := mustCommand(t, target)

	if err := cmd.parse([]string{"--value", "x"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if target.Value.Via != "set:x" {
		t.Fatalf("Via = %q, want set:x (flag.Value must win over TextUnmarshaler)", target.Value.Via)
	}
}

func TestBindInteropErrors(t *testing.T) {
	t.Run("text unmarshaler", func(t *testing.T) {
		type args struct {
			Endpoint textValue `long:"endpoint"`
		}
		cmd := mustCommand(t, new(args))
		err := cmd.parse([]string{"--endpoint", "bad"})
		if err == nil || !strings.Contains(err.Error(), "bad text") {
			t.Fatalf("parse error = %v, want bad text", err)
		}
	})

	t.Run("flag value", func(t *testing.T) {
		type args struct {
			Tag flagValueString `long:"tag"`
		}
		cmd := mustCommand(t, new(args))
		err := cmd.parse([]string{"--tag", "bad"})
		if err == nil || !strings.Contains(err.Error(), "bad flag value") {
			t.Fatalf("parse error = %v, want bad flag value", err)
		}
	})

	t.Run("text unmarshaler slice", func(t *testing.T) {
		type args struct {
			Endpoints []textValue `long:"endpoint"`
		}
		cmd := mustCommand(t, new(args))
		err := cmd.parse([]string{"--endpoint", "a", "--endpoint", "bad"})
		if err == nil || !strings.Contains(err.Error(), "bad text") {
			t.Fatalf("parse error = %v, want bad text", err)
		}
	})
}
