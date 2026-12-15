package folder

import (
	"context"
	"errors"
	"path"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	actCopyOver  kit.ActionID = "folder.copy.over"
	actCopyOver2 kit.ActionID = "folder.copy.over.2"
	actMoveOver  kit.ActionID = "folder.move.over"
	actCut       kit.ActionID = "folder.cut"
	actPaste     kit.ActionID = "folder.paste"

	ansSkip    kit.ActionID = "conflict.skip"
	ansBoth    kit.ActionID = "conflict.both"
	ansReplace kit.ActionID = "conflict.replace"
	ansMerge   kit.ActionID = "conflict.merge"
)

// shelf is what the tabs of the area share.
type shelf struct {
	// tabs are the open ones.
	tabs []*Tab
	// held are the entries that wait for a place.
	held held
}

type held struct {
	host  string
	paths []string
	move  bool
}

// transferActions are what copies and moves entries.
func transferActions() []tui.Action {
	chosen := func(t tui.Tab) kit.TextID {
		if len(t.(*Tab).here().chosen()) == 0 {
			return textNoEntry
		}
		return ""
	}
	over := func(t tui.Tab) kit.TextID {
		if _, ok := t.(*Tab).Destination(); !ok {
			return textNoOther
		}
		return chosen(t)
	}
	waiting := func(t tui.Tab) kit.TextID {
		switch t := t.(*Tab); {
		case len(t.shelf.held.paths) == 0:
			return textNothingHeld
		case t.here().browser == nil:
			return textNotOpen
		}
		return ""
	}
	add := func(id kit.ActionID, level kit.KeyLevel, key, command string, help, explain kit.TextID, priority int, ready func(tui.Tab) kit.TextID,
		run func(*Tab) tea.Cmd) tui.Action {
		return tui.Action{
			Action:  kit.Action{ID: id, Level: level, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo, Priority: priority, Ready: ready,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) },
		}
	}
	take := add(kit.ActionCopy, kit.LevelLetter, "c", "copy", kit.TextKeyCopy, textExplainCopy, 5, chosen, func(t *Tab) tea.Cmd { return t.hold(false) })
	take.Action = tui.Standard(kit.ActionCopy, Kind)
	take.Explain = textExplainCopy
	return []tui.Action{
		add(actCopyOver, kit.LevelLetter, ">", "copy to other folder", textCopyOver, textExplainCopyOver, 2, over, func(t *Tab) tea.Cmd { return t.over(false) }),
		add(actMoveOver, kit.LevelGlobal, "f6", "move to other folder", textMoveOver, textExplainMoveOver, 2, over, func(t *Tab) tea.Cmd { return t.over(true) }),
		take,
		add(actCut, kit.LevelLetter, "M", "cut", textCut, textExplainCut, 5, chosen, func(t *Tab) tea.Cmd { return t.hold(true) }),
		add(actPaste, kit.LevelLetter, "P", "paste", textPaste, textExplainPaste, 1, waiting, (*Tab).pasteHeld),
	}
}

func transferKeys() []kit.Action {
	answer := func(id kit.ActionID, key string, help kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelConfirm, DefaultKeys: []string{key}, Help: help}
	}
	second := secondWay(actCopyOver2, actCopyOver, textCopyOver, "f5")
	second.Level = kit.LevelGlobal
	return []kit.Action{second, answer(ansSkip, "s", textSkip), answer(ansBoth, "r", textKeepBoth), answer(ansReplace, "o", textReplace),
		answer(ansMerge, "m", textMerge)}
}

// chosen are the paths of the selected entries, or of the marked one.
func (p *pane) chosen() []string {
	if p.browser == nil {
		return nil
	}
	var out []string
	for _, names := range p.browser.Selection() {
		out = append(out, join(names))
	}
	if at, _, ok := p.marked(); ok && len(out) == 0 {
		out = append(out, at.Path)
	}
	return out
}

// hold remembers the chosen entries until they are pasted.
func (t *Tab) hold(move bool) tea.Cmd {
	p := t.here()
	t.shelf.held = held{host: p.at.host, paths: p.chosen(), move: move}
	id := textHeldCopy
	if move {
		id = textHeldMove
	}
	t.shell.Notify(kit.MessageStatus, t.text(id, t.name(t.shelf.held.paths)))
	return p.unselect()
}

func (p *pane) unselect() tea.Cmd {
	if p.browser.SelectionCount() == 0 {
		return nil
	}
	return p.act(actUnselect)
}

// pasteHeld brings the held entries into the shown folder.
func (t *Tab) pasteHeld() tea.Cmd {
	h := t.shelf.held
	if h.move {
		t.shelf.held = held{}
	}
	t.transfer(h, t.here().at.location())
	return nil
}

// over brings the chosen entries into the other folder.
func (t *Tab) over(move bool) tea.Cmd {
	p := t.here()
	to, _ := t.Destination()
	t.transfer(held{host: p.at.host, paths: p.chosen(), move: move}, to)
	return p.unselect()
}

// name says what paths are: the one by its name, several by their number.
func (t *Tab) name(paths []string) string {
	if len(paths) == 1 {
		return path.Base(paths[0])
	}
	return t.text(textEntries, len(paths))
}

// transfer starts a job.
func (t *Tab) transfer(h held, to fsys.Location) {
	shell, shelf := t.shell, t.shelf
	work := fileops.NewTransfer(fileops.TransferSpec{Move: h.move, FromHost: h.host, Paths: h.paths, ToHost: to.Host, Dir: to.Path,
		Connect: t.opts.Connect, Journal: t.opts.Journal, Ask: func(ctx context.Context, c fileops.Conflict) (fileops.Answer, error) {
			return askConflict(ctx, shell, c)
		}})
	places := map[fsys.Location]bool{to: true}
	if h.move {
		for _, p := range h.paths {
			places[fsys.Location{Host: h.host, Path: path.Dir(p)}] = true
		}
	}
	id := textCopyTitle
	if h.move {
		id = textMoveTitle
	}
	t.opts.Jobs.Add(jobs.Spec{
		Title: func() string {
			what := path.Base(h.paths[0])
			if n := len(h.paths); n > 1 {
				what = shell.Text().Lookup(textEntries, n)
			}
			return shell.Text().Lookup(id, what, to.String())
		},
		Hosts: slices.Compact([]string{h.host, to.Host}),
		Run:   work.Run,
		Ended: func(jobs.Status) { shell.Post(func() tea.Cmd { return shelf.reload(places) }) },
	})
}

// reload reads the folders at places again in every tab.
func (s *shelf) reload(places map[fsys.Location]bool) tea.Cmd {
	var cmds []tea.Cmd
	for _, t := range s.tabs {
		for _, p := range t.panes {
			if p.browser != nil && places[p.at.location()] {
				cmds = append(cmds, p.show(p.at.dir, p.spot().mark))
			}
		}
	}
	return tea.Batch(cmds...)
}

// askConflict asks what happens to a name that is taken. A no stops the job.
func askConflict(ctx context.Context, s *tui.Shell, c fileops.Conflict) (fileops.Answer, error) {
	text := s.Text()
	p := tui.Prompt{Title: textConflict, No: textStopJob, Choices: []tui.Choice{{Action: ansSkip, Label: textSkip}, {Action: ansBoth, Label: textKeepBoth}}}
	switch c.Kind {
	case fileops.FileOverFile:
		p.Question, p.Consequence = text.Lookup(textFileThere, path.Base(c.Path)), text.Lookup(textReplaceThen)
		p.Choices = append(p.Choices, tui.Choice{Action: ansReplace, Label: textReplace, Danger: true})
	case fileops.FolderOverFolder:
		p.Question, p.Consequence = text.Lookup(textFolderThere, path.Base(c.Path)), text.Lookup(textMergeThen)
		p.Choices = append(p.Choices, tui.Choice{Action: ansMerge, Label: textMerge})
	default:
		p.Question, p.Consequence = text.Lookup(textOtherThere, path.Base(c.Path)), text.Lookup(textOtherThen)
	}
	about := func(info fsys.Info) string {
		out := info.ModTime.Local().Format(time.DateTime)
		if info.Mode.IsRegular() {
			out += ", " + fileinfo.Size(info.Size)
		}
		return out
	}
	p.Details = []string{fsys.Location{Host: c.Host, Path: path.Dir(c.Path)}.String(), text.Lookup(textOldEntry, about(c.Old)), text.Lookup(textNewEntry, about(c.New))}
	choice, all, err := s.AskChoice(ctx, p)
	if errors.Is(err, tui.ErrDeclined) {
		return fileops.Answer{}, jobs.ErrStopped
	}
	answers := map[kit.ActionID]fileops.Choice{ansSkip: fileops.Skip, ansBoth: fileops.KeepBoth, ansReplace: fileops.Replace, ansMerge: fileops.Replace}
	return fileops.Answer{Choice: answers[choice], All: all}, err
}
