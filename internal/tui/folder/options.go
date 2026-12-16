package folder

import (
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const actOptions kit.ActionID = "folder.options"

// The groups of the view options.
const (
	optSort    = "sort"
	optOrder   = "order"
	optShow    = "show"
	optColumns = "columns"
)

// option is one line of the view options.
type option struct {
	group string
	text  kit.TextID
	// on reports whether list b has it, and set switches to it, or it off where it is no choice of one.
	on  func(b *kit.FileBrowser) bool
	set func(b *kit.FileBrowser)
}

// choice reports whether only one of the group holds.
func (o option) choice() bool { return o.group == optSort || o.group == optOrder }

func press(ids ...kit.ActionID) func(*kit.FileBrowser) {
	return func(b *kit.FileBrowser) {
		for _, id := range ids {
			b.Act(id)
		}
	}
}

// viewOptions are the lines in their order. The list has a key for each change, but no call that sets one.
func viewOptions() []option {
	var out []option
	for i, text := range []kit.TextID{textByName, textBySize, textByTime, textByKind} {
		by := kit.FileSortName + kit.FileSortBy(i)
		out = append(out, option{optSort, text, func(b *kit.FileBrowser) bool { return b.Sort().By == by }, func(b *kit.FileBrowser) {
			down := b.Sort().Descending
			for range 4 {
				if b.Sort().By != by {
					b.Act(actSort)
				}
			}
			if b.Sort().Descending != down {
				b.Act(actReverse)
			}
		}})
	}
	for _, down := range []bool{false, true} {
		text := kit.TextFileAscending
		if down {
			text = kit.TextFileDescending
		}
		out = append(out, option{optOrder, text, func(b *kit.FileBrowser) bool { return b.Sort().Descending == down }, func(b *kit.FileBrowser) {
			if b.Sort().Descending != down {
				b.Act(actReverse)
			}
		}})
	}
	out = append(out, option{optShow, kit.TextFileDirsFirst, func(b *kit.FileBrowser) bool { return b.Sort().DirsFirst }, press(actDirsFirst)},
		option{optShow, kit.TextFileHidden, (*kit.FileBrowser).ShowsHidden, press(actHidden)})
	for i, text := range []kit.TextID{kit.TextFileColSize, kit.TextFileColModified, kit.TextFileColRights, kit.TextFileColOwner, kit.TextFileColGroup} {
		steps := append([]kit.ActionID{actColumns, tui.ActFirst}, slices.Repeat([]kit.ActionID{tui.ActDown}, i)...)
		out = append(out, option{optColumns, text, func(b *kit.FileBrowser) bool {
			c := b.Columns()
			return []bool{c.Size, c.Modified, c.Rights, c.Owner, c.Group}[i]
		}, press(append(steps, tui.ActToggle, actColumns)...)})
	}
	return out
}

// askView shows the view options of the active folder. Each choice applies at once, and the list stays open.
func (t *Tab) askView() tea.Cmd {
	p := t.here()
	// A range or the choice of columns would read the keys of the options.
	if _, held := p.state(); held {
		p.act(kit.ActionBack)
	}
	options := viewOptions()
	groups := []kit.ListGroup{{Key: optSort, Title: t.text(textOptSort)}, {Key: optOrder, Title: t.text(textOptOrder)},
		{Key: optShow, Title: t.text(textOptShow)}, {Key: optColumns, Title: t.text(textOptColumns)}}
	items := func() []kit.ListItem {
		out := make([]kit.ListItem, len(options))
		for i, o := range options {
			mark := " "
			if o.on(p.browser) {
				mark = "x"
			}
			box := "[" + mark + "] "
			if o.choice() {
				box = "(" + mark + ") "
			}
			out[i] = kit.ListItem{ID: kit.ItemID(strconv.Itoa(i)), Group: o.group, Cells: []string{box + t.text(o.text)}}
		}
		return out
	}
	return t.shell.Pick(tui.Pick{Screen: "folder/view", Title: textOptions, Empty: textNoOption, Columns: []kit.Column{{Title: textOption}}, Groups: groups, Items: items(),
		Choose: func(id kit.ItemID, list *tui.Picker) tea.Cmd {
			n, err := strconv.Atoi(string(id))
			if err != nil {
				return nil
			}
			cmd := p.do("", func(b *kit.FileBrowser) (kit.FileResult, bool) {
				options[n].set(b)
				return kit.FileResult{}, true
			})
			if err := list.Fill(groups, items()); err != nil {
				t.shell.Notify(kit.MessageError, err.Error())
			}
			return t.shell.For(t, cmd)
		}})
}

func needsList(t tui.Tab) kit.TextID {
	if t.(*Tab).here().browser == nil {
		return textNotOpen
	}
	return ""
}

const (
	textOptions        kit.TextID = "folder.options"
	textExplainOptions kit.TextID = "folder.options.explain"
	textOption         kit.TextID = "folder.options.one"
	textNoOption       kit.TextID = "folder.options.none"
	textOptSort        kit.TextID = "folder.options.sort"
	textOptOrder       kit.TextID = "folder.options.order"
	textOptShow        kit.TextID = "folder.options.show"
	textOptColumns     kit.TextID = "folder.options.columns"
	textByName         kit.TextID = "folder.options.name"
	textBySize         kit.TextID = "folder.options.size"
	textByTime         kit.TextID = "folder.options.time"
	textByKind         kit.TextID = "folder.options.kind"
)

func optionTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textOptions: "view options", textExplainOptions: "Chooses the order, hidden entries and columns of the list.", textOption: "Option", textNoOption: "No option matches.",
			textOptSort: "Sort by", textOptOrder: "Order", textOptShow: "Show", textOptColumns: "Columns",
			textByName: "name", textBySize: "size", textByTime: "date", textByKind: "type",
		},
		i18n.German: {
			textOptions: "Ansicht", textExplainOptions: "Wählt Reihenfolge, versteckte Einträge und Spalten der Liste.", textOption: "Option", textNoOption: "Keine Option passt.",
			textOptSort: "Sortieren nach", textOptOrder: "Reihenfolge", textOptShow: "Anzeigen", textOptColumns: "Spalten",
			textByName: "Name", textBySize: "Größe", textByTime: "Datum", textByKind: "Art",
		},
	}
}
