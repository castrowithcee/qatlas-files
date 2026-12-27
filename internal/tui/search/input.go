package search

import (
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// input is the line a person types the query in. It holds the keys of the text fields of the kit.
type input struct {
	typed
	// all says that the whole text is selected.
	all bool
	// done are the states before each change, and undone those that were taken back.
	done, undone []typed
}

// typed is a text with its cursor. No change writes into the runes of an earlier one.
type typed struct {
	text   []rune
	cursor int
}

// maxUndo is how many changes can be taken back.
const maxUndo = 200

func (i *input) String() string { return string(i.text) }

// insert puts what can be shown of text at the cursor, or in place of the selected text.
func (i *input) insert(text string) {
	add := slices.DeleteFunc([]rune(strings.Join(strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' || r == '\t' }), " ")),
		func(r rune) bool { return !unicode.IsPrint(r) || r == unicode.ReplacementChar })
	if len(add) == 0 {
		return
	}
	from, to := i.cursor, i.cursor
	if i.all {
		from, to = 0, len(i.text)
	}
	i.change(from, to, add)
}

// change puts add in place of the characters from up to to.
func (i *input) change(from, to int, add []rune) {
	if from != to || len(add) > 0 {
		i.done, i.undone = append(i.done, i.typed), nil
		i.done = i.done[max(len(i.done)-maxUndo, 0):]
		i.typed = typed{slices.Concat(i.text[:from], add, i.text[to:]), from + len(add)}
	}
	i.all = false
}

// step takes the last state of from back and keeps the present one in to.
func (i *input) step(from, to *[]typed) {
	if last := len(*from) - 1; last >= 0 {
		*to = append(*to, i.typed)
		i.typed, *from, i.all = (*from)[last], (*from)[:last], false
	}
}

// word is the start of the word before the cursor.
func (i *input) word() int {
	at := i.cursor
	for at > 0 && i.text[at-1] == ' ' {
		at--
	}
	for at > 0 && i.text[at-1] != ' ' {
		at--
	}
	return at
}

// key edits the line. copied is what goes to the clipboard, and ctrl+v inserts what clipboard returns.
func (i *input) key(msg tea.KeyPressMsg, clipboard func() string) (copied string) {
	name, end := kit.KeyName(msg), len(i.text)
	if to, ok := i.move(name); ok {
		i.cursor, i.all = to, false
		return ""
	}
	if from, to, ok := i.deletes(name); ok {
		if i.all {
			from, to = 0, end
		}
		i.change(from, to, nil)
		return ""
	}
	switch name {
	case "ctrl+a":
		i.all = end > 0
	case "ctrl+c", "ctrl+x":
		if i.all {
			copied = i.String()
			if name == "ctrl+x" {
				i.change(0, end, nil)
			}
		}
	case "ctrl+v":
		i.insert(clipboard())
	case "ctrl+z":
		i.step(&i.done, &i.undone)
	case "ctrl+y":
		i.step(&i.undone, &i.done)
	default:
		i.insert(msg.Text)
	}
	return copied
}

// move is where the key name takes the cursor.
func (i *input) move(name string) (to int, ok bool) {
	switch name {
	case "left", "ctrl+b":
		return max(i.cursor-1, 0), true
	case "right", "ctrl+f":
		return min(i.cursor+1, len(i.text)), true
	case "home":
		return 0, true
	case "end", "ctrl+e":
		return len(i.text), true
	}
	return 0, false
}

// deletes is what the key name takes away where nothing is selected.
func (i *input) deletes(name string) (from, to int, ok bool) {
	switch name {
	case "backspace", "ctrl+h":
		return max(i.cursor-1, 0), i.cursor, true
	case "delete", "ctrl+d":
		return i.cursor, min(i.cursor+1, len(i.text)), true
	case "ctrl+w", "alt+backspace":
		return i.word(), i.cursor, true
	case "ctrl+u":
		return 0, i.cursor, true
	case "ctrl+k":
		return i.cursor, len(i.text), true
	}
	return 0, 0, false
}

// draw returns the line in width cells, with the cursor in view while on is set. Selected text is reversed.
func (i *input) draw(styles kit.Styles, width int, on bool) string {
	if !on {
		return styles.Field(kit.Pad(styles.Truncate(string(i.text), width), width))
	}
	const reverse, plain = "\x1b[7m", "\x1b[27m"
	if i.all {
		return styles.Field(kit.Pad(kit.Clip(reverse+styles.Truncate(string(i.text), width)+plain, width), width))
	}
	from := 0
	for from < i.cursor && ansi.StringWidth(string(i.text[from:i.cursor])) >= width {
		from++
	}
	under, after := " ", ""
	if i.cursor < len(i.text) {
		under, after = string(i.text[i.cursor]), string(i.text[i.cursor+1:])
	}
	return styles.Field(kit.Pad(kit.Clip(string(i.text[from:i.cursor])+reverse+under+plain+after, width), width))
}
