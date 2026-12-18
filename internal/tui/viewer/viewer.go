// Package viewer shows the content of files: text in colours, anything else as bytes. It holds only a part of a file
// at any time, so a file may be of any size.
package viewer

import (
	"context"
	"embed"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/highlight/code"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "viewer"

//go:embed help
var helpFiles embed.FS

// colors is one for all, since it keeps texts that take too long from piling up.
var colors = code.New()

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Visit, where not nil, hears of every file that opens, and Missing of every one that is not there.
	Visit, Missing func(fsys.Location) tea.Cmd
	// Every is how long the viewer waits between two looks at a file it follows; 0 is one second.
	Every time.Duration
}

const (
	actGo      kit.ActionID = "viewer.go"
	actFollow  kit.ActionID = "viewer.follow"
	actHex     kit.ActionID = "viewer.hex"
	actWrap    kit.ActionID = "viewer.wrap"
	actNumbers kit.ActionID = "viewer.numbers"
	actNext    kit.ActionID = "viewer.next"
	actPrev    kit.ActionID = "viewer.prev"
)

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	if o.Every == 0 {
		o.Every = time.Second
	}
	return func(s *tui.Shell) tui.Area {
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Icon: icons.FileText, Single: true, Pin: tui.PinFile, Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				tab := newTab(s, o, t)
				return tab, tab.open()
			}}},
			Actions: actions(),
			Texts:   Texts(),
			Help:    tui.HelpPages(helpFiles),
		}
	}
}

func actions() []tui.Action {
	shown := func(t tui.Tab) kit.TextID {
		if t.(*Tab).page.ex == nil {
			return textNothing
		}
		return ""
	}
	searched := func(t tui.Tab) kit.TextID {
		if t.(*Tab).page.needle == nil {
			return textNoSearch
		}
		return shown(t)
	}
	add := func(a kit.Action, command string, priority int, ready func(tui.Tab) kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
		a.Pages = []string{string(Kind)}
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Priority: priority, Ready: ready,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) }}
	}
	letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	change := func(of func(*pager) *bool) func(*Tab) tea.Cmd {
		return func(t *Tab) tea.Cmd { t.page.toggle(of(&t.page)); return t.fill() }
	}
	info := tui.Standard(kit.ActionInfo)
	info.Explain = textExplainInfo
	return []tui.Action{
		add(letter(actGo, "g", textGo, textExplainGo), "place in file", 3, shown, (*Tab).askPlace),
		add(letter(actFollow, "L", textFollow, textExplainFollow), "follow", 2, shown, (*Tab).toggleFollow),
		add(letter(actHex, "H", textHex, textExplainHex), "hex", 5, shown, change(func(p *pager) *bool { return &p.hex })),
		add(letter(actWrap, "w", kit.TextLogWrap, textExplainWrap), "wrap lines", 4, shown, change(func(p *pager) *bool { return &p.wrap })),
		add(info, "info", 4, nil, (*Tab).toggleInfo),
		add(tui.Standard(kit.ActionReload), "reload file", 7, nil, (*Tab).reload),
		add(letter(actNumbers, "#", kit.TextViewNumbers, textExplainNumbers), "line numbers", 6, shown, change(func(p *pager) *bool { return &p.numbers })),
		add(letter(actNext, "]", kit.TextLogNextMatch, textExplainNext), "next match", 2, searched, func(t *Tab) tea.Cmd { return t.search(false) }),
		add(letter(actPrev, "[", kit.TextLogPrevMatch, textExplainPrev), "previous match", 2, searched, func(t *Tab) tea.Cmd { return t.search(true) }),
	}
}
