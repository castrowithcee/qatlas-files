package folder

import (
	"context"
	"io/fs"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// What keeps its hands off an archive: the actions that change the shown folder, and those that change the chosen
// entries.
var (
	changeHere   = []kit.ActionID{kit.ActionNew, actNewFolder, actNewLink, kit.ActionRename, kit.ActionEdit, actPaste, actClone, actArchive, actPin}
	changeChosen = []kit.ActionID{actCut, actMoveOver, kit.ActionDelete, actAttributes, kit.ActionClone, actExtract}
)

// outside keeps the actions that change something from what lies in an archive.
func outside(actions []tui.Action) []tui.Action {
	for i, a := range actions {
		changes := slices.Contains(changeChosen, a.ID)
		actions[i].Writes = changes || slices.Contains(changeHere, a.ID)
		over := a.ID == actCopyOver || a.ID == actMoveOver
		if !changes && !over && a.ID != kit.ActionCopy {
			continue
		}
		actions[i].Ready = func(t tui.Tab) kit.TextID {
			tab := t.(*Tab)
			p := tab.here()
			switch {
			case changes && p.holdsArchived(), over && tab.split && tab.panes[1-tab.active].at.archive != "":
				return tui.TextArchive
			case !changes && p.unsafe():
				return fileinfo.TextUnsafe
			}
			return a.Ready(t)
		}
	}
	return actions
}

// unsafe reports whether the marked entry is all there is to take, and its archive puts it where it must not be.
func (p *pane) unsafe() bool {
	_, info, ok := p.marked()
	return ok && p.at.archive != "" && info.Mode&fs.ModeIrregular != 0 && p.browser.SelectionCount() == 0
}

// holdsArchived reports whether a chosen entry lies in an archive that was open in this pane, since a selection stays
// when the folder changes.
func (p *pane) holdsArchived() bool {
	return slices.ContainsFunc(p.chosen(), func(at string) bool {
		return slices.ContainsFunc(p.opened, func(archive string) bool { return strings.HasPrefix(at, archive+"/") })
	})
}

// enterArchive shows the top folder of the archive at.
func (p *pane) enterArchive(at string) tea.Cmd {
	p.stopOpening()
	p.remember(p.spot(), stepNew)
	p.at.archive = at
	return p.show(at, "")
}

func within(at, dir string) bool { return at == dir || strings.HasPrefix(at, dir+"/") }

// enterEntry opens what is no folder: only the host knows where a link leads and whether a file is an archive.
func (p *pane) enterEntry(e kit.FileEntry) tea.Cmd {
	name := nameReal.Replace(e.Name)
	at := path.Join(p.at.dir, name)
	if _, named := archive.Stem(name); e.Kind != kit.FileLink && (!named || p.at.archive != "") {
		return p.openFile(at)
	}
	p.stopOpening()
	ctx, stop := context.WithCancel(context.Background())
	p.opening = stop
	p.asked++
	return p.run(follow(ctx, p.files, linkRead{pane: p, asked: p.asked, path: at}))
}

func (p *pane) followed(msg linkRead) tea.Cmd {
	if msg.asked != p.asked || p.opening == nil {
		return nil
	}
	p.stopOpening()
	switch {
	case msg.err != nil:
		p.tab.complain(msg.err)
		return nil
	case msg.mode.IsDir():
		return p.enter(msg.path, "")
	case msg.archive:
		return p.enterArchive(msg.path)
	}
	return p.openFile(msg.path)
}

// openFile edits a file, or shows one in an archive.
func (p *pane) openFile(at string) tea.Cmd {
	loc := fsys.Location{Host: p.at.host, Path: at}
	if p.at.archive != "" {
		return p.tab.shell.Open(tui.Target{Kind: viewer.Kind, Host: loc.Host, Path: loc.Path}, tui.InNewTab)
	}
	return p.tab.openFile(loc)
}
