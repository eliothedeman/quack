package quack

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type cmdCtx struct {
	name   string
	help   string
	flags  []*flag
	pos    []*flag
	tail   *flag
	fn     func(context.Context) error
	target any
}

type helper interface {
	Help() string
}

type validatable interface {
	Validate() error
}

type valueless interface {
	IsBool() bool
}

func (c *cmdCtx) run(ctx context.Context, args argList) error {
	if args.hasHelp() {
		fmt.Print(c.fmtHelp())
		return nil
	}
	if err := c.parse(args); err != nil {
		return err
	}
	for _, f := range c.flags {
		if f.required && !f.seen {
			return fmt.Errorf("required flag %s was not provided", f.name())
		}
	}
	if v, ok := c.target.(validatable); ok {
		if err := v.Validate(); err != nil {
			return err
		}
	}
	return c.fn(ctx)
}

func extractCommand[T any](name string, t *T) (*cmdCtx, error) {
	v := reflect.ValueOf(t).Elem()
	tp := v.Type()
	if tp.Kind() != reflect.Struct {
		return nil, fmt.Errorf("only structs can be commands, got %T", t)
	}

	cmd := &cmdCtx{name: name, target: t}
	if h, ok := any(t).(helper); ok {
		cmd.help = h.Help()
	}

	raw, err := extractFields(v, tp)
	if err != nil {
		return nil, err
	}
	cmd.flags, cmd.pos, cmd.tail, err = splitFields(raw)
	if err != nil {
		return nil, err
	}
	return cmd, nil
}

func extractFields(v reflect.Value, t reflect.Type) ([]*flag, error) {
	var out []*flag
	for i := range t.NumField() {
		sf := t.Field(i)
		fv := v.Field(i)

		if sf.Anonymous && sf.Type.Kind() == reflect.Struct {
			if !sf.IsExported() {
				return nil, fmt.Errorf("embedded field %s must be exported", sf.Name)
			}
			nested, err := extractFields(fv, sf.Type)
			if err != nil {
				return nil, err
			}
			out = append(out, nested...)
			continue
		}
		if sf.Anonymous && sf.Type.Kind() == reflect.Pointer && sf.Type.Elem().Kind() == reflect.Struct {
			return nil, fmt.Errorf("embedded field %s: pointer embeds are not supported", sf.Name)
		}
		if !sf.IsExported() {
			continue
		}

		f, err := extractField(sf, fv)
		if err != nil {
			return nil, err
		}
		if f != nil {
			out = append(out, f)
		}
	}
	return out, nil
}

func extractField(sf reflect.StructField, v reflect.Value) (*flag, error) {
	help := sf.Tag.Get("help")
	if raw, ok := sf.Tag.Lookup("arg"); ok {
		return extractPositional(sf, v, raw, help)
	}
	return extractNamed(sf, v, help)
}

func extractNamed(sf reflect.StructField, v reflect.Value, help string) (*flag, error) {
	set, reset, typeName, repeated, boolFlag, err := bindField(sf, v)
	if err != nil {
		return nil, err
	}

	required := false
	if raw, ok := sf.Tag.Lookup("required"); ok {
		required, err = strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("field %s: invalid required tag %q", sf.Name, raw)
		}
	}

	long := sf.Tag.Get("long")
	if long == "" {
		long = flagName(sf.Name)
	}
	rawDefault, hasDefault := sf.Tag.Lookup("default")
	env, hasEnv := sf.Tag.Lookup("env")
	if required && (hasDefault || hasEnv) {
		return nil, fmt.Errorf("field %s: required cannot be combined with default or env", sf.Name)
	}

	return &flag{
		long:        long,
		short:       sf.Tag.Get("short"),
		help:        help,
		rawDefault:  rawDefault,
		env:         env,
		required:    required,
		boolFlag:    boolFlag,
		repeated:    repeated,
		typeName:    typeName,
		set:         set,
		reset:       reset,
		field:       sf.Name,
		displayName: long,
	}, nil
}

func extractPositional(sf reflect.StructField, v reflect.Value, raw, help string) (*flag, error) {
	for _, key := range []string{"long", "short", "default", "env", "required"} {
		if _, ok := sf.Tag.Lookup(key); ok {
			return nil, fmt.Errorf("field %s: %q cannot be combined with arg", sf.Name, key)
		}
	}

	set, reset, typeName, repeated, boolFlag, err := bindField(sf, v)
	if err != nil {
		return nil, err
	}
	isSlice := v.Kind() == reflect.Slice

	f := &flag{
		help:        help,
		boolFlag:    boolFlag,
		repeated:    repeated,
		typeName:    typeName,
		set:         set,
		reset:       reset,
		field:       sf.Name,
		displayName: flagName(sf.Name),
	}

	switch raw {
	case "*", "+":
		if !repeated && !isSlice {
			return nil, fmt.Errorf("field %s: arg:%s requires a slice", sf.Name, raw)
		}
		f.tail = true
		f.tailRequired = raw == "+"
	case "":
		return nil, fmt.Errorf("field %s: arg must be a position, *, or +", sf.Name)
	default:
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return nil, fmt.Errorf("field %s: invalid arg position %q", sf.Name, raw)
		}
		if repeated || isSlice {
			return nil, fmt.Errorf("field %s: fixed positionals must be scalar; use * or +", sf.Name)
		}
		f.arg = n
	}
	return f, nil
}

func bindField(sf reflect.StructField, v reflect.Value) (func(string) error, func(), string, bool, bool, error) {
	if !v.CanAddr() {
		return nil, nil, "", false, false, fmt.Errorf("field %s: value is not addressable", sf.Name)
	}

	p := v.Addr().Interface()
	if kind := classifyValue(p); kind != valueNone {
		set := func(raw string) error { return parseInto(p, raw) }
		reset := func() {}
		if kind == valueFlag {
			reset = func() {
				if r, ok := p.(resetter); ok {
					r.Reset()
					return
				}
				v.Set(reflect.Zero(v.Type()))
			}
		}
		return set, reset, typeNameOf(p), false, isBoolValue(p), nil
	}

	if isPrimitive(v.Type()) {
		set := func(raw string) error { return parsePrimitive(v, raw) }
		return set, zeroReset(v), primitiveTypeName(v.Type()), false, v.Kind() == reflect.Bool, nil
	}

	if v.Kind() == reflect.Slice {
		elem := v.Type().Elem()
		probe := reflect.New(elem).Interface()
		if kind := classifyValue(probe); kind != valueNone {
			set := func(raw string) error {
				ev := reflect.New(elem)
				if err := parseInto(ev.Interface(), raw); err != nil {
					return err
				}
				v.Set(reflect.Append(v, ev.Elem()))
				return nil
			}
			return set, zeroReset(v), typeNameOf(probe), true, false, nil
		}
		if isPrimitive(elem) {
			set := func(raw string) error {
				ev := reflect.New(elem)
				if err := parsePrimitive(ev.Elem(), raw); err != nil {
					return err
				}
				v.Set(reflect.Append(v, ev.Elem()))
				return nil
			}
			return set, zeroReset(v), primitiveTypeName(elem), true, false, nil
		}
		return nil, nil, "", false, false, fmt.Errorf(
			"field %s: []%s elements are not primitives and do not implement Parsable, flag.Value, or encoding.TextUnmarshaler",
			sf.Name, elem,
		)
	}

	return nil, nil, "", false, false, fmt.Errorf(
		"field %s: %T is not a primitive and does not implement Parsable, flag.Value, or encoding.TextUnmarshaler",
		sf.Name, p,
	)
}

type flagValue interface {
	Set(string) error
	String() string
}

type textUnmarshaler interface {
	UnmarshalText([]byte) error
}

type boolFlagValue interface {
	IsBoolFlag() bool
}

type resetter interface {
	Reset()
}

type valueKind uint8

const (
	valueNone valueKind = iota
	valueParsable
	valueFlag
	valueText
)

func classifyValue(p any) valueKind {
	switch p.(type) {
	case Parsable:
		return valueParsable
	case flagValue:
		return valueFlag
	case textUnmarshaler:
		return valueText
	default:
		return valueNone
	}
}

var durationType = reflect.TypeOf(time.Duration(0))

// isPrimitive reports whether t binds directly from a command-line string.
// Named types with a primitive underlying type bind the same way, except that
// time.Duration parses duration syntax rather than an integer.
func isPrimitive(t reflect.Type) bool {
	if t == durationType {
		return true
	}
	switch t.Kind() {
	case reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}

// primitiveTypeName returns the placeholder shown for a primitive in help.
func primitiveTypeName(t reflect.Type) string {
	if t == durationType {
		return "duration"
	}
	return t.Kind().String()
}

// parsePrimitive parses raw into v, which must hold a primitive value.
func parsePrimitive(v reflect.Value, raw string) error {
	t := v.Type()
	if t == durationType {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return err
		}
		v.SetInt(int64(d))
		return nil
	}

	switch t.Kind() {
	case reflect.String:
		v.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, t.Bits())
		if err != nil {
			return err
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n, err := strconv.ParseUint(raw, 10, t.Bits())
		if err != nil {
			return err
		}
		v.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(raw, t.Bits())
		if err != nil {
			return err
		}
		v.SetFloat(f)
	default:
		return fmt.Errorf("%s is not a primitive type", t)
	}
	return nil
}

func zeroReset(v reflect.Value) func() {
	return func() { v.Set(reflect.Zero(v.Type())) }
}

func parseInto(p any, raw string) error {
	switch v := p.(type) {
	case Parsable:
		return v.Parse(raw)
	case flagValue:
		return v.Set(raw)
	case textUnmarshaler:
		return v.UnmarshalText([]byte(raw))
	default:
		return fmt.Errorf("%T does not implement Parsable, flag.Value, or encoding.TextUnmarshaler", p)
	}
}

func isBoolValue(p any) bool {
	if b, ok := p.(valueless); ok && b.IsBool() {
		return true
	}
	if b, ok := p.(boolFlagValue); ok && b.IsBoolFlag() {
		return true
	}
	return false
}

func typeNameOf(p any) string {
	if t, ok := p.(typer); ok {
		return t.TypeName()
	}
	return ""
}

func splitFields(all []*flag) ([]*flag, []*flag, *flag, error) {
	var flags, fixed []*flag
	var tail *flag
	longs := make(map[string]string)
	shorts := make(map[string]string)
	positions := make(map[int]string)

	for _, f := range all {
		if !f.isPositional() {
			if f.long != "" {
				if prev, ok := longs[f.long]; ok {
					return nil, nil, nil, fmt.Errorf("duplicate flag --%s in fields %s and %s", f.long, prev, f.field)
				}
				longs[f.long] = f.field
			}
			if f.short != "" {
				if prev, ok := shorts[f.short]; ok {
					return nil, nil, nil, fmt.Errorf("duplicate flag -%s in fields %s and %s", f.short, prev, f.field)
				}
				shorts[f.short] = f.field
			}
			flags = append(flags, f)
			continue
		}
		if f.tail {
			if tail != nil {
				return nil, nil, nil, fmt.Errorf("multiple variadic positional fields %s and %s", tail.field, f.field)
			}
			tail = f
			continue
		}
		if prev, ok := positions[f.arg]; ok {
			return nil, nil, nil, fmt.Errorf("duplicate positional %d in fields %s and %s", f.arg, prev, f.field)
		}
		positions[f.arg] = f.field
		fixed = append(fixed, f)
	}

	slices.SortFunc(fixed, func(a, b *flag) int {
		return a.arg - b.arg
	})
	for i, f := range fixed {
		if f.arg != i+1 {
			return nil, nil, nil, fmt.Errorf("positional indices must be contiguous from 1; missing %d", i+1)
		}
	}
	return flags, fixed, tail, nil
}

// flagName converts a Go field name to a kebab-case flag name.
func flagName(field string) string {
	runes := []rune(field)
	var b strings.Builder

	for i, r := range runes {
		switch {
		case r == '_':
			b.WriteByte('-')
		case unicode.IsUpper(r):
			if i > 0 {
				prev := runes[i-1]
				switch {
				case unicode.IsLower(prev) || unicode.IsDigit(prev):
					b.WriteByte('-')
				case unicode.IsUpper(prev):
					upperLen := 1
					for j := i - 1; j >= 0 && unicode.IsUpper(runes[j]); j-- {
						upperLen++
					}
					lowerLen := 0
					for j := i + 1; j < len(runes) && unicode.IsLower(runes[j]); j++ {
						lowerLen++
					}
					if upperLen > 2 && lowerLen >= 2 {
						b.WriteByte('-')
					}
				}
			}
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
