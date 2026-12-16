package folder

import (
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// reload reads the shown folder again and marks the entry mark once it is there; "" keeps the mark. What shows stays
// usable until the new list is complete.
func (p *pane) reload(mark string) tea.Cmd {
	if mark != "" {
		p.target = mark
	}
	loading := p.browser.Loading()
	switch {
	case loading && len(p.infos) == 0 && p.target == "":
		// Nothing came yet, so the open request takes the new list.
		return p.read()
	case !p.whole && (!loading || len(p.infos) == 0):
		mark := p.target
		if mark == "" {
			mark = p.spot().mark
		}
		cmd := p.show(p.at.dir, mark)
		p.entered = false
		return cmd
	}
	p.again, p.due, p.news, p.failed = true, false, map[string]fsys.Info{}, nil
	return p.read()
}

// renew puts what reload has read in the place of what shows. Where the person is in the middle of something the list
// would forget, it waits for the end of that.
func (p *pane) renew() tea.Cmd {
	if p.target == "" {
		// All entries at once leave the mark where it is, also on the one that only stood in for the lost entry.
		p.target = p.lost
	}
	_, held := p.state()
	if p.due = held && (!p.browser.Loading() || p.target != ""); p.due {
		return nil
	}
	mark := p.spot().mark
	if p.failed != nil {
		if !p.browser.Loading() {
			p.load = *p.browser.Load(parts(p.at.dir)).Load
		}
		p.browser.SetError(p.load, p.failed)
		p.infos, p.lost, p.whole, p.again = map[string]fsys.Info{}, mark, false, false
		p.loading()
		return nil
	}
	if p.news != nil {
		p.infos, p.news = p.news, nil
		p.entered = false
	}
	if _, ok := p.infos[nameShown.Replace(p.target)]; ok {
		mark = p.target
	} else {
		p.target = ""
	}
	p.fill(mark)
	p.target = ""
	p.sum()
	if p.looking {
		return nil
	}
	p.again = false
	return p.visit()
}

// fill gives the list all entries at once, with the mark on the entry mark, and ends it.
func (p *pane) fill(mark string) {
	query := ""
	if !p.browser.Loading() || p.target != "" {
		query, _ = p.state()
		p.load = loadMarked(p.browser, p.at.dir, mark)
	}
	entries := make([]kit.FileEntry, 0, len(p.infos))
	for _, info := range p.infos {
		entries = append(entries, p.entry(info))
	}
	if _, err := p.browser.SetEntries(p.load, entries); err != nil {
		p.tab.shell.Notify(kit.MessageError, err.Error())
	}
	p.whole = true
	if query != "" {
		p.browser.Act(kit.ActionSearch)
		if res, _ := p.browser.Update(tea.KeyPressMsg{Code: tea.KeyExtended, Text: query}); res.Search != nil {
			p.browser.SetSearchError(*res.Search, errors.New(p.tab.text(textNoSearch)))
		}
		p.browser.Act(tui.ActEnter)
	}
	p.lost = ""
	if at, _ := p.browser.Selected(); nameReal.Replace(at.Name) != mark {
		p.lost = mark
	}
}

// stateWidth has room for every control of the list in one line, and for a filter.
const stateWidth = 2000

// state is the filter of the list, and whether the person types it, chooses columns or selects a range. The list only
// draws these: the line of the filter is the one a click on starts typing, and the switch for hidden entries gives
// way to everything else.
func (p *pane) state() (query string, held bool) {
	view, targets := p.browser.View(kit.Styles{}, stateWidth, max(p.height, 12))
	held = true
	for _, t := range targets {
		switch t.Action {
		case actHidden:
			held = false
		case kit.ActionSearch:
			line := ansi.Strip(strings.Split(view, "\n")[t.Rect.Y])
			query = strings.TrimSpace(strings.TrimPrefix(line, p.tab.shell.Keys(Kind).Label(kit.ActionSearch)))
		}
	}
	return query, held || p.browser.Input() == kit.InputText
}

// The keys of the list that set the mark, and those that use the marked entry.
var (
	marking = []kit.ActionID{tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActFirst, tui.ActLast}
	using   = []kit.ActionID{tui.ActEnter, tui.ActToggle, actRange}
)

// keyed is the action of marking and using that msg stands for, or "".
func (p *pane) keyed(msg tea.KeyPressMsg) kit.ActionID {
	keys := p.tab.shell.Keys(Kind)
	for _, id := range slices.Concat(marking, using) {
		if keys.Is(msg, id, p.tab.Input()) {
			return id
		}
	}
	return ""
}

// choosing reports whether the list shows its columns to choose from.
func (p *pane) choosing() bool {
	return slices.ContainsFunc(p.browser.Hints(), func(h kit.Hint) bool { return h.Label == kit.TextFileDone })
}

// refuses reports whether the action id would use the marked entry while that is not listed, and says so.
func (p *pane) refuses(id kit.ActionID) bool {
	if p.lost == "" || !slices.Contains(using, id) || p.browser.Input() == kit.InputText || p.choosing() {
		return false
	}
	p.tab.shell.Notify(kit.MessageWarning, p.tab.text(textGone))
	return true
}

// settle keeps the mark where the person has just put it.
func (p *pane) settle() {
	if p.lost == "" && p.target == "" || p.choosing() {
		return
	}
	at, ok := p.browser.Selected()
	if !ok {
		return
	}
	p.lost, p.target = "", ""
	if !p.browser.Loading() {
		return
	}
	// The list gives up the entry it waits for only when a part comes while the mark is on another entry than at first.
	part := func() { _, _ = p.browser.AddEntries(p.load, nil) }
	part()
	for _, way := range [][2]kit.ActionID{{tui.ActDown, tui.ActUp}, {tui.ActUp, tui.ActDown}} {
		p.browser.Act(way[0])
		if now, _ := p.browser.Selected(); now.Name != at.Name {
			part()
			p.browser.Act(way[1])
			return
		}
	}
}

// found looks whether the entry to mark in a folder that still loads has come. In a folder just entered, one that is
// not there leaves the mark on the first entry.
func (p *pane) found(all bool) {
	at, _ := p.browser.Selected()
	_, listed := p.infos[nameShown.Replace(p.lost)]
	if nameReal.Replace(at.Name) == p.lost || p.entered && (listed || all) {
		p.lost = ""
	}
}

// unmarkedText is the reason why there is no marked entry: it is not listed, or otherwise none.
func (p *pane) unmarkedText(none kit.TextID) kit.TextID {
	if p.browser != nil && p.lost != "" {
		return textGone
	}
	return none
}
