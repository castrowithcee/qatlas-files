// Package compare shows how two files or two folders differ, each on a host of its own.
package compare

import (
	"context"
	"embed"
	"maps"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/diffview"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
)

// Kind is the kind of the tab for two files, and KindFolders that of the one for two folders.
const (
	Kind        tui.Kind = "compare"
	KindFolders tui.Kind = "comparefolders"
)

const (
	actNext kit.ActionID = "compare.next"
	actPrev kit.ActionID = "compare.prev"

	fieldSearch kit.FieldID = "search"

	// refresh is how often the tab tells how far it is.
	refresh = 250 * time.Millisecond
)

//go:embed help
var helpFiles embed.FS

// Comparisons is the area. Other areas start a comparison with Files or Folders.
type Comparisons struct {
	connect func(ctx context.Context, host string) (fsys.FS, error)
	shell   *tui.Shell
	// shelf takes entries of a comparison to paste them elsewhere.
	shelf *folder.Shelf
	// old and now are the files or folders of the tab that opens next, since a target has only one place.
	old, now fsys.Location
}

// New returns the area. connect returns the access to a host, as folder.Options.Connect does.
func New(connect func(ctx context.Context, host string) (fsys.FS, error), shelf *folder.Shelf) *Comparisons {
	return &Comparisons{connect: connect, shelf: shelf}
}

// Files compares two files in a tab of its own.
func (c *Comparisons) Files(old, now fsys.Location) tea.Cmd {
	c.old, c.now = old, now
	return c.shell.Open(tui.Target{Kind: Kind, Host: old.Host, Path: old.Path}, tui.InNewTab)
}

// Folders compares two folders with everything below them in a tab of its own.
func (c *Comparisons) Folders(left, right fsys.Location) tea.Cmd {
	c.old, c.now = left, right
	return c.shell.Open(tui.Target{Kind: KindFolders, Host: left.Host, Path: left.Path}, tui.InNewTab)
}

// Area is what the program registers.
func (c *Comparisons) Area(s *tui.Shell) tui.Area {
	c.shell = s
	texts := fileinfo.Texts()
	for lang, more := range diffview.Texts() {
		maps.Copy(texts[lang], more)
		maps.Copy(texts[lang], catalogs()[lang])
		maps.Copy(texts[lang], folderTexts()[lang])
	}
	return tui.Area{
		Kinds:   []tui.KindSpec{{Kind: Kind, Icon: icons.FileDiff, Open: c.open}, {Kind: KindFolders, Icon: icons.Folders, Open: c.openFolders}},
		Actions: slices.Concat(actions(), folderActions()),
		Texts:   texts,
		Help:    tui.HelpPages(helpFiles),
	}
}

func (c *Comparisons) open(tui.Target) (tui.Tab, tea.Cmd) {
	t := &Tab{shell: c.shell, connect: c.connect, old: c.old, now: c.now}
	t.ctx, t.end = context.WithCancel(context.Background())
	t.view.Text = t.text
	return t, t.load()
}

func actions() []tui.Action {
	on := func(a kit.Action, command string, priority int, run func(*Tab) tea.Cmd) tui.Action {
		a.Pages = []string{string(Kind)}
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Priority: priority, Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) }}
	}
	letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	move := func(a kit.Action, command string, match kit.TextID, back bool) tui.Action {
		change := a.Help
		out := on(a, command, 1, func(t *Tab) tea.Cmd { t.move(back); return nil })
		out.Label = func(t tui.Tab) kit.TextID {
			if t.(*Tab).view.Needle != nil {
				return match
			}
			return change
		}
		out.Ready = func(t tui.Tab) kit.TextID {
			if len(t.(*Tab).view.Diff.Hunks) == 0 {
				return textNoLines
			}
			return ""
		}
		return out
	}
	reload := tui.Standard(kit.ActionReload)
	reload.Explain = textExplainReload
	return []tui.Action{
		move(letter(actNext, "]", textNext, textExplainNext), "next difference", kit.TextLogNextMatch, false),
		move(letter(actPrev, "[", textPrev, textExplainPrev), "previous difference", kit.TextLogPrevMatch, true),
		on(reload, "reload comparison", 7, (*Tab).load),
	}
}
