package quack

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"golang.org/x/term"
)

const defaultHelpWidth = 80

// helpDoc is the content of a help screen. Layout lives in layout.go so that
// the code below only has to decide what to show.
type helpDoc struct {
	usage    string
	summary  string
	sections []helpSection
}

type helpSection struct {
	title string
	rows  []row
}

func (d helpDoc) String() string {
	return d.render(helpWidth())
}

func (d helpDoc) render(width int) string {
	if width <= 0 {
		width = defaultHelpWidth
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n", styleTitle.Sprint("Usage:"), d.usage)

	if d.summary != "" {
		b.WriteByte('\n')
		for _, line := range wrapText(d.summary, width) {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}

	for _, section := range d.sections {
		if len(section.rows) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n%s\n", styleTitle.Sprint(section.title+":"))
		renderRows(&b, section.rows, width)
	}

	return b.String()
}

func helpWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return defaultHelpWidth
	}
	return width
}

func (g *Group) doc() helpDoc {
	doc := helpDoc{
		usage:   g.name,
		summary: g.help,
	}

	if g.root != nil {
		if doc.summary == "" {
			doc.summary = g.root.help
		}
	}

	names := make([]string, 0, len(g.children)+len(g.commands))
	for name := range g.children {
		names = append(names, name)
	}
	for name := range g.commands {
		names = append(names, name)
	}
	slices.Sort(names)
	names = slices.Compact(names)

	rows := make([]row, 0, len(names))
	for _, name := range names {
		if cmd, ok := g.commands[name]; ok {
			rows = append(rows, row{label: name, desc: cmd.help})
			continue
		}
		rows = append(rows, row{label: name, desc: g.children[name].help})
	}
	if len(rows) > 0 {
		doc.usage += " <command>"
		doc.sections = append(doc.sections, helpSection{title: "Commands", rows: rows})
	}

	if g.root != nil {
		if len(rows) == 0 && len(g.root.flags) > 0 {
			doc.usage += " [flags]"
		}
		if args := g.root.argRows(); len(args) > 0 {
			doc.sections = append(doc.sections, helpSection{title: "Arguments", rows: args})
		}
		if flags := g.root.flagRows(); len(flags) > 0 {
			title := "Flags"
			if len(rows) > 0 {
				title = "Root flags"
			}
			doc.sections = append(doc.sections, helpSection{title: title, rows: flags})
		}
	}
	return doc
}

func (g *Group) fmtHelp() string {
	return g.doc().String()
}

func (c *cmdCtx) doc() helpDoc {
	doc := helpDoc{
		usage:   c.name + " [flags]",
		summary: c.help,
	}
	if args := c.argRows(); len(args) > 0 {
		doc.sections = append(doc.sections, helpSection{title: "Arguments", rows: args})
	}
	doc.sections = append(doc.sections, helpSection{title: "Flags", rows: c.flagRows()})
	return doc
}

func (c *cmdCtx) fmtHelp() string {
	return c.doc().String()
}

func (c *cmdCtx) argRows() []row {
	rows := make([]row, 0, len(c.pos)+1)
	for _, f := range c.pos {
		rows = append(rows, row{label: f.argLabel(), desc: f.description()})
	}
	if c.tail != nil {
		rows = append(rows, row{label: c.tail.argLabel(), desc: c.tail.description()})
	}
	return rows
}

func (c *cmdCtx) flagRows() []row {
	flags := slices.Clone(c.flags)
	slices.SortFunc(flags, func(a, b *flag) int {
		return strings.Compare(a.sortKey(), b.sortKey())
	})

	rows := make([]row, 0, len(flags)+1)
	for _, f := range flags {
		if label := f.label(); label != "" {
			rows = append(rows, row{label: label, desc: f.description()})
		}
	}
	return append(rows, row{label: "-h, --help", desc: "Show help"})
}
