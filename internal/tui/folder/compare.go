package folder

import (
	"path"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const actCompare kit.ActionID = "folder.compare"

func compareActions() []tui.Action {
	return []tui.Action{{
		Action:  kit.Action{ID: actCompare, Level: kit.LevelLetter, DefaultKeys: []string{"="}, Help: textCompare, Explain: textExplainCompare, Pages: []string{string(Kind)}},
		Command: "compare", Aliases: []string{"diff"}, Does: kit.CommandDo, Priority: 9,
		// Without a selection two folders side by side are what it compares, not the marked entries.
		OnEntry: func(t tui.Tab, _ bool) bool { return !t.(*Tab).split || t.(*Tab).selected() > 0 },
		Ready:   func(t tui.Tab) kit.TextID { return t.(*Tab).toCompare().why },
		Run: func(t tui.Tab) tea.Cmd {
			two, opts := t.(*Tab).toCompare(), t.(*Tab).opts
			if two.folders {
				return opts.CompareFolders(two.at[0], two.at[1])
			}
			return opts.Compare(two.at[0], two.at[1])
		},
	}}
}

// pair is what a comparison is about. why says what is missing for one.
type pair struct {
	at      []fsys.Location
	folders bool
	why     kit.TextID
}

// toCompare are the two selected entries, or one of each of two folders side by side. Where nothing is selected, it is
// those folders themselves.
func (t *Tab) toCompare() pair {
	from := []*pane{t.here()}
	if t.split {
		from = t.panes
	}
	for _, p := range from {
		if p.browser == nil {
			return pair{why: textNotOpen}
		}
	}
	if t.split && t.selected() == 0 {
		return shownFolders(from[0].at.location(), from[1].at.location())
	}
	if t.here().browser.SelectionCount() == 2 {
		from = []*pane{t.here()}
	}
	out, folders := pair{}, 0
	for _, p := range from {
		for _, name := range p.chosen() {
			out.at = append(out.at, fsys.Location{Host: p.at.host, Path: name})
			if p.isFolder(name) {
				folders++
			}
		}
	}
	out.folders = folders > 0
	switch two := len(out.at) == 2; {
	case !two && t.split:
		out.why = textCompareSides
	case !two:
		out.why = textCompareTwo
	case folders == 1:
		out.why = textCompareKinds
	}
	return out
}

// selected counts the selected entries of both folders, which are open.
func (t *Tab) selected() int {
	n := 0
	for _, p := range t.panes {
		n += p.browser.SelectionCount()
	}
	return n
}

func shownFolders(left, right fsys.Location) pair {
	out := pair{at: []fsys.Location{left, right}, folders: true}
	if left == right {
		out.why = textCompareItself
	}
	return out
}

// isFolder reports whether the chosen entry at name is a folder. Of an entry of another folder only the selection knows
// something.
func (p *pane) isFolder(name string) bool {
	if info, shown := p.infos[nameShown.Replace(path.Base(name))]; shown && path.Dir(name) == p.at.dir {
		return info.Mode.IsDir()
	}
	return p.picked.folders[name]
}
