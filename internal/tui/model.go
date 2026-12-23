package tui

import (
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/exteditor"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// minWidth and minHeight are the smallest terminal the frame is drawn in.
const (
	minWidth  = 40
	minHeight = 10
)

// Model is the Shell as Bubble Tea runs it. Every message ends in one drawing that keeps its click targets, so a
// click always meets the screen the person sees.
type Model struct{ s *Shell }

// New builds the interface for a terminal. Run does the rest; tests drive the Model themselves.
func New(opts Options, term Terminal) (Model, error) {
	s, err := newShell(opts, term)
	return Model{s}, err
}

// Attach names the function that hands messages of background work to the event loop.
func (m Model) Attach(send func(tea.Msg)) { m.s.send = send }

// Clock replaces the clock for tests.
func (m Model) Clock(now func() time.Time) { m.s.now = now }

// Close releases the tabs and everyone who still waits for an answer. Nothing may run after it.
func (m Model) Close() {
	close(m.s.ended)
	defer m.s.endUpdate()
	for _, t := range m.s.open() {
		if r, ok := t.(Rescuer); ok && !m.s.left {
			r.Rescue()
			continue
		}
		t.Close()
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.s.askColors(), m.s.askNewer(), m.s.openStart()}
	for _, start := range m.s.starts {
		cmds = append(cmds, start())
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.Take(msg)
	m.Draw()
	return m, tea.Batch(cmd, m.s.pics.take())
}

// Take is Update without the drawing. Only tests split the two, to draw once for many messages.
func (m Model) Take(msg tea.Msg) tea.Cmd {
	return tea.Batch(m.s.icons.Update(msg), m.s.handle(msg), m.s.dropAsks(), m.s.seekBranch())
}

// Draw draws the screen.
func (m Model) Draw() { m.s.draw() }

func (m Model) View() tea.View {
	v := tea.NewView(m.s.view)
	v.AltScreen, v.Images = true, m.s.images
	if m.s.prefs.MouseEnabled {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

// handle takes msg. An action expects the real tab, so a parked one that is active now opens before the next message.
func (s *Shell) handle(msg tea.Msg) tea.Cmd {
	cmd := s.dispatch(msg)
	return tea.Batch(cmd, s.wake())
}

func (s *Shell) dispatch(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case kit.InputBatch:
		var cmds []tea.Cmd
		for _, one := range msg {
			cmds = append(cmds, s.handle(one))
		}
		return tea.Batch(cmds...)
	case tea.WindowSizeMsg:
		return s.resize(msg)
	case tea.ForegroundColorMsg:
		s.fg = kit.ColorOf(msg.Color)
		s.restyle()
	case tea.BackgroundColorMsg:
		s.bg = kit.ColorOf(msg.Color)
		s.restyle()
	case thenMsg:
		return msg()
	case newerMsg:
		s.newer = string(msg)
	case tabMsg:
		for _, t := range s.open() {
			if t == msg.tab {
				return t.Update(msg.msg)
			}
		}
	case *askMsg, withdrawMsg, formMsg, tea.ClipboardMsg, exteditor.UnchangedMsg, exteditor.ChangedMsg, exteditor.FailedMsg:
		return s.promptMsg(msg)
	case tea.KeyPressMsg:
		return s.press(msg)
	case tea.PasteMsg:
		return s.paste(msg)
	case tea.MouseMsg:
		return s.mouseEvent(msg)
	}
	return nil
}

// press takes a key, unless it is the zero that the console of Windows sends for a shift held down before a letter. It
// reads as ctrl+space and would end the state in which the first letter typed replaces a name.
func (s *Shell) press(msg tea.KeyPressMsg) tea.Cmd {
	if s.term.Windows && msg.Code == tea.KeySpace && msg.Mod == tea.ModCtrl {
		return nil
	}
	return s.key(msg)
}

func (s *Shell) resize(msg tea.WindowSizeMsg) tea.Cmd {
	s.width, s.height = msg.Width, msg.Height
	if t := s.Active(); t != nil {
		return func() tea.Msg { return tabMsg{t, Resized{}} }
	}
	return nil
}

// promptMsg takes what background work or the terminal has for a prompt, and the result of an external editor.
func (s *Shell) promptMsg(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case *askMsg:
		s.takeAsk(msg)
	case withdrawMsg:
		s.withdraw(msg.open.shown)
		// The answer may have come just before, and nobody takes it any more.
		select {
		case a := <-msg.open.got:
			clear(a.secret)
		default:
		}
	case exteditor.UnchangedMsg, exteditor.ChangedMsg, exteditor.FailedMsg:
		return s.handed(msg)
	case formMsg:
		// The answer may come after the prompt is gone.
		if s.over == overlay(msg.overlay) {
			msg.overlay.SetPath(msg.result)
		}
	case tea.ClipboardMsg:
		if o, ok := s.over.(*formOverlay); ok {
			return o.offer(msg.Content)
		}
	}
	return nil
}

func (s *Shell) key(msg tea.KeyPressMsg) tea.Cmd {
	s.sel.Clear()
	s.message = nil
	// ctrl+c works under every prompt, so nothing a host asks can hold the person.
	if s.keys.Is(msg, kit.ActionForceQuit, kit.InputText) {
		return s.requestQuit()
	}
	if s.heldAsk() != nil && s.keys.Is(msg, ActAnswer, kit.InputText) {
		return s.answerHeld()
	}
	if o := s.top(); o != nil {
		// Nobody answers a question the terminal has no room to show.
		if s.tooSmall() {
			return nil
		}
		if id, ok := o.table().Match(msg, o.Input()); ok && s.lay(o, id) {
			return nil
		}
		return o.key(msg)
	}
	if s.page.tab != nil && s.keys.Is(msg, kit.ActionBack, s.input()) {
		return s.back()
	}
	if id, ok := s.pageKeys().Match(msg, s.input()); ok {
		if _, registered := s.action(id); registered {
			return s.run(id)
		}
	}
	if id, ok := s.shortcutFor(msg); ok {
		return s.run(id)
	}
	return s.toTab(msg)
}

func (s *Shell) paste(msg tea.PasteMsg) tea.Cmd {
	if o := s.top(); o != nil {
		if s.tooSmall() {
			return nil
		}
		return o.paste(msg.Content)
	}
	return s.toTab(msg)
}

// input says whether keys type text in the active tab.
func (s *Shell) input() kit.InputFocus {
	if t := s.Active(); t != nil {
		return t.Input()
	}
	return kit.InputNavigation
}

// mouseEvent reads the selection of text first: it holds a press back until the release shows whether it was a
// click or a drag.
func (s *Shell) mouseEvent(msg tea.MouseMsg) tea.Cmd {
	if p, ok := s.Active().(Pointer); ok && s.top() == nil && p.Point(s.mouse, msg) {
		s.sel.Clear()
		s.message = nil
		return nil
	}
	if text, copied := s.sel.Mouse(s.mouse, msg); copied {
		return s.Copy(text)
	}
	if _, ok := msg.(tea.MouseClickMsg); ok && s.sel.Holds() {
		return nil
	}
	if click, ok := s.sel.Replay(); ok {
		msg = click
	}
	o := s.top()
	if o == nil && s.page.tab == nil {
		if req := s.docs.Drag(s.mouse, msg); req.Kind != kit.DocTabNone {
			return s.tabRequest(req)
		}
	}
	r := s.mouse.Handle(msg)
	if !r.Handled {
		return nil
	}
	if _, wheel := msg.(tea.MouseWheelMsg); wheel {
		return s.wheel(o, r)
	}
	s.message = nil
	if o != nil {
		return s.clickOver(o, r)
	}
	return s.click(r)
}

// clickOver hands a click to the window o, after the keys every window has.
func (s *Shell) clickOver(o overlay, r kit.MouseResult) tea.Cmd {
	if r.Item == "" && s.lay(o, r.Action) {
		return nil
	}
	return o.click(r)
}

func (s *Shell) wheel(o overlay, r kit.MouseResult) tea.Cmd {
	switch {
	case o != nil:
		o.Wheel(r.WheelSteps)
		return nil
	case r.Zone == kit.ZoneDocTabs:
		return s.tabRequest(s.docs.Wheel(r.WheelSteps))
	case r.Zone == kit.ZoneTabs:
		return nil
	}
	return s.toTab(r)
}

// click runs what the mouse hit exactly as its key would.
func (s *Shell) click(r kit.MouseResult) tea.Cmd {
	// The parts of the kit name their targets alike, so only the zone tells the line of the tabs from a tab.
	if r.Zone == kit.ZoneDocTabs {
		if req, ok := s.docs.Click(r); ok {
			if s.docs.ChoiceOpen() {
				return s.show(tabsOverlay{s.docs, s}, nil)
			}
			return s.tabRequest(req)
		}
	}
	if s.nav.OpenClick(s.navigation(), r) {
		return s.show(menuOverlay{s.nav, s}, nil)
	}
	if r.Area != "" {
		return s.visitArea(r.Area)
	}
	if r.Action == ActBranch && r.Item == "" {
		return s.openBranch()
	}
	if r.Action != "" && r.Item == "" {
		return s.run(r.Action)
	}
	return s.toTab(r)
}

func (s *Shell) tooSmall() bool { return s.width < minWidth || s.height < minHeight }

// draw draws the screen once. The mouse map is off where the mouse is switched off and where the terminal is too
// small.
func (s *Shell) draw() {
	defer s.pics.begin()()
	s.sized = s.Active()
	if s.tooSmall() {
		s.images = nil
		s.view, s.mouse = s.text.Lookup(textTooSmall), kit.NewMouseMap(nil, false)
		return
	}
	s.syncTabs()
	s.styles = s.styles.WithIcons(s.icons) // with what the terminal has answered by now
	if w, ok := s.Active().(Worker); ok {
		r, inside := w.(ReadOnly)
		if at, ok := w.Workplace(); ok && at.Host == "" && !(inside && r.ReadOnly()) {
			s.lastFolder = at.Dir
		}
	}
	spec := s.navigation()
	spec.Width, spec.Height, spec.FooterRows, spec.Product = s.width, s.height, s.prefs.FooterRows, s.text.Lookup(textProduct)
	spec.Status, spec.Input, spec.Message, spec.Footer = s.marks(), s.input(), s.message, s.hints()
	frame := kit.NewFrame(s.pageKeys(), s.text)
	room := frame.Workspace(spec)
	var inner []kit.Target
	own := s.tabHints()
	spec.Workspace, inner = s.content(room.Width, room.Height)
	// Only the drawing tells a tab what it has room for, and so which keys act.
	if !slices.Equal(s.tabHints(), own) {
		spec.Footer = s.hints()
		room = frame.Workspace(spec)
		spec.Workspace, inner = s.content(room.Width, room.Height)
	}
	s.footer = spec.Footer
	view, targets := frame.Render(s.styles, spec)
	targets = append(targets, kit.OffsetTargets(inner, room.X, room.Y)...)
	for _, o := range append([]overlay{s.window()}, s.above...) {
		if o != nil {
			view, targets = s.drawOver(o, spec, view)
		}
	}
	s.settleAsks()
	s.view, s.images = s.icons.Place(s.styles, s.styles.Paint(view, s.width, s.height), s.width, s.height)
	s.mouse = kit.NewMouseMap(targets, s.prefs.MouseEnabled)
}

// content draws the page, or the line of the tabs over the active one.
func (s *Shell) content(width, height int) (string, []kit.Target) {
	if s.page.tab != nil {
		return s.page.tab.Draw(Room{Styles: s.styles, Width: width, Height: height})
	}
	line, targets := s.docs.View(s.styles, width, false)
	i := s.index(s.active)
	if i < 0 {
		return strings.Join([]string{line, "", s.text.Lookup(textEmpty)}, "\n"), targets
	}
	view, inner := s.drawTab(s.tabs[i], width, max(height-1, 1))
	return line + "\n" + view, append(targets, kit.OffsetTargets(inner, 0, 1)...)
}

// drawOver draws o over the screen, or in place of the tab where the terminal is too small for that.
func (s *Shell) drawOver(o overlay, spec kit.FrameSpec, behind string) (string, []kit.Target) {
	whole := kit.Rect{Width: s.width, Height: s.height}
	if view, targets, ok := o.Overlay(s.styles, behind, s.width, s.height, whole); ok {
		return view, targets
	}
	spec.Footer, spec.Input, spec.Message = o.Hints(), o.Input(), nil
	frame := kit.NewFrame(o.table(), s.text)
	room := frame.Workspace(spec)
	var inner []kit.Target
	spec.Workspace, inner = o.View(s.styles, room.Width, room.Height)
	spec.Footer = o.Hints() // only the drawing tells what scrolls
	view, targets := frame.Render(s.styles, spec)
	// The header and the navigation stay visible but take no click.
	footer := targets[:0]
	for _, t := range targets {
		if t.Action != "" && t.Item == "" && t.Rect.Y >= room.Y+room.Height {
			footer = append(footer, t)
		}
	}
	return view, append(footer, kit.OffsetTargets(inner, room.X, room.Y)...)
}

// marks are what the person has to react to: the header shows nothing else beside the name.
func (s *Shell) marks() []kit.StatusMark {
	var out []kit.StatusMark
	if t := s.Active(); t != nil && s.hosts != nil {
		if m, ok := s.hosts.Mark(t.Info().Target.Host); ok {
			out = append(out, m)
		}
	}
	if s.heldAsk() != nil {
		out = append(out, kit.StatusMark{Kind: kit.StatusWarn, Text: s.text.Lookup(textQuestionWaits), Rank: kit.MarkAlways, Action: ActAnswer})
	}
	for _, mark := range s.areaMarks {
		if m, ok := mark(); ok {
			out = append(out, m)
		}
	}
	if s.newer != "" {
		out = append(out, kit.StatusMark{Kind: kit.StatusOK, Text: s.text.Lookup(textNewer, s.named(s.newer)), Short: []string{s.newer}, NoGlyph: true, Action: kit.ActionUpdate})
	}
	if s.opts.Root {
		out = append(out, kit.StatusMark{Kind: kit.StatusWarn, Text: s.text.Lookup(textRoot), Short: []string{"root"}, Rank: kit.MarkAlways})
	}
	if s.opts.Admin {
		out = append(out, kit.StatusMark{Kind: kit.StatusWarn, Text: s.text.Lookup(textRoot + WindowsEnding), Short: []string{"admin"}, Rank: kit.MarkAlways})
	}
	return out
}

// HostName is the name the interface shows for a host.
func (s *Shell) HostName(host string) string {
	if host == "" {
		return s.text.Lookup(textThisDevice)
	}
	return host
}
