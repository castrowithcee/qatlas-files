// Package accounts keeps accounts at Git hosts and asks their APIs. The token of an account is in the vault alone, and
// it leaves this device only in requests to the address of its account.
package accounts

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/httpx"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// ErrKnown means that another account has the name already.
var ErrKnown = errors.New("another account has this name")

// patience is how long a Git host may take to answer.
const patience = 20 * time.Second

// Accounts are the accounts of this device. The methods work on files or the network, so none belongs on an event loop.
type Accounts struct {
	vault  *vault.Vault
	index  *store.File[store.Accounts]
	client *http.Client
}

// New returns the accounts whose tokens are in v. index keeps the rest of them. web carries the requests; nil is the
// transport of Go.
func New(v *vault.Vault, index *store.File[store.Accounts], web http.RoundTripper) *Accounts {
	return &Accounts{vault: v, index: index, client: httpx.NoRedirectClient(patience, web)}
}

// List returns the accounts without the vault.
func (a *Accounts) List() ([]store.Account, error) {
	known, _, err := a.index.Load()
	return known.Accounts, err
}

// Add keeps account, whose ID it sets, with its token. A locked vault takes the token too. The caller overwrites token.
func (a *Accounts) Add(account store.Account, token []byte) (store.Account, error) {
	known, err := a.List()
	if err != nil {
		return store.Account{}, err
	}
	if Named(known, account.Name) {
		return store.Account{}, ErrKnown
	}
	if account.ID, err = a.vault.Put(vault.Entry{Kind: vault.GitToken, Name: account.Name, Data: token}); err != nil {
		return store.Account{}, err
	}
	err = a.index.Update(func(all *store.Accounts) error { all.Accounts = append(all.Accounts, account); return nil })
	if err != nil {
		return store.Account{}, errors.Join(err, a.vault.Discard(account.ID))
	}
	return account, nil
}

// Named reports whether one of accounts is called name. Upper and lower case count the same.
func Named(accounts []store.Account, name string) bool {
	return slices.ContainsFunc(accounts, func(o store.Account) bool { return strings.EqualFold(o.Name, name) })
}

// Renew puts another token in place of the one of account. The caller overwrites token.
func (a *Accounts) Renew(account store.Account, token []byte) error {
	_, err := a.vault.Put(vault.Entry{ID: account.ID, Kind: vault.GitToken, Name: account.Name, Data: token})
	return err
}

// Delete removes an account and its token for good. It needs the open vault.
func (a *Accounts) Delete(id string) error {
	if err := a.vault.Delete(id); err != nil {
		return err
	}
	return a.index.Update(func(all *store.Accounts) error {
		all.Accounts = slices.DeleteFunc(all.Accounts, func(o store.Account) bool { return o.ID == id })
		return nil
	})
}
