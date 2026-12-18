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
		Ready: func(t tui.Tab) kit.TextID { _, why := t.(*Tab).toCompare(); return why },
		Run: func(t tui.Tab) tea.Cmd {
			two, _ := t.(*Tab).toCompare()
			return t.(*Tab).opts.Compare(two[0], two[1])
		},
	}}
}

// toCompare are the two selected files, or of two folders side by side the chosen one of each. why says what is missing.
func (t *Tab) toCompare() (two []fsys.Location, why kit.TextID) {
	from := []*pane{t.here()}
	if p := t.here(); p.browser == nil {
		return nil, textNotOpen
	} else if t.split && p.browser.SelectionCount() != 2 {
		from = t.panes
	}
	for _, p := range from {
		if p.browser == nil {
			return nil, textNotOpen
		}
		for _, name := range p.chosen() {
			if info, shown := p.infos[nameShown.Replace(path.Base(name))]; shown && path.Dir(name) == p.at.dir && info.Mode.IsDir() {
				return nil, textCompareFiles
			}
			two = append(two, fsys.Location{Host: p.at.host, Path: name})
		}
	}
	switch {
	case len(two) == 2:
		return two, ""
	case t.split:
		return nil, textCompareSides
	}
	return nil, textCompareTwo
}
