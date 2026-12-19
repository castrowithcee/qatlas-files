package editor

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	fieldPath kit.FieldID = "path"

	// maxCompared is how many lines of a comparison the question shows, and maxColumn how much of each.
	maxCompared = 200
	maxColumn   = 160
)

// saved is the answer to a save. Without err and next, doc is what the file holds now.
type saved struct {
	job      int
	doc      *document.Document
	revision uint64
	// next is what the person chose in place of it: ansLoad with doc as the file is, or ansRename.
	next kit.ActionID
	path string
	// protected says that the user alone cannot read the file.
	protected bool
	err       error
}

func (t *Tab) save() tea.Cmd { return t.write(t.doc) }

// write saves the text as it is now to the file of doc. Whatever comes up is settled before it answers, so that two
// saves never run at once.
func (t *Tab) write(doc *document.Document) tea.Cmd {
	text, revision := t.text.Snapshot()
	out := saved{job: t.begin(textSaving), revision: revision, path: doc.Path}
	t.awaits, t.trouble = true, ""
	ctx, at, broken := t.ctx, fsys.Location{Host: t.at.Host, Path: doc.Path}, t.broken
	own := doc.Path == t.at.Path
	return t.shell.For(t, func() tea.Msg {
		defer t.saves(at)()
		ctx, end := fsys.AsOne(ctx)
		defer end()
		for {
			out.doc, out.err = doc.Save(ctx, text)
			var c *document.Conflict
			if !errors.As(out.err, &c) {
				out.protected = out.err == nil && protected(ctx, doc.Files, doc.Path)
				return out
			}
			c.Broken = c.Broken || broken
			switch out.next, out.err = t.settleConflict(ctx, doc, c, own); {
			case out.err != nil:
				return out
			case out.next == ansLoad:
				out.doc, out.err = doc.Found(c)
				out.protected = out.err == nil && protected(ctx, doc.Files, doc.Path)
				return out
			case out.next == ansRename:
				return out
			}
			doc, out.next, broken = doc.Over(c), "", false
		}
	})
}

// settleConflict shows what the file holds now and asks what to do. It runs outside the event loop. own says that the
// file is the one the tab shows, not one it is saved as.
func (t *Tab) settleConflict(ctx context.Context, doc *document.Document, c *document.Conflict, own bool) (kit.ActionID, error) {
	name := path.Base(doc.Path)
	p := tui.Prompt{Screen: "editor/conflict", Title: kit.TextKeySave, Single: true}
	over, other := tui.Choice{Action: ansOver, Label: textOver, Danger: true}, tui.Choice{Action: ansRename, Label: textSaveAs}
	_, unreadable := doc.Found(c)
	switch {
	case errors.Is(c, fsys.ErrNotExist):
		p.Question, p.Consequence = t.say(textGone, name), t.say(textGoneThen)
		p.Choices = []tui.Choice{{Action: ansOver, Label: textAgain}, other}
		return t.askConflict(ctx, p)
	case c.Err != nil:
		p.Question, p.Consequence = t.say(textBlocked, name), t.say(textBlockedThen)
		p.Choices = []tui.Choice{other}
		return t.askConflict(ctx, p)
	case !doc.Exists:
		p.Question, p.Consequence = t.say(textTaken, name), t.say(textTakenThen)
	case c.Broken:
		p.Question, p.Consequence = t.say(textMixed, name), t.say(textChangedThen)
	default:
		p.Question, p.Consequence = t.say(textChanged, name), t.say(textChangedThen)
	}
	p.Choices = []tui.Choice{over, other}
	if unreadable != nil {
		p.Details = []string{t.say(textNoText)}
		return t.askConflict(ctx, p)
	}
	if own {
		p.Choices = []tui.Choice{over, {Action: ansLoad, Label: textLoad}, other}
	}
	p.Details = t.compared(c)
	return t.askConflict(ctx, p)
}

func (t *Tab) askConflict(ctx context.Context, p tui.Prompt) (kit.ActionID, error) {
	choice, _, err := t.shell.AskChoice(ctx, p)
	return choice, err
}

// compared are the lines that differ, with a word on what the signs mean.
func (t *Tab) compared(c *document.Conflict) []string {
	lines, more := c.Compare(maxCompared)
	return append([]string{t.say(textSigns), ""}, t.differences(lines, more)...)
}

func (a *area) say(id kit.TextID, args ...any) string { return a.shell.Text().Lookup(id, args...) }

func (a *area) differences(lines []document.Line, more bool) []string {
	var out []string
	for _, l := range lines {
		if l.Op == document.Gap {
			out = append(out, "…")
			continue
		}
		text := l.Text
		if runes := []rune(text[:min(len(text), 4*maxColumn)]); len(runes) > maxColumn {
			text = string(runes[:maxColumn]) + "…"
		}
		if l.Open {
			text += " " + a.say(textOpenLine)
		}
		sign := map[document.Op]string{document.Both: " ", document.Theirs: "-", document.Mine: "+"}[l.Op]
		out = append(out, strings.TrimRight(fmt.Sprintf("%s %d  %s", sign, l.Number, text), " "))
	}
	if more {
		out = append(out, a.say(textMore))
	}
	return out
}

// settle takes the answer to a save. After an error the text stays as it is and counts as unsaved.
func (t *Tab) settle(msg saved) tea.Cmd {
	if !t.ended(msg.job) {
		return nil
	}
	t.broken = t.broken || errors.Is(msg.err, fsys.ErrIncomplete)
	switch {
	case errors.Is(msg.err, tui.ErrDeclined), errors.Is(msg.err, fsys.ErrDeclined):
		t.shell.Notify(kit.MessageStatus, t.say(textNotSaved))
		return nil
	case msg.err != nil:
		t.trouble = t.explain(msg)
		return nil
	case msg.next == ansRename:
		return t.askSaveAs(msg.path)
	case msg.next == ansLoad:
		t.protected = msg.protected
		t.take(msg.doc)
		return nil
	}
	t.text.MarkSaved(msg.revision)
	// Text that was typed meanwhile still comes from the file before.
	t.protected, t.dirty = msg.protected || t.protected && t.text.Modified(), true
	t.doc, t.broken, t.at.Path = msg.doc, false, msg.doc.Path
	t.name.Store(t.at.Path)
	t.shell.Notify(kit.MessageStatus, t.say(textSaved, kit.Escape(path.Base(t.at.Path))))
	return tea.Batch(t.visit(), t.shell.Tell(tui.FoldersChanged{Places: map[fsys.Location]bool{{Host: t.at.Host, Path: path.Dir(t.at.Path)}: true}}))
}

// explain says why a save failed and what that means for the file.
func (t *Tab) explain(msg saved) string {
	why := oneLine(t.reason(msg.err))
	if errors.Is(msg.err, fsys.ErrNotExist) {
		why = t.say(textNoFolder, fsys.Native(t.at.Host, path.Dir(msg.path)))
	}
	out := t.say(textSaveFailed, why)
	if errors.Is(msg.err, fsys.ErrIncomplete) {
		out += " " + t.say(textIncomplete)
	}
	return out
}

// fileQuestion asks for the path of a file on one host.
type fileQuestion struct {
	screen     string
	title, yes kit.TextID
	// dir on host is where a relative path counts from, and value is what the field starts with.
	host, dir, value string
	// home stands for "~". Without it such a path stays as it is typed.
	home  string
	files func(context.Context) (fsys.FS, error)
	// wrong says why a path cannot be taken, or "".
	wrong func(name string) kit.TextID
	done  func(name string) tea.Cmd
}

func (q fileQuestion) resolve(typed string) string {
	typed = fsys.Typed(q.host, strings.TrimSpace(typed))
	if typed == "~" || strings.HasPrefix(typed, "~/") {
		if q.home == "" {
			return typed
		}
		return fsys.ExpandHome(q.home, typed)
	}
	if path.IsAbs(typed) {
		return path.Clean(typed)
	}
	return path.Join(q.dir, typed)
}

func (a *area) ask(q fileQuestion) tea.Cmd {
	return a.shell.AskForm(tui.FormPrompt{
		Screen: q.screen, Title: q.title, Yes: q.yes,
		Fields: []kit.FormField{{ID: fieldPath, Kind: kit.FieldPath, Label: textPath, Value: kit.FormValue{Text: fsys.Native(q.host, q.value)}, Path: kit.PathSpec{Kind: kit.PathFiles}}},
		Check: func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			typed := fsys.Typed(q.host, strings.TrimSpace(values[fieldPath].Text))
			id := kit.TextID("")
			switch last := path.Base(typed); {
			case typed == "", strings.HasSuffix(typed, "/"), last == ".", last == "..", last == "~":
				id = textNeedsName
			case q.wrong != nil:
				id = q.wrong(q.resolve(typed))
			}
			if id == "" {
				return nil
			}
			return map[kit.FieldID]string{fieldPath: a.shell.Text().Lookup(id)}
		},
		Complete: func(ctx context.Context, load kit.PathLoad) kit.PathResult {
			return kit.PathResult{Token: load.Token, Entries: q.suggest(fsys.Quiet(ctx), load.Typed)}
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd { return q.done(q.resolve(values[fieldPath].Text)) },
	})
}

func (q fileQuestion) suggest(ctx context.Context, typed string) []kit.Suggestion {
	files, err := q.files(ctx)
	if err != nil {
		return nil
	}
	if q.home == "" {
		q.home, _ = files.Home(ctx)
	}
	cut := strings.LastIndexAny(typed, fsys.Separators()) + 1
	return fileinfo.Matching(ctx, files, q.resolve(typed[:cut]), typed[:cut], typed[cut:])
}

// askSaveAs asks for another file on the same host. What it holds is replaced only after another question.
func (t *Tab) askSaveAs(value string) tea.Cmd {
	doc := t.doc
	return t.ask(fileQuestion{screen: "editor/saveas", title: textSaveAs, yes: kit.TextKeySave, host: t.at.Host, dir: path.Dir(t.at.Path), value: value, home: t.home,
		files: func(context.Context) (fsys.FS, error) { return doc.Files, nil },
		// Two tabs with one file would overwrite each other.
		wrong: func(name string) kit.TextID {
			if there := t.shell.Find(tui.Target{Kind: Kind, Host: t.at.Host, Path: name}); there != nil && there != tui.Tab(t) {
				return textOpenElsewhere
			}
			return ""
		},
		done: func(name string) tea.Cmd {
			if name == t.at.Path {
				return t.save()
			}
			return t.write(t.doc.At(name))
		}})
}

// askNew asks where a new file begins. A file that is there opens as it is.
func (a *area) askNew(t tui.Tab) tea.Cmd {
	dir, _ := folderOf(t)
	return a.ask(fileQuestion{screen: "editor/newfile", title: textNew, yes: textStart, host: dir.Host, dir: dir.Path, value: strings.TrimSuffix(dir.Path, "/") + "/",
		files: func(ctx context.Context) (fsys.FS, error) { return a.opts.Connect(ctx, dir.Host) },
		done: func(name string) tea.Cmd {
			return a.shell.Open(tui.Target{Kind: Kind, Host: dir.Host, Path: name}, tui.InNewTab)
		}})
}
