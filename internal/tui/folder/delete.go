package folder

import (
	"context"
	"errors"
	"path"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	actDelete2 kit.ActionID = "folder.delete.2"
	actUndo    kit.ActionID = "folder.undo"
	actUndo2   kit.ActionID = "folder.undo.2"
)

func deleteActions(journal *fileops.Journal) []tui.Action {
	del := tui.Standard(kit.ActionDelete, Kind)
	del.Explain = textExplainDelete
	undo := kit.Action{ID: actUndo, Level: kit.LevelCtrl, DefaultKeys: []string{"alt+z"}, Help: textUndo, Explain: textExplainUndo, Pages: []string{string(Kind)}}
	return []tui.Action{
		{Action: del, Command: "delete", Does: kit.CommandDo, Priority: 1, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).delete() },
			Ready: func(t tui.Tab) kit.TextID {
				if p := t.(*Tab).here(); len(p.chosen()) == 0 {
					return p.unmarkedText(textNoEntry)
				}
				return ""
			}},
		{Action: undo, Command: "undo", Does: kit.CommandDo, Priority: 7, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).askUndo() },
			Ready: func(tui.Tab) kit.TextID {
				if journal != nil {
					if _, ok := journal.Last(); ok {
						return ""
					}
				}
				return textNothingToUndo
			}},
	}
}

func deleteKeys() []kit.Action {
	again := secondWay(actUndo2, actUndo, textUndo, textExplainUndo, "ctrl+z")
	again.Level = kit.LevelCtrl
	return []kit.Action{secondWay(actDelete2, kit.ActionDelete, kit.TextKeyDelete, textExplainDelete, "delete"), again}
}

// delete puts the chosen entries into the trash. The mark goes on to an entry that stays.
func (t *Tab) delete() tea.Cmd {
	p := t.here()
	host, paths := p.at.host, p.chosen()
	places := map[fsys.Location]bool{}
	for _, name := range paths {
		places[fsys.Location{Host: host, Path: path.Dir(name)}] = true
	}
	work := fileops.NewDeletion(fileops.DeleteSpec{Host: host, Paths: paths, Connect: t.opts.Connect, Journal: t.opts.Journal, Ask: AskNoTrash(t.shell)})
	t.start(jobs.Spec{Title: func() string { return DeleteTitle(t.shell, paths) }, Hosts: []string{host}, Run: work.Run}, places)
	return tea.Batch(p.leave(paths), p.unselect())
}

// DeleteTitle is the title of a job that deletes paths.
func DeleteTitle(s *tui.Shell, paths []string) string {
	return s.Text().Lookup(textDeleteTitle, namer(s, paths)())
}

// leave moves the mark to the next entry that is not in paths, or to the one before.
func (p *pane) leave(paths []string) tea.Cmd {
	var cmds []tea.Cmd
	for _, way := range []kit.ActionID{tui.ActDown, tui.ActUp} {
		for {
			at, _, ok := p.marked()
			if !ok || !slices.Contains(paths, at.Path) {
				return tea.Batch(cmds...)
			}
			cmds = append(cmds, p.act(way))
			if now, _, _ := p.marked(); now == at {
				break
			}
		}
	}
	return tea.Batch(cmds...)
}

// start runs a job that changes the folders at places.
func (t *Tab) start(s jobs.Spec, places map[fsys.Location]bool) {
	shell := t.shell
	then := s.Ended
	s.Ended = func(status jobs.Status) {
		shell.Post(func() tea.Cmd { return shell.Tell(tui.FoldersChanged{Places: places}) })
		if then != nil {
			then(status)
		}
	}
	t.opts.Jobs.Add(s)
}

// namer says what paths are, in the language in force at the time.
func namer(s *tui.Shell, paths []string) func() string {
	return func() string {
		if len(paths) == 1 {
			return path.Base(paths[0])
		}
		return s.Text().Lookup(textEntries, len(paths))
	}
}

// maxNamed is how many paths a question lists.
const maxNamed = 8

// AskNoTrash asks before anything is deleted for good. The area of this package brings the texts.
func AskNoTrash(shell *tui.Shell) fileops.AskNoTrash {
	return func(ctx context.Context, n fileops.NoTrash) (bool, error) {
		text := shell.Text()
		p := tui.Prompt{Screen: "folder/notrash", Title: textNoTrashTitle, Question: text.Lookup(textNoTrash, namer(shell, n.Paths)(), noTrashReason(shell, n.Why)),
			Consequence: text.Lookup(textForGoodThen), Yes: textForGood, No: textKeep, Danger: true}
		for _, name := range n.Paths[:min(len(n.Paths), maxNamed)] {
			p.Details = append(p.Details, fsys.Location{Host: n.Host, Path: name}.String())
		}
		if more := len(n.Paths) - maxNamed; more > 0 {
			p.Details = append(p.Details, text.Lookup(textAndMore, more))
		}
		_, err := shell.Ask(ctx, p)
		if errors.Is(err, tui.ErrDeclined) {
			return false, nil
		}
		return err == nil, err
	}
}

func noTrashReason(s *tui.Shell, err error) string {
	for _, known := range []struct {
		kind error
		text kit.TextID
	}{{fsys.ErrNotOnWindows, textTrashWindows}, {trash.ErrForeign, textTrashForeign}, {trash.ErrFileSystem, textTrashFileSystem}, {trash.ErrInTrash, textTrashItself},
		{trash.ErrOff, textTrashOff}, {trash.ErrTooLarge, textTrashTooLarge}, {trash.ErrAdmin, textTrashAdmin},
		{fsys.ErrNoSpace, textTrashFull}, {fsys.ErrPermission, textTrashDenied}} {
		if errors.Is(err, known.kind) {
			return s.Text().Lookup(known.text)
		}
	}
	return fileinfo.Reason(s.Text(), s.Hosts(), err)
}

// askUndo says what the last operation was and takes it back after a yes.
func (t *Tab) askUndo() tea.Cmd {
	rec, _ := t.opts.Journal.Last()
	top := rec.Top()
	if len(top) == 0 && len(rec.Left) == 0 {
		t.shell.Notify(kit.MessageWarning, t.text(textUndoGone))
		return nil
	}
	p, what := t.describe(rec, top)
	if rec.Lost > 0 {
		p.Details = append(p.Details, t.text(textUndoLost, rec.Lost))
	}
	replaced := 0
	for _, e := range rec.Entries {
		if e.Replaced {
			replaced++
		}
	}
	if replaced > 0 {
		p.Details = append(p.Details, t.text(textUndoReplaced, replaced))
	}
	p.Title, p.Yes = textUndoTitle, textUndo
	return t.shell.Confirm(p, func() tea.Cmd {
		work := fileops.NewUndo(fileops.UndoSpec{Record: rec, Connect: t.opts.Connect, Journal: t.opts.Journal, Ask: AskNoTrash(t.shell)})
		places, hosts := undoPlaces(rec, top)
		t.start(jobs.Spec{Title: func() string { return t.text(textUndoJob, t.text(kindTexts[rec.Kind]), what()) }, Hosts: hosts, Run: work.Run}, places)
		return nil
	})
}

var kindTexts = map[fileops.Kind]kit.TextID{fileops.Create: textKindCreate, fileops.Rename: textKindRename, fileops.Copy: textKindCopy,
	fileops.Move: textKindMove, fileops.Delete: textKindDelete, fileops.SetRights: textKindRights}

// describe asks whether to undo rec, and says what it was about.
func (t *Tab) describe(rec fileops.Record, top []fileops.Entry) (p tui.Prompt, what func() string) {
	var names, from []string
	for _, e := range top {
		names = append(names, e.Path)
		if e.From != "" {
			from = append(from, e.From)
		}
	}
	for _, e := range rec.Left {
		names = append(names, e.Path)
	}
	if rec.Kind == fileops.Delete {
		names = from // the trash may have another name for it
	}
	what = namer(t.shell, names)
	at := func(host, name string) string { return fsys.Location{Host: host, Path: path.Dir(name)}.String() }
	p = tui.Prompt{Screen: "folder/undo", Question: t.text(textUndoAsk, t.text(kindTexts[rec.Kind]), what())}
	switch rec.Kind {
	case fileops.Rename:
		p.Consequence = t.text(textUndoRenames)
		if len(top) == 1 {
			p.Consequence = t.text(textUndoRename, path.Base(top[0].From))
		}
	case fileops.Delete:
		p.Consequence = t.text(textUndoBack, at(rec.Host, from[0]))
	case fileops.Move:
		old := rec.Left
		if len(from) > 0 {
			old = []fileops.Entry{{Path: from[0]}}
		}
		p.Consequence = t.text(textUndoBack, at(rec.FromHost, old[0].Path))
	case fileops.SetRights:
		p.Consequence = t.text(textUndoRights)
	default:
		p.Consequence = t.text(textUndoAway, at(rec.Host, names[0]))
	}
	return p, what
}

// undoPlaces are the folders and the hosts that undoing rec changes.
func undoPlaces(rec fileops.Record, top []fileops.Entry) (map[fsys.Location]bool, []string) {
	places, hosts := map[fsys.Location]bool{}, []string{rec.Host}
	add := func(host, name string) { places[fsys.Location{Host: host, Path: path.Dir(name)}] = true }
	from := rec.Host
	if rec.Kind == fileops.Move {
		if from = rec.FromHost; from != rec.Host {
			hosts = append(hosts, from)
		}
	}
	for _, e := range top {
		add(rec.Host, e.Path)
		if e.From != "" && rec.Kind != fileops.Copy {
			add(from, e.From)
		}
	}
	for _, e := range rec.Left {
		add(from, e.Path)
	}
	return places, hosts
}
