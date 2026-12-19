// Package settings is the page that shows and changes every setting of qfiles.
package settings

import (
	"embed"
	"errors"
	"reflect"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the page of the settings.
const Kind tui.Kind = "settings"

//go:embed help
var helpFiles embed.FS

// Area returns the area for the files of s.
// windows says that this device has the rights of an administrator in place of sudo.
func Area(files *store.Store, windows bool) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		save := tui.Standard(kit.ActionSave, Kind)
		save.Explain = textExplainSave
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Settings, Page: &tui.Page{Key: "s", Command: "settings", Explain: textExplainOpen}, Open: func(tui.Target) (tui.Tab, tea.Cmd) {
				p := &page{shell: s, files: files, windows: windows}
				p.load()
				return p, nil
			}}},
			Actions: []tui.Action{
				{Action: save, Command: "save settings", Does: kit.CommandDo, Priority: 1,
					Ready: func(t tui.Tab) kit.TextID {
						if !t.Info().Changed {
							return textNothing
						}
						return ""
					},
					Run: func(t tui.Tab) tea.Cmd { return t.(*page).save() }},
			},
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
			Start: func() tea.Cmd { return report(s, files) },
		}
	}
}

// report says at the start which file qfiles cannot use.
func report(s *tui.Shell, files *store.Store) tea.Cmd {
	if found := files.Check(); len(found) > 0 {
		s.Notify(kit.MessageWarning, s.Text().Lookup(textBroken, found[0].Error()))
	}
	return nil
}

// state is everything the page shows.
type state struct {
	config store.Config
	look   uiprefs.Prefs
}

// page is the open page.
type page struct {
	shell *tui.Shell
	files *store.Store
	// windows is that of Area.
	windows bool
	form    *kit.Form
	// shown is what the form opened with, and seen the revision of config.yaml it came from.
	shown state
	seen  store.Revision
	// look are the fields of this device as the form opened with them.
	look []kit.FormField
	// broken is why the form cannot be built, which is a mistake in this package.
	broken error
}

func (p *page) read() (state, store.Revision, error) {
	config, rev, err := p.files.Config.Load()
	return state{config, p.shell.Preferences()}, rev, err
}

// load fills the form with what the files hold now.
func (p *page) load() {
	var err error
	var focus kit.FieldID
	if p.form != nil {
		focus = p.form.Focused()
	}
	p.shown, p.seen, err = p.read()
	p.build()
	if p.form != nil {
		p.form.Focus(focus)
	}
	if err != nil {
		p.problem("", err.Error(), textFixFile)
	}
}

func (p *page) build() {
	spec, err := p.spec()
	if err != nil {
		p.form, p.broken = nil, err
		return
	}
	p.form, p.broken = kit.NewForm(spec, p.shell.Keys(Kind), p.shell.Text())
}

// follow takes a change made outside, such as by hand or with another key, while nothing is typed here.
func (p *page) follow() {
	if p.form == nil || p.form.Changed() || p.form.Open() {
		return
	}
	if now, rev, err := p.read(); rev != p.seen || err == nil && !reflect.DeepEqual(now, p.shown) {
		p.load()
	}
}

func (p *page) save() tea.Cmd {
	next, ok := p.entered()
	if !ok {
		return nil
	}
	if !reflect.DeepEqual(next.config, p.shown.config) {
		err := p.files.Config.UpdateFrom(p.seen, func(c *store.Config) error { *c = next.config; return nil })
		if errors.Is(err, store.ErrChanged) {
			return p.askReload()
		}
		if err != nil {
			p.problem("", err.Error(), textFixFile)
			return nil
		}
		p.shown.config = next.config
		_, p.seen, _ = p.files.Config.Load()
	}
	cmd, err := p.shell.SetPreferences(next.look)
	p.load()
	if err != nil {
		p.problem("", err.Error(), textFixFile)
		return cmd
	}
	p.shell.Notify(kit.MessageResult, p.shell.Text().Lookup(textSaved))
	return cmd
}

// askReload is the answer to a file that changed while someone typed here: it never wins silently.
func (p *page) askReload() tea.Cmd {
	text := p.shell.Text()
	return p.shell.Confirm(tui.Prompt{
		Screen: "settings/changed", Title: textConflictTitle, Question: text.Lookup(textConflict, p.files.Config.Path()),
		Consequence: text.Lookup(textConflictThen), Yes: textReload, Danger: true,
	}, func() tea.Cmd { p.load(); return nil })
}

func (p *page) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: Kind}, Title: p.shell.Text().Lookup(textName), Changed: p.form != nil && p.form.Changed()}
}

func (p *page) Draw(r tui.Room) (string, []kit.Target) {
	if p.form != nil && !p.form.Changed() && !reflect.DeepEqual(p.shown.look, p.shell.Preferences()) {
		p.load()
	}
	if p.form == nil {
		return kit.Escape(p.broken.Error()), nil
	}
	return p.form.View(r.Styles, r.Width, r.Height)
}

func (p *page) Update(msg tea.Msg) tea.Cmd {
	if _, ok := msg.(tui.LanguageChanged); ok {
		p.translate()
		return nil
	}
	if p.form == nil {
		return nil
	}
	p.follow()
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		p.form.Update(msg)
	case tea.PasteMsg:
		p.form.Paste(msg.Content)
	case kit.ActionID:
		p.form.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			p.form.Wheel(msg.WheelSteps)
		} else {
			p.form.Click(msg)
		}
	}
	return nil
}

// translate builds the form again and keeps what was typed.
func (p *page) translate() {
	old := p.form
	p.build()
	if old == nil || p.form == nil {
		return
	}
	if old.Changed() {
		for id, value := range old.Values() {
			if err := p.form.SetValue(id, value); err != nil {
				p.shell.Notify(kit.MessageError, err.Error())
			}
		}
	}
	p.form.Focus(old.Focused())
}

func (p *page) Input() kit.InputFocus {
	if p.form == nil {
		return kit.InputNavigation
	}
	return p.form.Input()
}

func (p *page) Hints() []kit.Hint {
	if p.form == nil {
		return nil
	}
	var out []kit.Hint
	for _, h := range p.form.Hints() {
		// The frame names the action to save itself.
		if h.Action != kit.ActionSave && h.Action != kit.ActionBack {
			h.Kind = kit.HintNavigation
			out = append(out, h)
		}
	}
	return out
}

func (p *page) Close() {}

// Back implements tui.Backer.
func (p *page) Back() bool {
	if p.form == nil || !p.form.Open() {
		return false
	}
	p.form.Act(kit.ActionBack)
	return true
}
