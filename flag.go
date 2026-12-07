package quack

import (
	"fmt"
	"strings"
)

type Flag struct {
	long       string
	short      string
	help       string
	rawDefault string
	env        string
	target     Parsable
}

type typer interface {
	TypeName() string
}

// label is how the flag appears in the left hand column of help output.
func (f *Flag) label() string {
	var name string
	switch {
	case f.short != "" && f.long != "":
		name = fmt.Sprintf("-%s, --%s", f.short, f.long)
	case f.short != "":
		name = "-" + f.short
	case f.long != "":
		// Pad long-only flags so their "--" lines up with flags that also
		// have a short form.
		name = "    --" + f.long
	default:
		return ""
	}

	if t := f.typeName(); t != "" {
		name += " <" + t + ">"
	}
	return name
}

func (f *Flag) sortKey() string {
	if f.long != "" {
		return f.long
	}
	return f.short
}

func (f *Flag) description() string {
	parts := make([]string, 0, 3)
	if f.help != "" {
		parts = append(parts, f.help)
	}
	if f.env != "" {
		parts = append(parts, "[env: "+f.env+"]")
	}
	if f.rawDefault != "" {
		parts = append(parts, f.defaultText())
	}
	return strings.Join(parts, " ")
}

func (f *Flag) defaultText() string {
	if f.typeName() == "string" {
		return fmt.Sprintf("[default: %q]", f.rawDefault)
	}
	return fmt.Sprintf("[default: %s]", f.rawDefault)
}

func (f *Flag) typeName() string {
	if t, ok := f.target.(typer); ok {
		return t.TypeName()
	}
	return ""
}

func (f *Flag) Repeated() bool {
	return false
}

func (f *Flag) Required() bool {
	return f.rawDefault == ""
}

func (f *Flag) MatchesArg(name string) bool {
	if f.long == name {
		return true
	}
	if f.short == name {
		return true
	}
	return false
}
