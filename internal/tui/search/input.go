package search

import (
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// input is the line a person types the query in.
type input struct {
	text   []rune
	cursor int
}

func (i *input) String() string { return string(i.text) }

// insert puts what can be shown of text at the cursor.
func (i *input) insert(text string) {
	add := slices.DeleteFunc([]rune(strings.Join(strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' || r == '\t' }), " ")),
		func(r rune) bool { return !unicode.IsPrint(r) || r == unicode.ReplacementChar })
	i.text = slices.Insert(i.text, i.cursor, add...)
	i.cursor += len(add)
}

// key edits the line and reports whether msg was for it.
func (i *input) key(msg tea.KeyPressMsg) bool {
	word := func() int {
		at := i.cursor
		for at > 0 && i.text[at-1] == ' ' {
			at--
		}
		for at > 0 && i.text[at-1] != ' ' {
			at--
		}
		return at
	}
	cut := func(from, to int) {
		i.text = slices.Delete(i.text, from, to)
		i.cursor = from
	}
	switch name := kit.KeyName(msg); name {
	case "left", "ctrl+b":
		i.cursor = max(i.cursor-1, 0)
	case "right", "ctrl+f":
		i.cursor = min(i.cursor+1, len(i.text))
	case "home", "ctrl+a":
		i.cursor = 0
	case "end", "ctrl+e":
		i.cursor = len(i.text)
	case "backspace", "ctrl+h":
		cut(max(i.cursor-1, 0), i.cursor)
	case "delete", "ctrl+d":
		cut(i.cursor, min(i.cursor+1, len(i.text)))
	case "ctrl+w", "alt+backspace":
		cut(word(), i.cursor)
	case "ctrl+u":
		cut(0, i.cursor)
	case "ctrl+k":
		cut(i.cursor, len(i.text))
	default:
		if msg.Text == "" {
			return false
		}
		i.insert(msg.Text)
	}
	return true
}

// draw returns the line in width cells, with the cursor in view while on is set.
func (i *input) draw(styles kit.Styles, width int, on bool) string {
	if !on {
		return styles.Field(kit.Pad(styles.Truncate(string(i.text), width), width))
	}
	from := 0
	for from < i.cursor && ansi.StringWidth(string(i.text[from:i.cursor])) >= width {
		from++
	}
	under, after := " ", ""
	if i.cursor < len(i.text) {
		under, after = string(i.text[i.cursor]), string(i.text[i.cursor+1:])
	}
	return styles.Field(kit.Pad(kit.Clip(string(i.text[from:i.cursor])+"\x1b[7m"+under+"\x1b[27m"+after, width), width))
}
