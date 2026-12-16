// Package vault is the page of the vault, and what other areas open it with.
package vault

import (
	"context"
	"embed"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/sshkeys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "vault"

//go:embed help
var helpFiles embed.FS

// The actions of the vault, beside kit.ActionLock and kit.ActionDelete.
const (
	ActOpen       kit.ActionID = "vault"
	ActCreate     kit.ActionID = "vault.create"
	ActPassphrase kit.ActionID = "vault.passphrase"
	ActRecovery   kit.ActionID = "vault.recovery"
)

// Door opens and locks the vault for the whole interface. An area that needs the vault open calls Need.
type Door struct {
	vault *vault.Vault
	keys  *sshkeys.Keys
	// files reach this device.
	files fsys.FS
	shell *tui.Shell
	// page is the open tab, nil for none.
	page *page
	// turn lets one caller of Need ask at a time.
	turn chan struct{}
}

// New returns the Door for v, with the index of its SSH keys and the way to the files of this device. Its Area belongs
// to one interface.
func New(v *vault.Vault, index *store.File[store.Keys], files fsys.FS) *Door {
	d := &Door{vault: v, files: files, turn: make(chan struct{}, 1)}
	d.keys = sshkeys.New(v, index, d.Need)
	return d
}

// Keys are the SSH keys in the vault, for the logins of ssh.
func (d *Door) Keys() *sshkeys.Keys { return d.keys }

// Area is the area of the vault.
func (d *Door) Area(s *tui.Shell) tui.Area {
	d.shell = s
	d.vault.Watch(func() { s.Post(d.changed) })
	return tui.Area{
		Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: "■", Single: true, Open: func(tui.Target) (tui.Tab, tea.Cmd) {
			d.page = newPage(d)
			return d.page, d.page.load()
		}}},
		Actions: append(d.actions(), d.keyActions()...),
		Mark:    d.mark,
		Texts:   texts(),
		Help:    tui.HelpPages(helpFiles),
	}
}

func (d *Door) actions() []tui.Action {
	s := d.shell
	here := func(id kit.ActionID, key, command string, help, explain kit.TextID, ready func() kit.TextID, run func() tea.Cmd) tui.Action {
		return tui.Action{
			Action:  kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo, Priority: 4, Button: 9,
			Ready: func(tui.Tab) kit.TextID { return ready() }, Run: func(tui.Tab) tea.Cmd { return run() },
		}
	}
	create := here(ActCreate, "", "create vault", textCreate, textExplainCreate, d.needsNone, d.create)
	create.DefaultKeys, create.Button = nil, 0
	lock := tui.Standard(kit.ActionLock)
	lock.Help, lock.Explain = textLock, textExplainLock
	remove := tui.Standard(kit.ActionDelete, Kind)
	remove.Explain = textExplainDelete
	return []tui.Action{
		{Action: kit.Action{ID: ActOpen, Level: kit.LevelLetter, DefaultKeys: []string{"V"}, Help: textName, Explain: textExplainOpen},
			Command: "vault", Does: kit.CommandGo, Priority: 4,
			Run: func(tui.Tab) tea.Cmd { return s.Open(tui.Target{Kind: Kind}, tui.InNewTab) }},
		{Action: lock, Command: "lock or unlock vault", Does: kit.CommandDo, Priority: 2,
			Ready: func(tui.Tab) kit.TextID { return d.needsVault() }, Run: func(tui.Tab) tea.Cmd { return d.toggle() }},
		create,
		here(ActPassphrase, "p", "change vault passphrase", textPassphrase, textExplainPassphrase, d.needsVault, d.changePassphrase),
		here(ActRecovery, "g", "new vault recovery key", textRecovery, textExplainRecovery, d.needsOpen, d.newRecoveryKey),
		{Action: remove, Command: "delete vault entry", Does: kit.CommandDo, Priority: 3, Button: 8,
			Ready: func(t tui.Tab) kit.TextID { return t.(*page).needsEntry() }, Run: func(t tui.Tab) tea.Cmd { return t.(*page).remove() }},
	}
}

func (d *Door) needsVault() kit.TextID {
	if d.vault.State() == vault.Absent {
		return textNoVault
	}
	return ""
}

func (d *Door) needsNone() kit.TextID {
	if d.vault.State() != vault.Absent {
		return textHasVault
	}
	return ""
}

func (d *Door) needsOpen() kit.TextID {
	if d.vault.State() == vault.Locked {
		return textIsLocked
	}
	return d.needsVault()
}

func (d *Door) open() bool { return d.vault.State() == vault.Open }

// mark shows the state of the vault to whoever has one.
func (d *Door) mark() (kit.StatusMark, bool) {
	m := kit.StatusMark{Action: kit.ActionLock}
	switch d.vault.State() {
	case vault.Open:
		m.Kind, m.Text = kit.StatusWarn, d.lookup(textMarkOpen)
	case vault.Locked:
		m.Text = d.lookup(textMarkLocked)
	default:
		return m, false
	}
	return m, true
}

func (d *Door) lookup(id kit.TextID, args ...any) string { return d.shell.Text().Lookup(id, args...) }

// changed follows a change of the vault. It drops what the page shows once the vault is locked.
func (d *Door) changed() tea.Cmd {
	if d.page == nil {
		return nil
	}
	return d.page.load()
}

// work runs f in the background, since the passphrase takes a moment to check, and then on the event loop.
func (d *Door) work(f func() error, then func(error) tea.Cmd) tea.Cmd {
	d.shell.Notify(kit.MessageStatus, d.lookup(textWorking))
	var err error
	return d.shell.Background(func() { err = f() }, func() tea.Cmd { return then(err) })
}

// result says how a piece of work ended.
func (d *Door) result(err error, done kit.TextID) tea.Cmd {
	if err != nil {
		d.shell.Notify(kit.MessageError, d.lookup(textFailed, err.Error()))
	} else {
		d.shell.Notify(kit.MessageResult, d.lookup(done))
	}
	return nil
}

// secret is the prompt for a hidden text. A problem with the text before stands in front of the question.
func (d *Door) secret(problem, question kit.TextID) tui.Prompt {
	p := tui.Prompt{Title: textName, Question: d.lookup(question), Secret: true}
	if problem != "" {
		p.Question = d.lookup(problem) + " " + p.Question
	}
	return p
}

func (d *Door) toggle() tea.Cmd {
	if d.vault.State() == vault.Open {
		return d.work(func() error { d.vault.Lock(); return nil }, func(error) tea.Cmd { return d.result(nil, textLocked) })
	}
	return d.unlock("")
}

func (d *Door) unlock(problem kit.TextID) tea.Cmd {
	return d.shell.AskText(d.secret(problem, textAskSecret), func(secret string) tea.Cmd {
		return d.work(func() error { return d.vault.Unlock(secret) }, func(err error) tea.Cmd {
			if errors.Is(err, vault.ErrWrong) {
				return d.unlock(textWrong)
			}
			return d.result(err, textOpened)
		})
	})
}

// Need returns once the vault is open and asks the person for that where it is locked. Without a vault it returns
// vault.ErrAbsent and asks nothing, and for a no tui.ErrDeclined. Background work calls it, never the event loop.
func (d *Door) Need(ctx context.Context) error {
	select {
	case d.turn <- struct{}{}:
		defer func() { <-d.turn }()
	case <-ctx.Done():
		return context.Cause(ctx)
	}
	var problem kit.TextID
	for {
		status, err := d.vault.Status()
		if err != nil {
			return err
		}
		switch status.State {
		case vault.Open:
			return nil
		case vault.Absent:
			return vault.ErrAbsent
		}
		secret, err := d.shell.Ask(ctx, d.secret(problem, textAskSecret))
		if err != nil {
			return err
		}
		if err = d.vault.Unlock(secret); !errors.Is(err, vault.ErrWrong) {
			return err
		}
		problem = textWrong
	}
}

// newPassphrase asks for a passphrase twice.
func (d *Door) newPassphrase(problem kit.TextID, then func(string) tea.Cmd) tea.Cmd {
	return d.shell.AskText(d.secret(problem, textAskNew), func(first string) tea.Cmd {
		if first == "" {
			return d.newPassphrase(textEmpty, then)
		}
		return d.shell.AskText(d.secret("", textAskAgain), func(again string) tea.Cmd {
			if again != first {
				return d.newPassphrase(textDiffers, then)
			}
			return then(first)
		})
	})
}

func (d *Door) create() tea.Cmd {
	return d.newPassphrase("", func(passphrase string) tea.Cmd {
		return d.recoveryKey(textCreated, func() (string, error) { return d.vault.Create(passphrase) })
	})
}

func (d *Door) newRecoveryKey() tea.Cmd {
	return d.shell.Confirm(tui.Prompt{Title: textName, Question: d.lookup(textRenew), Consequence: d.lookup(textRenewThen)}, func() tea.Cmd {
		return d.recoveryKey(textRenewed, d.vault.NewRecoveryKey)
	})
}

// recoveryKey shows the key make returns, once.
func (d *Door) recoveryKey(done kit.TextID, make func() (string, error)) tea.Cmd {
	var key string
	return d.work(func() (err error) { key, err = make(); return err }, func(err error) tea.Cmd {
		if err == nil {
			d.shell.Confirm(tui.Prompt{Title: textRecoveryKey, Question: d.lookup(textKeyOnce), Consequence: d.lookup(textKeyUse),
				Notice: true, Details: []string{grouped(key)}, While: d.open}, nil)
		}
		return d.result(err, done)
	})
}

// grouped puts spaces into a recovery key, which do not count when it is typed, so that it is easier to write down.
func grouped(key string) string {
	var b strings.Builder
	for i, r := range key {
		if i > 0 && i%8 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (d *Door) changePassphrase() tea.Cmd {
	return d.newPassphrase("", func(passphrase string) tea.Cmd { return d.replacePassphrase("", passphrase) })
}

func (d *Door) replacePassphrase(problem kit.TextID, passphrase string) tea.Cmd {
	return d.shell.AskText(d.secret(problem, textAskOld), func(secret string) tea.Cmd {
		return d.work(func() error { return d.vault.SetPassphrase(secret, passphrase) }, func(err error) tea.Cmd {
			if errors.Is(err, vault.ErrWrong) {
				return d.replacePassphrase(textWrong, passphrase)
			}
			return d.result(err, textPassphraseSet)
		})
	})
}
