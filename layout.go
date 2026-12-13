package quack

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
)

const (
	labelIndent  = 2
	labelGap     = 2
	minDescWidth = 20
)

// row is one entry in a help section: a label (command, flag) and its
// description. A section aligns all labels and wraps descriptions to the
// remaining width.
type row struct {
	label string
	desc  string
}

func renderRows(b *strings.Builder, rows []row, width int) {
	labelWidth := 0
	for _, r := range rows {
		labelWidth = max(labelWidth, textWidth(r.label))
	}
	// A single long flag should not squeeze every description into a sliver.
	labelWidth = min(labelWidth, max(width/2-labelIndent, 0))

	descColumn := labelIndent + labelWidth + labelGap
	inline := width-descColumn >= minDescWidth
	indent := strings.Repeat(" ", labelIndent)
	gap := strings.Repeat(" ", labelGap)

	for _, r := range rows {
		label := styleName.Sprint(r.label)

		if strings.TrimSpace(r.desc) == "" {
			fmt.Fprintf(b, "%s%s\n", indent, label)
			continue
		}

		// The description goes on its own line when this label is too long
		// for the column, or when there is no room left beside it.
		if !inline || textWidth(r.label) > labelWidth {
			fmt.Fprintf(b, "%s%s\n", indent, label)
			for _, line := range wrapText(r.desc, width-labelIndent-labelGap) {
				fmt.Fprintf(b, "%s%s\n", strings.Repeat(" ", labelIndent+labelGap), line)
			}
			continue
		}

		lines := wrapText(r.desc, width-descColumn)
		if len(lines) == 0 {
			fmt.Fprintf(b, "%s%s\n", indent, label)
			continue
		}
		padding := strings.Repeat(" ", labelWidth-textWidth(r.label))
		fmt.Fprintf(b, "%s%s%s%s%s\n", indent, label, padding, gap, lines[0])
		for _, line := range lines[1:] {
			fmt.Fprintf(b, "%s%s\n", strings.Repeat(" ", descColumn), line)
		}
	}
}

func wrapText(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	if width < 1 {
		width = 1
	}

	lines := []string{words[0]}
	for _, word := range words[1:] {
		last := len(lines) - 1
		if textWidth(lines[last])+1+textWidth(word) <= width {
			lines[last] += " " + word
			continue
		}
		lines = append(lines, word)
	}
	return lines
}

func textWidth(s string) int {
	return runewidth.StringWidth(s)
}
