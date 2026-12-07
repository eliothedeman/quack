package quack

import (
	"fmt"
	"os"
	"strings"
)

// parse applies defaults and environment overrides, then binds flag
// arguments. It returns the arguments that were not consumed by flags.
func (c *cmdCtx) parse(args argList) (argList, error) {
	for _, f := range c.flags {
		if err := f.applyDefault(); err != nil {
			return nil, err
		}
		if err := f.applyEnv(); err != nil {
			return nil, err
		}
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
		flag := c.findFlag(name)
		if flag == nil {
			return nil, fmt.Errorf("unknown flag %q", arg)
		}
		if !inline {
			if i+1 == len(args) {
				return nil, fmt.Errorf("flag %q needs a value", arg)
			}
			i++
			value = args[i]
		}
		if err := flag.target.Parse(value); err != nil {
			return nil, fmt.Errorf("invalid value %q for %q: %w", value, arg, err)
		}
	}
	return rest, nil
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
	if err := f.target.Parse(f.rawDefault); err != nil {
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
	if err := f.target.Parse(value); err != nil {
		return fmt.Errorf("invalid value in %s for %s: %w", f.env, f.name(), err)
	}
	return nil
}

func (f *flag) name() string {
	if f.long != "" {
		return "--" + f.long
	}
	if f.short != "" {
		return "-" + f.short
	}
	return "flag"
}
