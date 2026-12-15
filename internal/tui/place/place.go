// Package place holds a tab that only names its place, until an area shows the content.
package place

import (
	"path"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "place"

const (
	textName  kit.TextID = "place.name"
	textEmpty kit.TextID = "place.empty"
)

// Area returns the area with this one kind of tab.
func Area(s *tui.Shell) tui.Area {
	return tui.Area{
		Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: "◆", Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
			return &tab{shell: s, target: t}, nil
		}}},
		Texts: i18n.Catalogs[kit.TextID]{
			i18n.English: {textName: "place", textEmpty: "qfiles does not show the content of a place yet."},
			i18n.German:  {textName: "Ort", textEmpty: "qfiles zeigt den Inhalt eines Orts noch nicht."},
		},
	}
}

type tab struct {
	shell  *tui.Shell
	target tui.Target
}

func (t *tab) Info() tui.Info {
	title := path.Base(t.target.Path)
	if t.target.Path == "" {
		title = "~"
	}
	return tui.Info{Target: t.target, Title: title}
}

func (t *tab) Draw(r tui.Room) (string, []kit.Target) {
	where := t.target.Path
	if where == "" {
		where = "~"
	}
	return "\n" + r.Styles.Truncate(kit.Escape(where), r.Width) + "\n\n" +
		r.Styles.Render(kit.StyleHint, r.Styles.Truncate(t.shell.Text().Lookup(textEmpty), r.Width)), nil
}

func (t *tab) Update(tea.Msg) tea.Cmd { return nil }
func (t *tab) Input() kit.InputFocus  { return kit.InputNavigation }
func (t *tab) Hints() []kit.Hint      { return nil }
func (t *tab) Close()                 {}
