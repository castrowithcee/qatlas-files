package vault

import (
	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Repeated is repeated.
var Repeated = repeated

// Given are the secrets the door has handed on: as they were then, and the same bytes as they are now.
type Given struct {
	Texts []string
	Bytes [][]byte
	next  secretTaker
}

// Watch records every secret from now on.
func (d *Door) Watch() *Given {
	g := &Given{next: d.secrets}
	d.secrets = g
	add := d.addKey
	d.addKey = func(name string, hosts []string, text, passphrase []byte) (store.Key, error) {
		if len(passphrase) > 0 {
			g.note(passphrase)
		}
		return add(name, hosts, text, passphrase)
	}
	return g
}

func (g *Given) note(secrets ...[]byte) {
	for _, b := range secrets {
		g.Texts, g.Bytes = append(g.Texts, string(b)), append(g.Bytes, b)
	}
}

// Create implements secretTaker.
func (g *Given) Create(passphrase []byte) (string, error) {
	g.note(passphrase)
	return g.next.Create(passphrase)
}

// Unlock implements secretTaker.
func (g *Given) Unlock(secret []byte) error { g.note(secret); return g.next.Unlock(secret) }

// SetPassphrase implements secretTaker.
func (g *Given) SetPassphrase(secret, passphrase []byte) error {
	g.note(secret, passphrase)
	return g.next.SetPassphrase(secret, passphrase)
}

// AskToken asks for a token of account and hands it to keep.
func (d *Door) AskToken(account store.Account, keep func([]byte) error) tea.Cmd {
	return d.askToken(account, "", keep, nil, textAccountAdded)
}
