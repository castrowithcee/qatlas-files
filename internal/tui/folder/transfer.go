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

// Shelf is what the tabs of the area share.
type Shelf struct {
	// held are the entries that wait for a place.
	held held
}

// Copy holds entries of a host until they are pasted in a folder.
func (h *Shelf) Copy(s *tui.Shell, host string, paths []string) {
	h.take(s, held{host: host, paths: paths})
}

func (h *Shelf) take(s *tui.Shell, what held) {
	h.held = what
	id := textHeldCopy
	if what.move {
		id = textHeldMove
	}
	s.Notify(kit.MessageStatus, s.Text().Lookup(id, namer(s, what.paths)()))
}

type held struct {
	host  string
	paths []string
	move  bool
}

// transferActions are what copies and moves entries.
func transferActions() []tui.Action {
	chosen := func(t tui.Tab) kit.TextID {
		if p := t.(*Tab).here(); len(p.chosen()) == 0 {
			return p.unmarkedText(textNoEntry)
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
	take := add(kit.ActionCopy, kit.LevelLetter, "c", "copy", kit.TextKeyCopy, textExplainCopy, 1, chosen, func(t *Tab) tea.Cmd { return t.hold(false) })
	take.Action = tui.Standard(kit.ActionCopy, Kind)
	take.Explain = textExplainCopy
	twice := add(kit.ActionClone, kit.LevelLetter, "C", "duplicate", "", "", 5, chosen, (*Tab).duplicate)
	twice.Action = tui.Standard(kit.ActionClone, Kind)
	twice.Help, twice.Explain = textDuplicate, textExplainDuplicate
	out := []tui.Action{
		add(actCopyOver, kit.LevelLetter, ">", "copy over", textCopyOver, textExplainCopyOver, 3, over, func(t *Tab) tea.Cmd { return t.over(false) }),
		add(actMoveOver, kit.LevelGlobal, "f6", "move over", textMoveOver, textExplainMoveOver, 4, over, func(t *Tab) tea.Cmd { return t.over(true) }),
		take, twice,
		add(actCut, kit.LevelLetter, "x", "cut", textCut, textExplainCut, 4, chosen, func(t *Tab) tea.Cmd { return t.hold(true) }),
	}
	for i := range out {
		out[i].OnEntry = tui.EachEntry
	}
	return append(out, add(actPaste, kit.LevelLetter, "v", "paste", textPaste, textExplainPaste, 3, waiting, (*Tab).pasteHeld))
}

func transferKeys() []kit.Action {
	answer := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelConfirm, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	second := secondWay(actCopyOver2, actCopyOver, textCopyOver, textExplainCopyOver, "f5")
	second.Level = kit.LevelGlobal
	return []kit.Action{second, answer(ansSkip, "s", textSkip, textExplainSkip), answer(ansBoth, "r", textKeepBoth, textExplainKeepBoth),
		answer(ansReplace, "o", textReplace, textReplaceThen), answer(ansMerge, "m", textMerge, textMergeThen)}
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
	t.shelf.take(t.shell, held{host: p.at.host, paths: p.chosen(), move: move})
	return p.unselect()
}

// selects reports whether the key back clears a selection. While a range is chosen or a filter is on,
// the key ends that first.
func (p *pane) selects() bool {
	if p.browser == nil || p.browser.SelectionCount() == 0 {
		return false
	}
	query, held := p.state()
	return query == "" && !held
}

func (p *pane) dropSelection() bool {
	if !p.selects() {
		return false
	}
	p.unselect()
	return true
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

// duplicate puts a copy of each chosen entry beside it and marks the first one in the shown folder.
func (t *Tab) duplicate() tea.Cmd {
	p, shell := t.here(), t.shell
	host, dir, paths := p.at.host, p.at.dir, p.chosen()
	// Nothing can be in the way of a new name, so there is no question.
	work := fileops.NewTransfer(fileops.TransferSpec{FromHost: host, Paths: paths, ToHost: host, Connect: t.opts.Connect, Journal: t.opts.Journal,
		Ask: func(context.Context, fileops.Conflict) (fileops.Answer, error) {
			return fileops.Answer{Choice: fileops.KeepBoth}, nil
		}})
	places := map[fsys.Location]bool{}
	for _, one := range paths {
		places[fsys.Location{Host: host, Path: path.Dir(one)}] = true
	}
	what := namer(shell, paths)
	t.start(jobs.Spec{Title: func() string { return shell.Text().Lookup(textDuplicateTitle, what()) }, Hosts: []string{host}, Run: work.Run,
		Ended: func(jobs.Status) {
			for _, at := range work.Placed() {
				if path.Dir(at) == dir {
					shell.Post(func() tea.Cmd {
						return shell.For(t, func() tea.Msg { return changed{host: host, dir: dir, at: at} })
					})
					return
				}
			}
		}}, places)
	return p.unselect()
}

// over brings the chosen entries into the other folder.
func (t *Tab) over(move bool) tea.Cmd {
	p := t.here()
	to, _ := t.Destination()
	t.transfer(held{host: p.at.host, paths: p.chosen(), move: move}, to)
	return p.unselect()
}

// transfer starts a job.
func (t *Tab) transfer(h held, to fsys.Location) {
	shell := t.shell
	work := fileops.NewTransfer(fileops.TransferSpec{Move: h.move, FromHost: h.host, Paths: h.paths, ToHost: to.Host, Dir: to.Path,
		Connect: t.opts.Connect, Journal: t.opts.Journal, Ask: func(ctx context.Context, c fileops.Conflict) (fileops.Answer, error) {
			return AskConflict(ctx, shell, c, false)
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
	what := namer(shell, h.paths)
	t.start(jobs.Spec{Title: func() string { return shell.Text().Lookup(id, what(), to.String()) },
		Hosts: slices.Compact([]string{h.host, to.Host}), Run: work.Run}, places)
}

// reread reads the folders that changed again.
func (t *Tab) reread(changed tui.FoldersChanged) tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range t.panes {
		if p.browser != nil && changed.Has(p.at.location()) {
			cmds = append(cmds, p.reload(""))
		}
	}
	return tea.Batch(cmds...)
}

// AskConflict asks what happens to a name that is taken. A no stops the job. With apart, folders never merge. The area
// of this package brings the texts and keys.
func AskConflict(ctx context.Context, s *tui.Shell, c fileops.Conflict, apart bool) (fileops.Answer, error) {
	text := s.Text()
	p := tui.Prompt{Screen: "folder/conflict", Title: textConflict, No: textStopJob, Choices: []tui.Choice{{Action: ansSkip, Label: textSkip}, {Action: ansBoth, Label: textKeepBoth}}}
	switch c.Kind {
	case fileops.FileOverFile:
		p.Question, p.Consequence = text.Lookup(textFileThere, path.Base(c.Path)), text.Lookup(textReplaceThen)
		p.Choices = append(p.Choices, tui.Choice{Action: ansReplace, Label: textReplace, Danger: true})
	case fileops.FolderOverFolder:
		p.Question, p.Consequence = text.Lookup(textFolderThere, path.Base(c.Path)), text.Lookup(textMergeThen)
		if apart {
			p.Consequence = text.Lookup(textApartThen)
			break
		}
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
