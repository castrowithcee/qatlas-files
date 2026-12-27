package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// EditorView draws e without the row of buttons the kit puts below the text: the action bar has the same actions.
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

// EditorHints are the actions of e for the action bar, after the main ones of its tab.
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

// EditorActions are the keys the editor of the kit reads, for tabs of kind k.
func EditorActions(k Kind) []kit.Action {
	// The second way of undo has a key undo holds itself.
	out := slices.DeleteFunc(kit.EditorActions(), func(a kit.Action) bool { return a.ID == kit.ActionEditorUndoZ })
	for i := range out {
		out[i].Pages = []string{string(k)}
	}
	return out
}

// EditorKeys names all of EditorActions, with saving.
func EditorKeys() kit.EditorKeys {
	return kit.EditorKeys{Undo: kit.ActionEditorUndo, Redo: kit.ActionEditorRedo, Copy: kit.ActionEditorCopy, Cut: kit.ActionEditorCut,
		SelectAll: kit.ActionEditorSelectAll, Indent: ActNext, Outdent: ActPrevious, Wrap: kit.ActionEditorWrap,
		Numbers: kit.ActionEditorNumbers, Save: kit.ActionSave, Find: kit.ActionEditorFind, Back: kit.ActionBack,
		NextMatch: kit.ActionEditorNextMatch, PrevMatch: kit.ActionEditorPrevMatch, MatchCase: kit.ActionEditorMatchCase,
		Regexp: kit.ActionEditorRegexp, InSelection: kit.ActionEditorInSelection, Replace: kit.ActionEditorReplace,
		ReplaceAll: kit.ActionEditorReplaceAll}
}

// EditorInput hands what reaches a tab to its editor.
func EditorInput(e *kit.Editor, msg tea.Msg) kit.EditorResult {
	var res kit.EditorResult
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		res, _ = e.Update(msg)
	case tea.PasteMsg:
		res, _ = e.Paste(msg.Content)
	case kit.ActionID:
		res, _ = e.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			e.Wheel(msg.WheelSteps)
			break
		}
		res, _ = e.Click(msg)
	default:
		e.Handle(msg)
	}
	if res.Paste {
		res, _ = e.Paste(res.Text)
	}
	return res
}

// LiveText is the text of s in the language in force. An editor cannot change its translator, and a new one would forget
// what can be undone.
func LiveText(s *Shell) kit.Translator { return live{s} }

type live struct{ shell *Shell }

func (l live) Lookup(id kit.TextID, args ...any) string { return l.shell.Text().Lookup(id, args...) }
func (l live) Find(id kit.TextID) (string, bool)        { return l.shell.Text().Find(id) }
