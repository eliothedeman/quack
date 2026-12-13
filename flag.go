package quack

import (
	"fmt"
	"strings"
)

type typer interface {
	TypeName() string
}

type flag struct {
	long       string
	short      string
	help       string
	rawDefault string
	env        string
	required   bool

	boolFlag bool
	repeated bool
	typeName string
	set      func(string) error
	reset    func()
	seen     bool

	field        string
	displayName  string
	arg          int
	tail         bool
	tailRequired bool
}

func (f *flag) isPositional() bool {
	return f.arg > 0 || f.tail
}

func (f *flag) name() string {
	if f.long != "" {
		return "--" + f.long
	}
	if f.short != "" {
		return "-" + f.short
	}
	return f.displayName
}

func (f *flag) argLabelPlain() string {
	return "<" + f.displayName + ">"
}

func (f *flag) argLabel() string {
	label := f.argLabelPlain()
	if f.tail {
		label += "..."
	}
	return label
}

// label is how the flag appears in the left hand column of named flag help.
func (f *flag) label() string {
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

	if !f.boolFlag && f.typeName != "" {
		name += " <" + f.typeName + ">"
	}
	if f.repeated {
		name += "..."
	}
	return name
}

func (f *flag) sortKey() string {
	if f.long != "" {
		return f.long
	}
	if f.short != "" {
		return f.short
	}
	return f.displayName
}

func (f *flag) description() string {
	parts := make([]string, 0, 4)
	if f.help != "" {
		parts = append(parts, f.help)
	}
	if f.required || f.tailRequired {
		parts = append(parts, "[required]")
	}
	if f.env != "" {
		parts = append(parts, "[env: "+f.env+"]")
	}
	if f.rawDefault != "" {
		parts = append(parts, f.defaultText())
	}
	return strings.Join(parts, " ")
}

func (f *flag) defaultText() string {
	if f.typeName == "string" {
		return fmt.Sprintf("[default: %q]", f.rawDefault)
	}
	return fmt.Sprintf("[default: %s]", f.rawDefault)
}

func (f *flag) matchesArg(name string) bool {
	if name == "" {
		return false
	}
	return f.long == name || f.short == name
}
