package tui

import (
	"slices"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// EditorView draws e without the row of buttons the kit puts below the text: the footer names the same actions.
func EditorView(e *kit.Editor, styles kit.Styles, width, height int) (string, []kit.Target) {
	view, targets := e.View(styles, width, height+1)
	lines := strings.Split(view, "\n")
	return strings.Join(lines[:min(len(lines), height)], "\n"), CutTargets(targets, height)
}

// EditorNote is what that row says about the text, for Info.Note.
func EditorNote(text kit.Translator, e *kit.Editor) string {
	line, column := e.Position()
	return text.Lookup(kit.TextEditorPosition, line, column)
}

// EditorHints are the keys of e for the footer, after the main actions of its tab.
func EditorHints(e *kit.Editor) []kit.Hint {
	out := e.Hints()
	for i := range out {
		out[i].Priority += mainPriority + 1
	}
	return out
}

// CutTargets keeps what lies in the first height rows.
func CutTargets(targets []kit.Target, height int) []kit.Target {
	for i := range targets {
		targets[i].Rect.Height = min(targets[i].Rect.Height, height-targets[i].Rect.Y)
	}
	return slices.DeleteFunc(targets, func(t kit.Target) bool { return t.Rect.Height <= 0 })
}
