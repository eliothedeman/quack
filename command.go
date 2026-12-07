package quack

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"
)

type cmdCtx struct {
	name  string
	help  string
	flags []*flag
	fn    func([]string) error
}

type helper interface {
	Help() string
}

func (c *cmdCtx) run(args argList) error {
	if args.hasHelp() {
		fmt.Print(c.fmtHelp())
		return nil
	}
	rest, err := c.parse(args)
	if err != nil {
		return err
	}
	return c.fn([]string(rest))
}

func extractCommand[T any](name string, t *T) (*cmdCtx, error) {
	v := reflect.ValueOf(t).Elem()
	tp := v.Type()
	if tp.Kind() != reflect.Struct {
		return nil, fmt.Errorf("only structs can be commands, got %T", t)
	}

	cmd := &cmdCtx{name: name}
	if h, ok := any(t).(helper); ok {
		cmd.help = h.Help()
	}

	for i := range tp.NumField() {
		if f := extractField(tp.Field(i), v.Field(i)); f != nil {
			cmd.flags = append(cmd.flags, f)
		}
	}
	return cmd, nil
}

func extractField(sf reflect.StructField, v reflect.Value) *flag {
	if !sf.IsExported() {
		return nil
	}
	p, ok := v.Addr().Interface().(Parsable)
	if !ok {
		return nil
	}

	long := sf.Tag.Get("long")
	if long == "" {
		long = flagName(sf.Name)
	}

	return &flag{
		long:       long,
		short:      sf.Tag.Get("short"),
		help:       sf.Tag.Get("help"),
		rawDefault: sf.Tag.Get("default"),
		env:        sf.Tag.Get("env"),
		target:     p,
	}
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
				nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
				if prev != '-' && prev != '_' && (unicode.IsLower(prev) || unicode.IsDigit(prev) || nextIsLower) {
					b.WriteByte('-')
				}
			}
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
