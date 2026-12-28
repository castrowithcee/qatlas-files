// Package sshkeys keeps SSH keys in the vault and signs with them. The private half never leaves this process: it is
// on the disk only inside the vault, and ssh gets signatures alone.
package sshkeys

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// The reasons why a key is not taken; test for them with errors.Is.
var (
	// ErrPassphrase means that the key needs a passphrase, or another one than given.
	ErrPassphrase = errors.New("the key needs its passphrase")
	// ErrNoKey means that the file holds no private key qfiles can use.
	ErrNoKey = errors.New("this is no private SSH key qfiles can use")
	// ErrKnown means that the key is in the vault already.
	ErrKnown = errors.New("the vault has this key already")
)

// Keys are the SSH keys in the vault. The methods except For work on files, so none belongs on an event loop.
type Keys struct {
	vault *vault.Vault
	index *store.File[store.Keys]
	need  func(context.Context) error

	mu sync.Mutex
	// answers are those to the question for the passphrase in the running operations.
	answers map[*fsys.Operation]*answer
}

// New returns the keys in v. index keeps what can be told of them while v is locked, and need asks the person to open
// v and returns once it is open.
func New(v *vault.Vault, index *store.File[store.Keys], need func(context.Context) error) *Keys {
	return &Keys{vault: v, index: index, need: need, answers: map[*fsys.Operation]*answer{}}
}

// List returns what is known of the keys without the vault.
func (k *Keys) List() ([]store.Key, error) {
	known, _, err := k.index.Load()
	return known.Keys, err
}

// Generate makes a new Ed25519 key.
func (k *Keys) Generate(name string, hosts []string) (store.Key, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return store.Key{}, err
	}
	return k.add(name, hosts, private)
}

// Import takes the private key in text, the content of a file that stays where it is. passphrase is empty for a key
// without one.
func (k *Keys) Import(name string, hosts []string, text, passphrase []byte) (store.Key, error) {
	private, err := parse(text, passphrase)
	if err != nil {
		return store.Key{}, err
	}
	return k.add(name, hosts, private)
}

func parse(text, passphrase []byte) (crypto.PrivateKey, error) {
	private, err := ssh.ParseRawPrivateKey(text)
	var locked *ssh.PassphraseMissingError
	if errors.As(err, &locked) {
		if len(passphrase) == 0 {
			return nil, ErrPassphrase
		}
		if private, err = ssh.ParseRawPrivateKeyWithPassphrase(text, passphrase); errors.Is(err, x509.IncorrectPasswordError) {
			return nil, ErrPassphrase
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoKey, err)
	}
	return private, nil
}

func (k *Keys) add(name string, hosts []string, private crypto.PrivateKey) (store.Key, error) {
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		return store.Key{}, fmt.Errorf("%w: %v", ErrNoKey, err)
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		return store.Key{}, fmt.Errorf("%w: %v", ErrNoKey, err)
	}
	public := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
	known, err := k.List()
	if err != nil {
		return store.Key{}, err
	}
	if slices.ContainsFunc(known, func(o store.Key) bool { return bare(o.Public) == public }) {
		return store.Key{}, ErrKnown
	}
	id, err := k.vault.Put(vault.Entry{Kind: vault.SSHKey, Name: name, Data: pem.EncodeToMemory(block)})
	if err != nil {
		return store.Key{}, err
	}
	// The comment is one word, so that it cannot add anything to the line.
	key := store.Key{ID: id, Name: name, Public: public + " " + strings.Join(strings.Fields(name), "-"), Hosts: hosts}
	err = k.index.Update(func(all *store.Keys) error { all.Keys = append(all.Keys, key); return nil })
	if err != nil {
		return store.Key{}, errors.Join(err, k.vault.Delete(id))
	}
	return key, nil
}

// bare is a line of authorized_keys without its comment.
func bare(public string) string {
	words := strings.Fields(public)
	return strings.Join(words[:min(len(words), 2)], " ")
}

// Assign sets the hosts of a key.
func (k *Keys) Assign(id string, hosts []string) error {
	return k.index.Update(func(all *store.Keys) error {
		for i := range all.Keys {
			if all.Keys[i].ID == id {
				all.Keys[i].Hosts = hosts
			}
		}
		return nil
	})
}

// Delete removes a key for good. It needs the open vault.
func (k *Keys) Delete(id string) error {
	if err := k.vault.Delete(id); err != nil {
		return err
	}
	return k.index.Update(func(all *store.Keys) error {
		all.Keys = slices.DeleteFunc(all.Keys, func(o store.Key) bool { return o.ID == id })
		return nil
	})
}

// ParseHosts reads names as a person types them, with commas or spaces in between. It returns the first that is none.
func ParseHosts(text string) (hosts []string, bad string) {
	for _, name := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if strings.HasPrefix(name, "-") || strings.ContainsAny(name, "/[]") {
			return nil, name
		}
		if name = hostName(name); !slices.Contains(hosts, name) {
			hosts = append(hosts, name)
		}
	}
	return hosts, ""
}

// hostName is a host as ssh takes it without user and port. An IPv6 address has several colons and no port.
func hostName(host string) string {
	if _, after, ok := strings.Cut(host, "@"); ok {
		host = after
	}
	if name, _, ok := strings.Cut(host, ":"); ok && strings.Count(host, ":") == 1 {
		host = name
	}
	return strings.ToLower(host)
}
