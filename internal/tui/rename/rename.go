// Package rename gives several entries of one host new names in a list, one name in each line.
package rename

import (
	"context"
	"embed"
	"maps"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "rename"

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Journal takes every operation, so that it can be undone.
	Journal *fileops.Journal
	// Jobs runs the operations.
	Jobs *jobs.Queue
}

// Lists is the area. Other areas open a list with Open.
type Lists struct {
	opts  Options
	shell *tui.Shell
	// next is for the tab that opens next, since a target has only one place.
	next request
}

// request is what a list is about.
type request struct {
	host  string
	paths []string
	// from is the tab that shows again once the list closes, and started runs then.
	from    tui.Target
	started func() tea.Cmd
}

// New returns the area.
func New(o Options) *Lists { return &Lists{opts: o} }

// Open shows the names of the entries at paths in a tab of its own. Once the person has agreed to the new ones, that tab
// gives way to the active one, and started runs.
func (l *Lists) Open(host string, paths []string, started func() tea.Cmd) tea.Cmd {
	paths = slices.Clone(paths)
	slices.SortFunc(paths, func(a, b string) int {
		if c := strings.Compare(path.Dir(a), path.Dir(b)); c != 0 {
			return c
		}
		return strings.Compare(path.Base(a), path.Base(b))
	})
	l.next = request{host: host, paths: paths, from: l.shell.Active().Info().Target, started: started}
	return l.shell.Open(tui.Target{Kind: Kind, Host: host, Path: path.Dir(paths[0])}, tui.InNewTab)
}

// Area is what the program registers.
func (l *Lists) Area(s *tui.Shell) tui.Area {
	l.shell = s
	texts := fileinfo.Texts()
	for lang, more := range catalogs() {
		maps.Copy(texts[lang], more)
	}
	save := tui.Standard(kit.ActionSave, Kind)
	save.Help, save.Explain = kit.TextKeyRename, textExplainSave
	return tui.Area{
		Kinds: []tui.KindSpec{{Kind: Kind, Icon: icons.Edit, Open: func(at tui.Target) (tui.Tab, tea.Cmd) {
			t := &Tab{shell: s, opts: l.opts, request: l.next, at: at}
			t.ctx, t.stop = context.WithCancel(context.Background())
			return t, t.open()
		}}},
		Actions: []tui.Action{{Action: save, Command: "rename entries", Does: kit.CommandDo, Priority: 1,
			Ready: func(t tui.Tab) kit.TextID { return t.(*Tab).idle() }, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).check() }}},
		Keys:  tui.EditorActions(Kind),
		Texts: texts,
		Help:  tui.HelpPages(helpFiles),
	}
}
