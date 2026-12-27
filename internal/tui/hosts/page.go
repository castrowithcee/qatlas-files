package hosts

import (
	"context"
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// page is the tab with the hosts of the SSH configuration.
type page struct {
	link *link
	list *kit.List
	// broken is why the list cannot be built, which is a mistake in this package.
	broken error
	ctx    context.Context
	stop   context.CancelFunc

	names []string
	// shown are the states and versions the list holds.
	shown [][2]string
	// values are the settings of the hosts that were marked so far, empty while ssh is asked for them.
	values map[string]string
}

type loaded struct {
	names []string
	err   error
	// missing says why this device reaches no host at all.
	missing error
}

type valued struct{ host, text string }

func (l *link) open(tui.Target) (tui.Tab, tea.Cmd) {
	p := &page{link: l, values: map[string]string{}}
	p.ctx, p.stop = context.WithCancel(context.Background())
	p.build()
	l.page = p
	return p, p.load()
}

func (p *page) build() {
	s := p.link.shell
	p.list, p.broken = kit.NewList(kit.ListSpec{Columns: []kit.Column{{Title: textColumnHost}, {Title: textColumnState, Dimmed: true},
		{Title: textColumnProgram, Dimmed: true}},
		Keys: tui.ListKeys(), Menu: true, Empty: textEmpty}, s.Keys(Kind), s.Text())
	p.shown = nil
}

// load reads the configuration again.
func (p *page) load() tea.Cmd {
	conns := p.link.conns
	return func() tea.Msg {
		names, err := conns.Hosts()
		return loaded{names, err, conns.Available()}
	}
}

// fill puts the hosts with their present states and versions into the list.
func (p *page) fill() {
	text := p.link.shell.Text()
	words := map[ssh.State]kit.TextID{ssh.Connecting: textConnecting, ssh.Connected: textConnected, ssh.Disconnected: textDisconnected}
	now := make([][2]string, len(p.names))
	for i, name := range p.names {
		state, _ := p.link.conns.State(name)
		now[i] = [2]string{text.Lookup(words[state]), p.link.version(name, state)}
	}
	if p.shown != nil && slices.Equal(now, p.shown) {
		return
	}
	items := make([]kit.ListItem, len(p.names))
	for i, name := range p.names {
		items[i] = kit.ListItem{ID: kit.ItemID(name), Cells: []string{name, now[i][0], now[i][1]}}
	}
	p.shown = now
	if err := p.list.SetItems(items); err != nil {
		p.broken = err
	}
}

// inquire asks ssh for the values of the marked host once.
func (p *page) inquire() tea.Cmd {
	id, ok := p.list.Selected()
	host := string(id)
	if _, known := p.values[host]; !ok || known {
		return nil
	}
	p.values[host] = ""
	ctx, conns, text := p.ctx, p.link.conns, p.link.shell.Text()
	return p.link.shell.For(p, func() tea.Msg {
		set, err := conns.Settings(ctx, host)
		if err != nil {
			return valued{host, err.Error()}
		}
		where := set.User + "@" + set.HostName + ":" + set.Port
		if set.Jump != "" {
			where = text.Lookup(textVia, where, set.Jump)
		}
		return valued{host, where}
	})
}

func (p *page) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: Kind}, Title: p.link.shell.Text().Lookup(textName)}
}

func (p *page) Update(msg tea.Msg) tea.Cmd {
	if p.broken != nil {
		return nil
	}
	var opened kit.ItemID
	switch msg := msg.(type) {
	case loaded:
		p.take(msg)
		return tea.Batch(p.inquire(), p.link.learn())
	case valued:
		p.values[msg.host] = msg.text
	case tui.LanguageChanged:
		marked, _ := p.list.Selected()
		p.build()
		p.fill()
		p.list.Select(marked)
		return p.link.shell.For(p, p.load())
	case tea.KeyPressMsg:
		opened, _ = p.list.Update(msg)
	case tea.PasteMsg:
		p.list.Paste(msg.Content)
	case kit.ActionID:
		opened, _ = p.list.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			p.list.Wheel(msg.WheelSteps)
		} else {
			opened, _ = p.list.Click(msg)
		}
	}
	if opened != "" {
		return p.link.shell.Open(tui.Target{Host: string(opened)}, tui.InNewTab)
	}
	return p.inquire()
}

// PointAt implements tui.EntryPointer.
func (p *page) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	return tui.PointInList(p.list, r, func(id kit.ItemID) string { return string(id) })
}

func (p *page) take(msg loaded) {
	text := p.link.shell.Text()
	p.names, p.shown = msg.names, nil
	clear(p.values)
	switch {
	case errors.Is(msg.missing, ssh.ErrOldProgram):
		p.list.SetNote(text.Lookup(textOldProgram), true)
	case msg.missing != nil:
		p.list.SetNote(text.Lookup(textNoProgram), true)
	case msg.err != nil:
		p.list.SetNote(text.Lookup(textUnreadable, msg.err.Error()), true)
	default:
		p.list.SetNote("", false)
	}
	p.fill()
}

func (p *page) Draw(r tui.Room) (string, []kit.Target) {
	if p.broken != nil {
		return r.Styles.Truncate(kit.Escape(p.broken.Error()), r.Width), nil
	}
	p.fill()
	// The last two lines hold the values of the marked host.
	view, targets := p.list.View(r.Styles, r.Width, max(r.Height-2, 1))
	if id, ok := p.list.Selected(); ok && r.Height > 4 {
		view += "\n\n" + r.Styles.Render(kit.StyleHint, r.Styles.Truncate(kit.Escape(p.values[string(id)]), r.Width))
	}
	return view, targets
}

func (p *page) Input() kit.InputFocus {
	if p.broken != nil {
		return kit.InputNavigation
	}
	return p.list.Input()
}

func (p *page) Hints() []kit.Hint {
	if p.broken != nil {
		return nil
	}
	return p.list.Hints()
}

func (p *page) Close() {
	p.stop()
	if p.link.page == p {
		p.link.page = nil
	}
}

// Back implements tui.Backer.
func (p *page) Back() bool {
	if p.broken != nil {
		return false
	}
	_, done := p.list.Act(kit.ActionBack)
	return done
}
