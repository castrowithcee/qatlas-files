package vault

import (
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// page is the open page.
type page struct {
	door   *Door
	status vault.Status
	// entries and list hold nothing unless the vault is open.
	entries []vault.Entry
	list    *kit.List
	// keys tells more of the SSH keys among them, by ID.
	keys map[string]store.Key
	// accounts tells more of the tokens among them, by ID.
	accounts map[string]store.Account
	// failed is why the vault cannot be read, and broken why there is no list, which is a mistake in this package.
	failed, broken error
}

func newPage(d *Door) *page {
	p := &page{door: d, status: vault.Status{State: d.vault.State(), RecoveryKey: true}}
	p.build()
	return p
}

func (p *page) build() {
	p.list, p.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnName}, {Title: textColumnHosts, Dimmed: true}, {Title: textColumnChanged, Dimmed: true, Optional: true}},
		Keys:    tui.ListKeys(), Menu: true, Empty: textNoEntries,
	}, p.door.shell.Keys(Kind), p.door.shell.Text())
	if p.broken != nil {
		return
	}
	var groups []kit.ListGroup
	for _, k := range vault.Kinds {
		groups = append(groups, kit.ListGroup{Key: string(k), Title: p.door.lookup(kindNames[k])})
	}
	p.list.SetGrouped(true)
	p.broken = p.list.SetGroups(groups)
}

// follow drops the entries as soon as the vault is not open.
func (p *page) follow() {
	if state := p.door.vault.State(); state != vault.Open {
		p.status.State = state
		p.show(nil)
	}
}

// load reads the vault in the background. What it shows until then stays, except for a locked vault.
func (p *page) load() tea.Cmd {
	p.follow()
	var status vault.Status
	var entries []vault.Entry
	var keys []store.Key
	var known []store.Account
	var err error
	return p.door.shell.Background(func() {
		if status, err = p.door.vault.Status(); err == nil && status.State == vault.Open {
			if entries, err = p.door.vault.List(); err == nil {
				var failed error
				keys, err = p.door.keys.List()
				known, failed = p.door.accounts.List()
				err = errors.Join(err, failed)
			}
		}
	}, func() tea.Cmd {
		if errors.Is(err, vault.ErrLocked) {
			err = nil // locked between the two calls
		}
		p.status, p.failed, p.keys = status, err, map[string]store.Key{}
		p.accounts = map[string]store.Account{}
		for _, k := range keys {
			p.keys[k.ID] = k
		}
		for _, a := range known {
			p.accounts[a.ID] = a
		}
		p.show(entries)
		// The vault may have been locked meanwhile.
		p.follow()
		return nil
	})
}

func (p *page) show(entries []vault.Entry) {
	p.entries = entries
	if p.list == nil {
		return
	}
	items := make([]kit.ListItem, len(entries))
	for i, e := range entries {
		items[i] = kit.ListItem{ID: kit.ItemID(e.ID), Group: string(e.Kind), Cells: []string{e.Name, p.placeOf(e), e.Changed.Local().Format(time.DateTime)}}
	}
	if err := p.list.SetItems(items); err != nil {
		p.broken = err
	}
}

// marked is the entry under the mark.
func (p *page) marked() (vault.Entry, bool) {
	if p.list == nil {
		return vault.Entry{}, false
	}
	id, ok := p.list.Selected()
	for _, e := range p.entries {
		if ok && kit.ItemID(e.ID) == id {
			return e, true
		}
	}
	return vault.Entry{}, false
}

func (p *page) needsEntry() kit.TextID {
	if reason := p.door.needsOpen(); reason != "" {
		return reason
	}
	if _, ok := p.marked(); !ok {
		return textNoEntry
	}
	return ""
}

func (p *page) remove() tea.Cmd {
	e, _ := p.marked()
	d := p.door
	return d.shell.Confirm(tui.Prompt{
		Screen: "vault/delete", Title: textName, Question: d.lookup(textDelete, e.Name), Consequence: d.lookup(textDeleteThen), Yes: kit.TextKeyDelete, Danger: true, While: d.Open,
	}, func() tea.Cmd {
		remove := d.keys.Delete
		if e.Kind == vault.GitToken {
			remove = d.accounts.Delete
		}
		return d.work(func() error { return remove(e.ID) }, func(err error) tea.Cmd { return d.result(err, textDeleted, nil) })
	})
}

func (p *page) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: Kind}, Title: p.door.lookup(textName)}
}

// text is what stands on the page instead of entries, and above them.
func (p *page) text() []string {
	d := p.door
	if p.failed != nil {
		return []string{d.lookup(textFailed, p.failed.Error()), d.lookup(textBrokenThen)}
	}
	if p.broken != nil {
		return []string{p.broken.Error()}
	}
	switch p.status.State {
	case vault.Absent:
		return []string{d.lookup(textAbout), d.whoOpens(), d.lookup(textAboutCreate)}
	case vault.Locked:
		out := []string{d.lookup(textPageLocked), d.lookup(textForgotten)}
		if p.status.Waiting > 0 {
			out = append(out, d.lookup(textWaiting, p.status.Waiting))
		}
		return out
	}
	if !p.status.RecoveryKey {
		return []string{d.lookup(textNoRecoveryKey)}
	}
	return nil
}

func (p *page) Draw(r tui.Room) (string, []kit.Target) {
	p.follow()
	var lines []string
	for _, one := range p.text() {
		lines = append(lines, "")
		lines = append(lines, kit.Wrap(kit.Escape(one), r.Width)...)
	}
	if !p.listed() {
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), nil
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	view, targets := p.list.View(r.Styles, r.Width, max(r.Height-len(lines), 1))
	return strings.Join(append(lines, view), "\n"), kit.OffsetTargets(targets, 0, len(lines))
}

// listed says whether the page shows the entries.
func (p *page) listed() bool {
	return p.failed == nil && p.broken == nil && p.status.State == vault.Open
}

func (p *page) Update(msg tea.Msg) tea.Cmd {
	if _, ok := msg.(tui.LanguageChanged); ok {
		p.build()
		p.show(p.entries)
		return nil
	}
	if !p.listed() {
		return nil
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		p.list.Update(msg)
	case tea.PasteMsg:
		p.list.Paste(msg.Content)
	case kit.ActionID:
		p.list.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			p.list.Wheel(msg.WheelSteps)
		} else {
			p.list.Click(msg)
		}
	}
	return nil
}

// PointAt implements tui.EntryPointer. Nothing in the vault opens.
func (p *page) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	if !p.listed() {
		return tui.Pointed{}, false
	}
	at, ok := tui.PointInList(p.list, r, func(id kit.ItemID) string { return string(id) })
	at.NoEnter = true
	return at, ok
}

func (p *page) Input() kit.InputFocus {
	if !p.listed() {
		return kit.InputNavigation
	}
	return p.list.Input()
}

func (p *page) Hints() []kit.Hint {
	var out []kit.Hint
	if p.door.needsVault() == "" {
		out = append(out, kit.Hint{Action: kit.ActionLock, Label: textLock, Priority: 1})
	}
	if p.listed() {
		out = append(out, p.list.Hints()...)
	}
	return out
}

func (p *page) Close() { p.door.page = nil }

// Back implements tui.Backer.
func (p *page) Back() bool {
	if !p.listed() {
		return false
	}
	_, done := p.list.Act(kit.ActionBack)
	return done
}
