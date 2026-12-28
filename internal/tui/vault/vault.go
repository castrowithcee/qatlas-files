// Package vault is the page of the vault, and what other areas open it with.
package vault

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/sshkeys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// Kind is the page of the vault.
const Kind tui.Kind = "vault"

//go:embed help
var helpFiles embed.FS

// The actions of the vault, beside kit.ActionLock and kit.ActionDelete.
const (
	ActCreate     kit.ActionID = "vault.create"
	ActPassphrase kit.ActionID = "vault.passphrase"
	ActRecovery   kit.ActionID = "vault.recovery"
)

// Door opens and locks the vault for the whole interface. An area that needs the vault open calls Need.
type Door struct {
	vault *vault.Vault
	// secrets is the part of vault that takes secrets, and addKey that of keys.
	secrets  secretTaker
	addKey   func(name string, hosts []string, text, passphrase []byte) (store.Key, error)
	keys     *sshkeys.Keys
	accounts *accounts.Accounts
	// files reach this device.
	files fsys.FS
	shell *tui.Shell
	// page is the open page, nil for none.
	page *page
	// turn lets one caller of Need ask at a time.
	turn chan struct{}
}

// secretTaker takes typed secrets and keeps no copy of them.
type secretTaker interface {
	Create(passphrase []byte) (recoveryKey string, err error)
	Unlock(secret []byte) error
	SetPassphrase(secret, passphrase []byte) error
}

// New returns the Door for v, with the index of its SSH keys, the accounts and the way to the files of this device. Its
// Area belongs to one interface.
func New(v *vault.Vault, index *store.File[store.Keys], git *accounts.Accounts, files fsys.FS) *Door {
	d := &Door{vault: v, secrets: v, accounts: git, files: files, turn: make(chan struct{}, 1)}
	d.keys = sshkeys.New(v, index, d.Need)
	d.addKey = d.keys.Import
	return d
}

// Keys are the SSH keys in the vault, for the logins of ssh.
func (d *Door) Keys() *sshkeys.Keys { return d.keys }

// Area is the area of the vault.
func (d *Door) Area(s *tui.Shell) tui.Area {
	d.shell = s
	d.vault.Watch(func() { s.Post(d.changed) })
	return tui.Area{
		Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Vault, Page: &tui.Page{Key: "v", Command: "vault", Explain: textExplainOpen}, Open: func(tui.Target) (tui.Tab, tea.Cmd) {
			d.page = newPage(d)
			return d.page, d.page.load()
		}}},
		Actions: slices.Concat(d.actions(), d.keyActions(), d.accountActions()),
		Texts:   texts(),
		Help:    tui.HelpPages(helpFiles),
	}
}

func (d *Door) actions() []tui.Action {
	here := func(id kit.ActionID, key, command string, help, explain kit.TextID, ready func() kit.TextID, run func() tea.Cmd) tui.Action {
		return tui.Action{
			Action:  kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo, Priority: 5,
			Ready: func(tui.Tab) kit.TextID { return ready() }, Run: func(tui.Tab) tea.Cmd { return run() },
		}
	}
	create := here(ActCreate, "", "create vault", textCreate, textExplainCreate, d.needsNone, func() tea.Cmd { return d.create(nil) })
	create.DefaultKeys = nil
	lock := tui.Standard(kit.ActionLock)
	lock.Help, lock.Explain = textLock, textExplainLock
	remove := tui.Standard(kit.ActionDelete, Kind)
	remove.Explain = textExplainDelete
	return []tui.Action{
		{Action: lock, Command: "lock or unlock vault", Does: kit.CommandDo, Priority: 10,
			Ready: func(tui.Tab) kit.TextID { return d.needsVault() }, Run: func(tui.Tab) tea.Cmd { return d.toggle() }},
		create,
		here(ActPassphrase, "p", "change vault passphrase", textPassphrase, textExplainPassphrase, d.needsVault, d.changePassphrase),
		here(ActRecovery, "g", "new vault recovery key", textRecovery, textExplainRecovery, d.needsOpen, d.newRecoveryKey),
		{Action: remove, Command: "delete vault entry", Does: kit.CommandDo, Priority: 1, OnEntry: tui.OneEntry,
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

func (d *Door) Open() bool { return d.vault.State() == vault.Open }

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

// result says how a piece of work ended. After a good end it runs then, where that is not nil.
func (d *Door) result(err error, done kit.TextID, then func() tea.Cmd) tea.Cmd {
	if err != nil {
		d.shell.Notify(kit.MessageError, d.lookup(textFailed, err.Error()))
		return nil
	}
	d.shell.Notify(kit.MessageResult, d.lookup(done))
	if then == nil {
		return nil
	}
	return then()
}

// secret is the prompt for a hidden text. A problem with the text before stands in front of the question.
func (d *Door) secret(screen string, problem, question kit.TextID) tui.Prompt {
	p := tui.Prompt{Screen: screen, Title: textName, Question: d.lookup(question), Secret: true}
	if problem != "" {
		p.Question = d.lookup(problem) + " " + p.Question
	}
	return p
}

func (d *Door) toggle() tea.Cmd {
	if d.vault.State() == vault.Open {
		return d.work(func() error { d.vault.Lock(); return nil }, func(error) tea.Cmd { return d.result(nil, textLocked, nil) })
	}
	return d.unlock("", nil)
}

func (d *Door) whoOpens() string {
	return d.lookup(tui.RightsText(d.files.Can(fsys.WindowsNames), textAboutOpen))
}

// Opened runs then with the open vault. Before that it offers to create the vault or asks for its passphrase.
func (d *Door) Opened(then func() tea.Cmd) tea.Cmd {
	switch d.vault.State() {
	case vault.Absent:
		return d.shell.Confirm(tui.Prompt{Screen: "vault/need", Title: textName, Question: d.lookup(textNeed), Consequence: d.whoOpens(), Yes: textCreate},
			func() tea.Cmd { return d.create(then) })
	case vault.Locked:
		return d.unlock("", then)
	}
	return then()
}

// unlock asks for the passphrase. then, where not nil, runs with the open vault.
func (d *Door) unlock(problem kit.TextID, then func() tea.Cmd) tea.Cmd {
	return d.shell.TakeSecret(d.secret("vault/unlock", problem, textAskSecret), func(secret []byte, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		return d.work(func() error { return d.unlockWith(secret) }, func(err error) tea.Cmd {
			if errors.Is(err, vault.ErrWrong) {
				return d.unlock(textWrong, then)
			}
			return d.result(err, textOpened, then)
		})
	})
}

// unlockWith opens the vault and overwrites secret.
func (d *Door) unlockWith(secret []byte) error {
	defer clear(secret)
	return d.secrets.Unlock(secret)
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
		secret, err := d.shell.AskSecret(ctx, d.secret("vault/unlock", problem, textAskSecret))
		if err != nil {
			return err
		}
		if err = d.unlockWith(secret); !errors.Is(err, vault.ErrWrong) {
			return err
		}
		problem = textWrong
	}
}

// newPassphrase asks for a passphrase twice. It belongs to then, which overwrites it after use.
func (d *Door) newPassphrase(problem kit.TextID, then func([]byte) tea.Cmd) tea.Cmd {
	return d.shell.TakeSecret(d.secret("vault/passphrase", problem, textAskNew), func(first []byte, ok bool) tea.Cmd {
		if !ok {
			return nil
		}
		if len(first) == 0 {
			return d.newPassphrase(textEmpty, then)
		}
		return d.shell.TakeSecret(d.secret("vault/again", "", textAskAgain), func(again []byte, ok bool) tea.Cmd {
			same := repeated(first, again)
			switch {
			case !ok:
				return nil
			case !same:
				return d.newPassphrase(textDiffers, then)
			}
			return then(first)
		})
	})
}

// repeated reports whether again is first. It overwrites again, and first as well where they differ.
func repeated(first, again []byte) bool {
	defer clear(again)
	if bytes.Equal(first, again) {
		return true
	}
	clear(first)
	return false
}

// create asks for a passphrase and makes the vault. then, where not nil, runs with the open vault.
func (d *Door) create(then func() tea.Cmd) tea.Cmd {
	return d.newPassphrase("", func(passphrase []byte) tea.Cmd {
		return d.recoveryKey(textCreated, func() (string, error) {
			defer clear(passphrase)
			return d.secrets.Create(passphrase)
		}, then)
	})
}

func (d *Door) newRecoveryKey() tea.Cmd {
	return d.shell.Confirm(tui.Prompt{Screen: "vault/renew", Title: textName, Question: d.lookup(textRenew), Consequence: d.lookup(textRenewThen)}, func() tea.Cmd {
		return d.recoveryKey(textRenewed, d.vault.NewRecoveryKey, nil)
	})
}

// recoveryKey shows the key make returns, once.
func (d *Door) recoveryKey(done kit.TextID, make func() (string, error), then func() tea.Cmd) tea.Cmd {
	var key string
	return d.work(func() (err error) { key, err = make(); return err }, func(err error) tea.Cmd {
		if err == nil {
			d.shell.Confirm(tui.Prompt{Screen: "vault/recovery", Title: textRecoveryKey, Question: d.lookup(textKeyOnce), Consequence: d.lookup(textKeyUse),
				Notice: true, Details: []string{grouped(key)}, While: d.Open}, nil)
		}
		return d.result(err, done, then)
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
	return d.newPassphrase("", func(passphrase []byte) tea.Cmd { return d.replacePassphrase("", passphrase) })
}

// replacePassphrase asks for the old passphrase and overwrites the new one once it is set or given up.
func (d *Door) replacePassphrase(problem kit.TextID, passphrase []byte) tea.Cmd {
	return d.shell.TakeSecret(d.secret("vault/current", problem, textAskOld), func(secret []byte, ok bool) tea.Cmd {
		if !ok {
			clear(passphrase)
			return nil
		}
		return d.work(func() error {
			defer clear(secret)
			return d.secrets.SetPassphrase(secret, passphrase)
		}, func(err error) tea.Cmd {
			if errors.Is(err, vault.ErrWrong) {
				return d.replacePassphrase(textWrong, passphrase)
			}
			clear(passphrase)
			return d.result(err, textPassphraseSet, nil)
		})
	})
}
