package quack

import (
	"fmt"
	"reflect"
)

type cmdCtx struct {
	name  string
	help  string
	flags []*Flag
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
	vPtr := reflect.ValueOf(t)
	v := vPtr.Elem()
	tp := v.Type()
	if tp.Kind() != reflect.Struct {
		return nil, fmt.Errorf("Only structures are supported %T", t)
	}
	cmd := &cmdCtx{
		name: name,
	}
	if h, ok := any(t).(helper); ok {
		cmd.help = h.Help()
	}

	for i := range tp.NumField() {
		f := extractField(tp.Field(i), v.Field(i))
		if f != nil {
			cmd.flags = append(cmd.flags, f)
		}
	}

	return cmd, nil
}

func extractField(sf reflect.StructField, v reflect.Value) *Flag {

	if !sf.IsExported() {
		return nil
	}
	p, ok := v.Addr().Interface().(Parsable)
	if !ok {
		return nil
	}

	return &Flag{
		long:       sf.Tag.Get("long"),
		short:      sf.Tag.Get("short"),
		rawDefault: sf.Tag.Get("default"),
		env:        sf.Tag.Get("env"),
		help:       sf.Tag.Get("help"),
		target:     p,
	}
}
