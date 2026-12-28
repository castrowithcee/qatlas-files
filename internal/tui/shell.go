package tui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Options are what the frame needs from the program.
type Options struct {
	// Store holds the files of qfiles on this device, with the theme and the language among them.
	Store *store.Store
	// Root says that the person is logged in as root, and Admin that qfiles runs as administrator on Windows.
	Root, Admin bool
	// Newer names a newer release of qfiles, or "". It runs once in the background; nil asks nothing.
	Newer func(context.Context) (string, error)
	// Version is the running release the header names; "" names none and no newer one either.
	Version string
	// Update looks for the release to install when the person asks for it; nil in a build that cannot update.
	Update func(context.Context) (Release, error)
	// ChangeVersion lists the releases a person may change to. It fails with ErrDevelopmentBuild or ErrNoNetwork where
	// that is the reason; nil only where no list is wired.
	ChangeVersion func(context.Context) (VersionList, error)
	// Start is the first tab. An empty kind is the first kind of the first area.
	Start Target
	// Leave, where not nil, hears at the end which local folder was active last. The calling shell goes there.
	Leave func(dir string)
	// Areas build what each area brings. They keep the Shell for their actions and tabs.
	Areas []func(*Shell) Area
}

// Terminal is what the terminal can show and take.
type Terminal struct {
	Profile kit.ColorProfile
	Charset kit.CharsetMode
	// Tmux says that the output passes through tmux.
	Tmux bool
	// Windows says that it is the console of Windows.
	Windows bool
	// Environ is the environment of the terminal in the form of os.Environ.
	Environ []string
}

// Shell is the frame around the tabs: it holds the tabs, the actions and the prompts, and the areas reach all of
// them through it. Except for Ask, Post and Text, its methods belong to the event loop.
type Shell struct {
	opts    Options
	term    Terminal
	start   Kind
	kinds   map[Kind]KindSpec
	actions *actionSet
	help    helpSet
	starts  []func() tea.Cmd
	// areaMarks are the marks of the areas for the header.
	areaMarks []func() (kit.StatusMark, bool)
	// entries are the Entries of the areas.
	entries []func(Tab) []Entry
	// shortcutSources are the Shortcuts of the areas.
	shortcutSources []func() []Shortcut
	// works are the Work of every area, some nil.
	works []func() []string
	texts i18n.Catalogs[kit.TextID]

	prefs  uiprefs.Prefs
	schema uiprefs.Schema
	themes *kit.ThemeSet
	// fg and bg are what the terminal reported; the terminal theme needs both.
	fg, bg kit.Color
	styles kit.Styles
	icons  *kit.Icons
	// iconList is what icons holds, and images the pictures on the screen.
	iconList []kit.Icon
	images   []tea.Image
	pics     pictures

	keys *kit.Keymap
	// keysWith are those of KeysWith.
	keysWith map[Kind]*kit.Keymap
	text     kit.Translator
	// shared is text for other goroutines.
	shared atomic.Pointer[kit.Translator]
	docs   *kit.DocTabs
	nav    *kit.PathNav

	tabs   []openTab
	active kit.DocTabID
	lastID int
	// pages are the kinds with a page, in the order of the navigation.
	pages []Kind
	page  openPage
	// trail is where the person came from, the last step at the end and "" for the tabs. It has one while a page shows.
	trail []Kind

	over overlay
	asks []*ask
	// above is the help and the action overview over the window that has the input otherwise, the top one last.
	above []overlay
	// left says that the person has ended the program.
	left     bool
	quitting bool
	// lastFolder is the local folder that was active last, and staying says that nobody wants to go there.
	lastFolder string
	staying    bool
	newer      string // the newer release, once known
	update     updating
	message    *kit.Message
	notified   time.Time // when message came
	refused    refused
	// toasted says that the last drawing shows the toast.
	toasted bool
	// tick asks for msg after d, and ticking says that one is on its way.
	tick    func(d time.Duration, msg tea.Msg) tea.Cmd
	ticking bool
	inbox   kit.Inbox

	width, height int
	mouse         *kit.MouseMap
	// bar are the hints of the last drawing.
	bar []kit.Hint
	sel kit.TextSelection
	// screen is the finished drawing, and view that with what lies under the pointer highlighted.
	screen, view string
	clicks       kit.Clicks
	hover        kit.Hover
	// sized is what was active at the last drawing, which tells it how large it is.
	sized Tab

	hosts Hosts
	repos Repos
	home  func(context.Context, string) (string, error)
	now   func() time.Time
	// handed waits for the external editor that has the terminal.
	handed func(tea.Msg) tea.Cmd

	// send reaches the event loop from other goroutines, and ended closes with it.
	send  func(tea.Msg)
	ended chan struct{}
}

// Windows says that qfiles runs on a device with Windows.
func (s *Shell) Windows() bool { return s.term.Windows }

func newShell(opts Options, term Terminal) (*Shell, error) {
	s := &Shell{opts: opts, term: term, kinds: map[Kind]KindSpec{}, keysWith: map[Kind]*kit.Keymap{}, mouse: kit.NewMouseMap(nil, false, nil),
		send: func(tea.Msg) {}, now: time.Now, tick: tickAfter, ended: make(chan struct{})}
	s.clicks.Now = func() time.Time { return s.now() }
	if err := cmp.Or(s.register(), s.loadIcons()); err != nil {
		return nil, err
	}
	themes, err := kit.NewThemeSet(nil)
	if err != nil {
		return nil, err
	}
	s.themes = themes
	s.schema = uiprefs.Schema{Themes: themes.Names(), Areas: []string{string(s.start)}, DefaultArea: string(s.start), Pictures: true, RightClick: true}
	prefs, warnings := uiprefs.LoadWarnings(opts.Store.Appearance.Path(), s.schema)
	s.prefs = prefs
	if err := errors.Join(s.icons.Choose(prefs.IconChoice()), s.setTexts()); err != nil {
		return nil, err
	}
	if len(warnings) > 0 {
		s.Warn(warnings[0].Format(s.text))
	}
	// The command search checks every command, so a mistake in an area shows at the start.
	s.openCommands()
	if s.over == nil {
		return nil, errors.New(s.message.Text)
	}
	s.over = nil
	s.restyle()
	return s, nil
}

// register takes what the areas bring, the frame first.
func (s *Shell) register() error {
	areas := []Area{s.frameArea(), s.messagesArea(), s.updateArea(), {Texts: keyTexts()}, {Texts: pinTexts()}, {Texts: versionTexts()}, {Texts: shortcutTexts()}}
	for _, build := range s.opts.Areas {
		areas = append(areas, build(s))
	}
	s.texts = i18n.Catalogs[kit.TextID]{i18n.English: {}, i18n.German: {}}
	var table []kit.Action
	var errs []error
	for _, area := range areas {
		for _, k := range area.Kinds {
			errs = append(errs, s.addKind(k))
		}
		table = addKeys(table, area.Keys)
		s.hosts, s.repos = cmp.Or(s.hosts, area.Hosts), cmp.Or(s.repos, area.Repos)
		if area.Home != nil {
			s.home = area.Home
		}
		if area.Help != nil {
			s.help = append(s.help, area.Help)
		}
		if area.Mark != nil {
			s.areaMarks = append(s.areaMarks, area.Mark)
		}
		s.works = append(s.works, area.Work)
		if area.Entries != nil {
			s.entries = append(s.entries, area.Entries)
		}
		if area.Shortcuts != nil {
			s.shortcutSources = append(s.shortcutSources, area.Shortcuts)
		}
		if area.Start != nil {
			s.starts = append(s.starts, area.Start)
		}
		for lang, texts := range area.Texts {
			maps.Copy(s.texts[lang], texts)
		}
	}
	if s.start == "" {
		errs = append(errs, errors.New("no area brings a kind of tab"))
	}
	areas = append(areas, Area{Actions: s.navActions()}, Area{Actions: s.tabActions()})
	actions, err := newActionSet(areas)
	table = addKeys(actions.table(), table)
	// A form prompt reads the key to save, which areas bring only for their own kinds of tab.
	if i := slices.IndexFunc(table, func(a kit.Action) bool { return a.ID == kit.ActionSave }); i < 0 {
		table = append(table, Standard(kit.ActionSave, FormPage))
	} else if len(table[i].Pages) > 0 {
		table[i].Pages = append(table[i].Pages, FormPage)
	}
	keys, keyErr := kit.NewKeymap(table, s.term.Charset)
	s.actions, s.keys = actions, keys
	return errors.Join(append(errs, err, keyErr)...)
}

func (s *Shell) addKind(k KindSpec) error {
	_, dup := s.kinds[k.Kind]
	s.kinds[k.Kind] = k
	if k.Page != nil {
		s.pages = append(s.pages, k.Kind)
	}
	if s.start == "" {
		s.start = k.Kind
	}
	if dup || k.Kind == "" || k.Open == nil {
		return fmt.Errorf("kind %q is listed twice or lacks its name or function", k.Kind)
	}
	return nil
}

// setTexts builds what keeps texts for the language in force.
func (s *Shell) setTexts() error {
	text, err := kit.NewTranslator(uiprefs.Language(s.prefs.Language), s.texts, s.keys)
	if err != nil {
		return err
	}
	choice := ListKeys()
	choice.Search = ""
	docs, err := kit.NewDocTabs(kit.DocTabsKeys{Prev: ActTabPrev, Next: ActTabNext, MoveLeft: ActTabMoveLeft, MoveRight: ActTabMoveRight,
		Close: ActTabClose, Choose: ActTabList, CloseOutside: true, Choice: choice}, s.Keys(tabLine), text)
	if err != nil {
		return err
	}
	nav, err := kit.NewPathNav(kit.PathNavKeys{Up: ActUp, Down: ActDown, PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast,
		Left: ActLeft, Right: ActRight, Enter: ActEnter, Back: kit.ActionBack, CloseOutside: true}, s.keys, text)
	if err != nil {
		return err
	}
	if err := nav.CheckAreas(s.navigation().Areas); err != nil {
		return err
	}
	s.text, s.docs, s.nav = text, docs, nav
	s.shared.Store(&text)
	return nil
}

// Hosts knows the connections to remote hosts. It is nil where no area brings it.
func (s *Shell) Hosts() Hosts { return s.hosts }

// Text returns the texts of the language in force. Any goroutine may call it.
func (s *Shell) Text() kit.Translator { return *s.shared.Load() }

// Keys returns the keys that act in tabs of kind k.
func (s *Shell) Keys(k Kind) *kit.Keymap { return s.keys.Page(string(k)) }

// KeysWith is Keys with actions that have no key, always the same ones for a kind. Some parts of the kit insist on a key,
// so theirs is one no terminal sends.
func (s *Shell) KeysWith(k Kind, keyless ...kit.Action) (*kit.Keymap, error) {
	if keys := s.keysWith[k]; keys != nil {
		return keys, nil
	}
	table := s.keys.Actions()
	for i, a := range keyless {
		a.Level, a.DefaultKeys = kit.LevelGlobal, []string{"none-" + strconv.Itoa(i)}
		table = append(table, a)
	}
	keys, err := kit.NewKeymap(table, s.term.Charset)
	if err != nil {
		return nil, err
	}
	s.keysWith[k] = keys.Page(string(k))
	return s.keysWith[k], nil
}

func (s *Shell) pageKeys() *kit.Keymap { return s.Keys(s.activeKind()) }

// tabMsg is a message for one tab.
type tabMsg struct {
	tab Tab
	msg tea.Msg
}

// For makes the messages of cmd reach only t, also while another tab is active. They are dropped once t is
// closed. Commands of the program itself, such as Copy, stay unwrapped, and so does tea.Sequence.
func (s *Shell) For(t Tab, cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		switch msg := cmd().(type) {
		case nil:
			return nil
		case thenMsg:
			return msg
		case tabMsg:
			return msg // it is wrapped already
		case tea.BatchMsg:
			for i, one := range msg {
				msg[i] = s.For(t, one)
			}
			return msg
		default:
			return tabMsg{t, msg}
		}
	}
}

// thenMsg is work for the event loop.
type thenMsg func() tea.Cmd

// Background returns a command that runs work outside the event loop and then on it.
func (s *Shell) Background(work func(), then func() tea.Cmd) tea.Cmd {
	return func() tea.Msg {
		work()
		return thenMsg(then)
	}
}

// HandOver returns cmd, which comes from exteditor.Edit, and runs then with its result on the event loop. The terminal
// has only one program at a time, so there is never a second one.
func (s *Shell) HandOver(cmd tea.Cmd, then func(result tea.Msg) tea.Cmd) tea.Cmd {
	s.handed = then
	return cmd
}

// Ended closes with the interface. Work that goes on beside the event loop ends with it.
func (s *Shell) Ended() <-chan struct{} { return s.ended }

// Post runs f on the event loop. Background work calls it, never the event loop itself.
func (s *Shell) Post(f func() tea.Cmd) { s.send(thenMsg(f)) }

// toTab hands msg to the active tab.
func (s *Shell) toTab(msg tea.Msg) tea.Cmd {
	if t := s.Active(); t != nil {
		return t.Update(msg)
	}
	return nil
}

// Tell hands msg to every tab and to the page.
func (s *Shell) Tell(msg tea.Msg) tea.Cmd {
	if c, ok := msg.(FoldersChanged); ok {
		s.staleBranches(c.On)
	}
	var cmds []tea.Cmd
	for _, t := range s.open() {
		cmds = append(cmds, t.Update(msg))
	}
	return tea.Batch(cmds...)
}

// Preferences are the settings of the interface in force on this device.
func (s *Shell) Preferences() uiprefs.Prefs { return s.prefs }

// PreferenceFields makes the preferences fields of a form.
func (s *Shell) PreferenceFields(section kit.SectionID) uiprefs.Settings {
	return uiprefs.Settings{Schema: s.schema, Section: section}
}

// SetPreferences puts p into force and keeps what it changes. It stays in force for this run even where it cannot be
// kept; then the error says why.
func (s *Shell) SetPreferences(p uiprefs.Prefs) (tea.Cmd, error) {
	before := s.prefs
	s.prefs = p
	var cmds []tea.Cmd
	if p.Language != before.Language {
		if err := s.setTexts(); err != nil {
			s.prefs = before
			return nil, err
		}
		cmds = append(cmds, s.Tell(LanguageChanged{}))
	}
	if p.Theme != before.Theme {
		s.restyle()
		cmds = append(cmds, s.askColors())
	}
	err := s.icons.Choose(p.IconChoice())
	return tea.Batch(cmds...), errors.Join(err, s.opts.Store.Appearance.Update(func(kept *store.Appearance) error {
		setChanged(&kept.Theme, before.Theme, p.Theme)
		setChanged(&kept.Language, before.Language, p.Language)
		setChanged(&kept.Icons, before.Icons, p.Icons)
		setChanged(&kept.Footer, before.FooterRows, p.FooterRows)
		if p.Pictures != before.Pictures {
			kept.Pictures = &p.Pictures
		}
		if p.MouseEnabled != before.MouseEnabled {
			kept.Mouse = &p.MouseEnabled
		}
		if p.RightClick != before.RightClick {
			kept.RightClick = &p.RightClick
		}
		return nil
	}))
}

func setChanged[T comparable](kept *T, before, now T) {
	if now != before {
		*kept = now
	}
}

// stepTheme takes the next theme and keeps it.
func (s *Shell) stepTheme() tea.Cmd {
	p := s.prefs
	p.Theme = s.themes.Step(p.Theme, 1)
	s.Notify(kit.MessageStatus, s.text.Lookup(textThemeNow, p.Theme))
	return s.change(p)
}

// switchLanguage changes between English and German and keeps the choice.
func (s *Shell) switchLanguage() tea.Cmd {
	p := s.prefs
	if uiprefs.Language(p.Language) == i18n.German {
		p.Language = uiprefs.LanguageEnglish
	} else {
		p.Language = uiprefs.LanguageGerman
	}
	return s.change(p)
}

func (s *Shell) change(p uiprefs.Prefs) tea.Cmd {
	cmd, err := s.SetPreferences(p)
	if err != nil {
		s.Notify(kit.MessageError, err.Error())
	}
	return cmd
}

func (s *Shell) restyle() {
	var colors *kit.TerminalColors
	if s.fg != "" && s.bg != "" {
		colors = &kit.TerminalColors{Foreground: s.fg, Background: s.bg}
	}
	s.styles, _ = s.themes.Resolve(s.prefs.Theme, s.term.Profile, s.term.Charset, colors)
}

// askColors asks the terminal for its colours where the theme needs them.
func (s *Shell) askColors() tea.Cmd {
	if !s.themes.AsksTerminalColors(s.prefs.Theme, s.term.Profile) {
		return nil
	}
	return tea.Batch(tea.RequestForegroundColor, tea.RequestBackgroundColor)
}
