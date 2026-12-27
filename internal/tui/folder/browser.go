package folder

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// build makes the list for a host with the view v, in the language in force.
func (p *pane) build(host string, v store.FolderView) error {
	hidden := kit.FileHiddenOff
	if v.Hidden {
		hidden = kit.FileHiddenShown
	}
	on := func(name string) bool { return slices.Contains(v.Columns, name) }
	keys, err := p.tab.keymap()
	if err != nil {
		return err
	}
	b, err := kit.NewFileBrowser(kit.FileBrowserSpec{
		Keys: browserKeys(), RootLabel: p.tab.shell.HostName(host), Select: true, Marks: true, Menu: true, Hidden: hidden,
		Sort:    kit.FileSort{By: kit.FileSortName + kit.FileSortBy(max(slices.Index(store.FolderSorts, v.Sort), 0)), Descending: v.Descending, DirsFirst: v.FoldersFirst},
		Columns: &kit.FileColumns{Size: on("size"), Modified: on("modified"), Rights: on("rights"), Owner: on("owner"), Group: on("group")},
	}, keys, p.tab.shell.Text())
	if err != nil {
		return err
	}
	p.browser = b
	return nil
}

// translate makes the list anew in another language, with the same entries, mark and selection.
func (p *pane) translate() tea.Cmd {
	if p.browser == nil {
		return nil
	}
	old, spot := p.browser, p.spot()
	if err := p.build(p.at.host, viewOf(old, p.tab.view)); err != nil {
		p.tab.shell.Notify(kit.MessageError, err.Error())
		return nil
	}
	choose(p.browser, old.Selection())
	if !p.whole {
		return p.show(spot.dir, spot.mark)
	}
	p.target = ""
	p.load = loadMarked(p.browser, spot.dir, spot.mark)
	p.fill(spot.mark)
	return nil
}

// viewOf is how b shows its folder.
func viewOf(b *kit.FileBrowser, was store.FolderView) store.FolderView {
	s, c := b.Sort(), b.Columns()
	v := store.FolderView{Sort: store.FolderSorts[s.By-kit.FileSortName], Descending: s.Descending, FoldersFirst: s.DirsFirst,
		Hidden: b.ShowsHidden(), Preview: was.Preview, Archive: was.Archive}
	for i, on := range []bool{c.Size, c.Modified, c.Rights, c.Owner, c.Group} {
		if on {
			v.Columns = append(v.Columns, store.FolderColumns[i])
		}
	}
	return v
}

// The kit has no call that marks or selects an entry by its name. Its list of matches does both, so the two
// functions below fill that list themselves: a match that is opened shows its folder with the entry marked, and a
// range over all matches selects them.

// asMatches shows paths as the matches of a search below the folder b is in.
func asMatches(b *kit.FileBrowser, paths [][]string) bool {
	b.Act(kit.ActionSearch)
	b.Update(tea.KeyPressMsg{Code: '*', Text: "*"})
	res, _ := b.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	if res.Search == nil {
		return false
	}
	found := kit.FileFound{Matches: make([]kit.FileMatch, len(paths))}
	for i, p := range paths {
		found.Matches[i].Path = p
	}
	b.SetMatches(*res.Search, found)
	return true
}

// loadMarked asks for the folder dir and marks the entry mark once it is listed. Without one, or where it does not
// show, the first entry has the mark.
func loadMarked(b *kit.FileBrowser, dir, mark string) kit.FileLoad {
	names := parts(dir)
	// The list keeps its entries and filter while it loads the folder it shows, so it leaves that first.
	b.Load(append(slices.Clone(names), "x"))
	load := b.Load(names).Load
	if mark == "" {
		return *load
	}
	if asMatches(b, [][]string{append(slices.Clone(names), nameShown.Replace(mark))}) {
		if res, _ := b.Act(tui.ActEnter); res.Load != nil {
			return *res.Load
		}
	}
	return *b.Load(names).Load
}

// choose selects paths in a list that has no selection yet. It leaves b at the root.
func choose(b *kit.FileBrowser, paths [][]string) {
	if len(paths) == 0 {
		return
	}
	hidden := b.ShowsHidden()
	if !hidden {
		b.Act(actHidden)
	}
	b.Load(nil)
	if asMatches(b, paths) {
		for _, id := range []kit.ActionID{tui.ActFirst, actRange, tui.ActLast, actRange} {
			b.Act(id)
		}
	}
	if !hidden {
		b.Act(actHidden)
	}
}
