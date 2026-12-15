// Package quick is the list of favorites, projects, hosts and visited places that opens over the screen.
package quick

import (
	"context"
	"embed"
	"errors"
	"path"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/favorites"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actOpen     kit.ActionID = "quick"
	actBookmark kit.ActionID = "quick.bookmark"
	actNewTab   kit.ActionID = "quick.newtab"
	actEdit     kit.ActionID = "quick.edit"
	actRemove   kit.ActionID = "quick.remove"

	fieldWhat kit.FieldID = "what"
	fieldName kit.FieldID = "name"
	fieldTags kit.FieldID = "tags"

	// maxVisited is how many visited places the list shows.
	maxVisited = 30
)

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	Files *store.Store
	// History is nil where it cannot be opened.
	History *history.History
	// Hosts are the names in the SSH configuration. It opens no connection and may return names beside an error.
	Hosts func() ([]string, error)
}

// Quick is the area.
type Quick struct {
	Options
	shell     *tui.Shell
	favorites favorites.List
}

// New returns the area for o.
func New(o Options) *Quick {
	return &Quick{Options: o, favorites: favorites.List{File: o.Files.Favorites}}
}

// Area is the area for the frame.
func (q *Quick) Area(s *tui.Shell) tui.Area {
	q.shell = s
	letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	button := func(id kit.ActionID, key string, help kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelGlobal, DefaultKeys: []string{key}, Help: help, Pages: []string{tui.PickPage}}
	}
	return tui.Area{
		Actions: []tui.Action{
			{Action: letter(actOpen, "o", textQuick, textExplainQuick), Command: "quick access", Aliases: []string{"favorites", "projects", "recent"},
				Does: kit.CommandGo, Priority: 1, Run: func(tui.Tab) tea.Cmd { return q.open() }},
			{Action: letter(actBookmark, "*", textBookmark, textExplainBookmark), Command: "favorite", Aliases: []string{"bookmark"},
				Does: kit.CommandDo, Priority: 7, Ready: needsPlace, Run: func(t tui.Tab) tea.Cmd { return q.bookmark(places(t)) }},
		},
		Keys:  []kit.Action{button(actNewTab, "f6", textNewTab), button(actEdit, "f7", textEdit), button(actRemove, "ctrl+x", textRemove)},
		Mark:  func() (kit.StatusMark, bool) { return q.mark(), true },
		Texts: texts(),
		Help:  tui.HelpPages(helpFiles),
	}
}

func (q *Quick) text(id kit.TextID, args ...any) string { return q.shell.Text().Lookup(id, args...) }

func (q *Quick) mark() kit.StatusMark {
	return kit.StatusMark{Text: q.text(textQuick), Short: []string{q.text(textQuickShort)}, Rank: kit.MarkAlways, Action: actOpen}
}

func places(t tui.Tab) []tui.Bookmark {
	if b, ok := t.(tui.Bookmarker); ok {
		return b.Bookmarks()
	}
	return nil
}

func needsPlace(t tui.Tab) kit.TextID {
	if len(places(t)) == 0 {
		return textNoPlace
	}
	return ""
}

// Visit counts a visit of loc.
func (q *Quick) Visit(loc fsys.Location) tea.Cmd {
	if q.History == nil {
		return nil
	}
	return func() tea.Msg {
		// A visit that is not counted is no reason to disturb anyone.
		_ = q.History.Visit(context.Background(), loc, time.Now())
		return nil
	}
}

// entry is one line of the list.
type entry struct {
	group string
	loc   store.Location
	name  string
	tags  []string
}

// The groups, which also begin the IDs of their entries.
const (
	groupFavorites = "favorites"
	groupProjects  = "projects"
	groupHosts     = "hosts"
	groupVisited   = "visited"
)

// gather reads everything the list shows from this device. What cannot be read is missing, and err says so.
func (q *Quick) gather() (all []entry, err error) {
	marked, _, favErr := q.Files.Favorites.Load()
	for _, f := range marked.Favorites {
		all = append(all, entry{groupFavorites, f.Location, favorites.Name(f), f.Tags})
	}
	pinned, _, pinErr := q.Files.Projects.Load()
	for _, p := range pinned.Projects {
		all = append(all, entry{groupProjects, p.Location, projects.Name(p), nil})
	}
	names, hostErr := q.Hosts()
	for _, name := range names {
		all = append(all, entry{group: groupHosts, loc: store.Location{Host: name}, name: name})
	}
	var visitErr error
	if q.History != nil {
		var visited []history.Entry
		visited, visitErr = q.History.Ranked(context.Background(), maxVisited, time.Now())
		for _, v := range visited {
			all = append(all, entry{group: groupVisited, loc: store.Location(v.Location), name: path.Base(v.Path)})
		}
	}
	return all, errors.Join(favErr, pinErr, hostErr, visitErr)
}

// open shows the list. It reads only files of this device and connects to no host.
func (q *Quick) open() tea.Cmd {
	var all []entry
	var err error
	return q.shell.Background(func() { all, err = q.gather() }, func() tea.Cmd {
		if err != nil {
			q.shell.Notify(kit.MessageWarning, q.text(textUnread, err.Error()))
		}
		groups, items := q.rows(all)
		return q.shell.Pick(tui.Pick{
			Title: textQuick, Empty: textNothing,
			Columns: []kit.Column{{Title: textColumnName}, {Title: textColumnPlace, Flex: true, Dimmed: true}, {Title: textColumnTags, Optional: true, Dimmed: true}},
			Groups:  groups, Items: items,
			Buttons: []kit.FormButton{{Action: actNewTab, Label: textNewTab}, {Action: actEdit, Label: textEdit}, {Action: actRemove, Label: textRemove}},
			Open:    func(id kit.ItemID) tea.Cmd { return q.show(find(all, id), tui.Here) },
			Press: func(act kit.ActionID, id kit.ItemID, p *tui.Picker) tea.Cmd {
				return q.press(act, find(all, id), p, func(now []entry) { all = now })
			},
		})
	})
}

// id names an entry by what it is, so the mark stays on it when the list is filled again.
func (e entry) id() kit.ItemID {
	return kit.ItemID(e.group + " " + strconv.Quote(fsys.Location(e.loc).String()))
}

func find(all []entry, id kit.ItemID) entry {
	for _, e := range all {
		if e.id() == id {
			return e
		}
	}
	return entry{}
}

func (q *Quick) rows(all []entry) ([]kit.ListGroup, []kit.ListItem) {
	groups := []kit.ListGroup{{Key: groupFavorites, Title: q.text(textFavorites)}, {Key: groupProjects, Title: q.text(textProjects)},
		{Key: groupVisited, Title: q.text(textVisited)}, {Key: groupHosts, Title: q.text(textHosts)}}
	seen := map[kit.ItemID]bool{}
	var items []kit.ListItem
	for _, e := range all {
		// A file edited by hand may name a place twice.
		if seen[e.id()] {
			continue
		}
		seen[e.id()] = true
		place := fsys.Location(e.loc).String()
		if e.group == groupHosts {
			place = ""
		}
		items = append(items, kit.ListItem{ID: e.id(), Group: e.group, Cells: []string{e.name, place, strings.Join(e.tags, " ")}})
	}
	return groups, items
}

func (q *Quick) show(e entry, where tui.Where) tea.Cmd {
	return q.shell.Open(tui.Target{Host: e.loc.Host, Path: e.loc.Path}, where)
}

func (q *Quick) press(act kit.ActionID, e entry, p *tui.Picker, keep func([]entry)) tea.Cmd {
	switch act {
	case actNewTab:
		p.Close()
		return q.show(e, tui.InNewTab)
	case actEdit:
		if e.group != groupFavorites {
			p.SetNote(q.text(textOnlyFavorites), true)
			return nil
		}
		return q.edit(e)
	case actRemove:
		if e.group == groupHosts {
			p.SetNote(q.text(textHostStays), true)
			return nil
		}
		return q.shell.Confirm(tui.Prompt{Title: textRemoveTitle, Question: q.text(textRemoveAsk, e.name), Consequence: q.text(textRemoveThen),
			Details: []string{fsys.Location(e.loc).String()}, Yes: textRemove}, func() tea.Cmd {
			if err := q.remove(e); err != nil {
				p.SetNote(err.Error(), true)
				return nil
			}
			all, _ := q.gather()
			keep(all)
			if err := p.Fill(q.rows(all)); err != nil {
				p.SetNote(err.Error(), true)
			}
			return nil
		})
	}
	return nil
}

// remove takes e out of its own list alone.
func (q *Quick) remove(e entry) error {
	switch e.group {
	case groupFavorites:
		return q.favorites.Remove(e.loc)
	case groupProjects:
		return projects.Pins{Files: q.Files}.Drop(e.loc)
	case groupVisited:
		return q.History.Forget(context.Background(), fsys.Location(e.loc))
	}
	return nil
}

// Missing asks whether to keep the entries for loc, which is not there any more.
func (q *Quick) Missing(loc fsys.Location) tea.Cmd {
	var gone []entry
	return q.shell.Background(func() {
		all, _ := q.gather()
		for _, e := range all {
			if e.group != groupHosts && e.loc == store.Location(loc) {
				gone = append(gone, e)
			}
		}
	}, func() tea.Cmd {
		if len(gone) == 0 {
			return nil
		}
		return q.shell.Confirm(tui.Prompt{Title: textGoneTitle, Question: q.text(textGone, loc.String()), Consequence: q.text(textRemoveThen),
			Yes: textRemove, No: textKeep}, func() tea.Cmd {
			var errs []error
			for _, e := range gone {
				errs = append(errs, q.remove(e))
			}
			if err := errors.Join(errs...); err != nil {
				q.shell.Notify(kit.MessageError, err.Error())
			}
			return nil
		})
	})
}

// bookmark asks for the name and the tags of a new favorite, or of the one that is there.
func (q *Quick) bookmark(places []tui.Bookmark) tea.Cmd {
	var choices []kit.Choice
	for i, p := range places {
		choices = append(choices, kit.Choice{ID: kit.ChoiceID(strconv.Itoa(i)), Text: kit.Escape(fsys.Location(p.Kept()).String())})
	}
	old, _ := q.favorites.At(places[0].Place)
	fields := []kit.FormField{{ID: fieldWhat, Kind: kit.FieldChoice, Label: textColumnPlace, Choices: choices, Value: kit.FormValue{Choice: choices[0].ID}}}
	return q.shell.AskForm(tui.FormPrompt{Title: textBookmarkTitle, Yes: textSave, Fields: append(fields, nameAndTags(old)...),
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			i, _ := strconv.Atoi(string(values[fieldWhat].Choice))
			place := places[i]
			err := q.favorites.Set(place.Place, place.Kind, values[fieldName].Text, favorites.Tags(values[fieldTags].Text))
			if err != nil {
				q.shell.Notify(kit.MessageError, err.Error())
				return nil
			}
			q.shell.Notify(kit.MessageResult, q.text(textSaved, path.Base(place.Path)))
			return nil
		}})
}

func nameAndTags(f store.Favorite) []kit.FormField {
	return []kit.FormField{
		{ID: fieldName, Kind: kit.FieldText, Label: textColumnName, Hint: textNameHint, Value: kit.FormValue{Text: f.Name}},
		{ID: fieldTags, Kind: kit.FieldText, Label: textColumnTags, Hint: textTagsHint, Value: kit.FormValue{Text: strings.Join(f.Tags, " ")}},
	}
}

// edit changes a favorite and comes back to the list.
func (q *Quick) edit(e entry) tea.Cmd {
	return q.shell.AskForm(tui.FormPrompt{Title: textEditTitle, Yes: textSave, Fields: nameAndTags(store.Favorite{Name: e.name, Tags: e.tags}),
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			if err := q.favorites.Change(e.loc, values[fieldName].Text, favorites.Tags(values[fieldTags].Text)); err != nil {
				q.shell.Notify(kit.MessageError, err.Error())
				return nil
			}
			return q.open()
		}})
}
