package quack

import (
	"fmt"
	"os"
	"strings"
)

// parse applies defaults and environment overrides, binds named flags, then
// assigns positional arguments.
func (c *cmdCtx) parse(args argList) error {
	for _, f := range c.flags {
		f.seen = false
		f.reset()
		if err := f.applyDefault(); err != nil {
			return err
		}
		if err := f.applyEnv(); err != nil {
			return err
		}
	}
	for _, f := range c.pos {
		f.reset()
	}
	if c.tail != nil {
		c.tail.reset()
	}

	rest := make(argList, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			rest = append(rest, args[i+1:]...)
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			rest = append(rest, arg)
			continue
		}

		raw := strings.TrimPrefix(arg, "-")
		raw = strings.TrimPrefix(raw, "-")
		name, value, inline := strings.Cut(raw, "=")
		f := c.findFlag(name)
		if f == nil {
			return fmt.Errorf("unknown flag %q", arg)
		}

		if !f.seen {
			f.reset()
		}
		f.seen = true

		if f.boolFlag {
			if !inline {
				value = "true"
			}
		} else if !inline {
			if i+1 == len(args) {
				return fmt.Errorf("flag %q needs a value", arg)
			}
			i++
			value = args[i]
		}

		if err := f.set(value); err != nil {
			return fmt.Errorf("invalid value %q for %q: %w", value, arg, err)
		}
	}

	return c.bindPositionals(rest)
}

func (c *cmdCtx) bindPositionals(args argList) error {
	for i, f := range c.pos {
		if i >= len(args) {
			return fmt.Errorf("missing argument %s", f.argLabelPlain())
		}
		if err := f.set(string(args[i])); err != nil {
			return fmt.Errorf("invalid value %q for %s: %w", args[i], f.argLabelPlain(), err)
		}
	}

	rest := args[len(c.pos):]
	if c.tail != nil {
		for _, arg := range rest {
			if err := c.tail.set(string(arg)); err != nil {
				return fmt.Errorf("invalid value %q for %s: %w", arg, c.tail.argLabelPlain(), err)
			}
		}
		if c.tail.tailRequired && len(rest) == 0 {
			return fmt.Errorf("missing argument %s", c.tail.argLabel())
		}
		return nil
	}

	if len(rest) > 0 {
		return fmt.Errorf("unexpected argument %q", rest[0])
	}
	return nil
}

func (c *cmdCtx) findFlag(name string) *flag {
	for _, f := range c.flags {
		if f.matchesArg(name) {
			return f
		}
	}
	return nil
}

func (f *flag) applyDefault() error {
	if f.rawDefault == "" {
		return nil
	}
	f.reset()
	if err := f.set(f.rawDefault); err != nil {
		return fmt.Errorf("invalid default %q for %s: %w", f.rawDefault, f.name(), err)
	}
	return nil
}

func (f *flag) applyEnv() error {
	if f.env == "" {
		return nil
	}
	value, ok := os.LookupEnv(f.env)
	if !ok {
		return nil
	}
	f.reset()
	if err := f.set(value); err != nil {
		return fmt.Errorf("invalid value in %s for %s: %w", f.env, f.name(), err)
	}
	return nil
}
