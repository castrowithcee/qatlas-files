package folder

import (
	"path"
	"slices"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// PointAt implements tui.EntryPointer.
func (t *Tab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	i, r, ok := fromPane(r)
	if !ok || i >= len(t.panes) || t.panes[i].browser == nil {
		return tui.Pointed{}, false
	}
	p := t.panes[i]
	if _, ok := p.browser.MenuEntry(r); !ok {
		return tui.Pointed{}, false
	}
	t.active = i
	at, among := p.pointed()
	return tui.Pointed{ID: strings.Join(append([]string{p.at.host, at}, among...), "\x00"), Several: len(among) > 1}, true
}

// pointed is the path of the entry with the mark, and those of the selected entries where it is among them.
func (p *pane) pointed() (at string, among []string) {
	e, _ := p.browser.Selected()
	at = path.Join(p.at.dir, nameReal.Replace(e.Name))
	for _, names := range p.browser.Selection() {
		among = append(among, join(names))
	}
	if !slices.Contains(among, at) {
		among = nil
	}
	return at, among
}
