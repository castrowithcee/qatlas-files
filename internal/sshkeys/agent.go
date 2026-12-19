package sshkeys

import (
	"bytes"
	"context"
	"errors"
	"net"
	"slices"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	files "github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// For returns the agent for one login to hosts, which are the target and those on the way there, or nil where the
// vault has no key for them. own is the socket of the ssh-agent of the person, empty for none.
//
// A key with hosts goes to these alone, also while the vault is locked: the question for the passphrase comes once a
// host takes the key. A key without hosts goes to every host, but only while the vault is open.
func (k *Keys) For(ctx context.Context, hosts []string, own string) files.Login {
	state := k.vault.State()
	if state == vault.Absent {
		return nil
	}
	// Without a readable index ssh works as it does without a vault.
	known, _ := k.List()
	l := &login{keys: k, ctx: ctx, own: own, locked: state == vault.Locked, quiet: fsys.IsQuiet(ctx)}
	var others []offer
	for _, key := range known {
		public, _, _, _, err := ssh.ParseAuthorizedKey([]byte(key.Public))
		if err != nil {
			continue
		}
		one := offer{key, public}
		if len(key.Hosts) == 0 {
			if !l.locked {
				others = append(others, one)
			}
		} else if slices.ContainsFunc(hosts, func(h string) bool { return slices.Contains(key.Hosts, hostName(h)) }) {
			l.offers = append(l.offers, one)
		}
	}
	l.others = others
	if len(l.offers)+len(l.others) == 0 {
		return nil
	}
	return l
}

type offer struct {
	key    store.Key
	public ssh.PublicKey
}

// login is the agent for one login. ssh may connect to it several times.
type login struct {
	keys *Keys
	ctx  context.Context
	own  string
	// offers are the keys for the hosts of the login, others those for any host.
	offers, others []offer
	// locked says that the vault was locked at the start.
	locked bool

	mu sync.Mutex
	// quiet says that the person cannot be asked.
	quiet bool
	// refused is why the vault stays locked for this login.
	refused error
}

// Public implements files.Login.
func (l *login) Public() []string {
	var out []string
	for _, o := range slices.Concat(l.offers, l.others) {
		out = append(out, o.key.Public)
	}
	return out
}

// Serve implements files.Login.
func (l *login) Serve(conn net.Conn) {
	a := &served{login: l}
	if l.own != "" {
		if up, err := files.DialAgent(l.ctx, l.own); err == nil {
			defer up.Close()
			defer context.AfterFunc(l.ctx, func() { _ = up.Close() })()
			a.own = agent.NewClient(up)
		}
	}
	_ = agent.ServeAgent(a, conn)
}

// Prepare implements files.Login. It opens the vault for a key that belongs to one of the hosts.
func (l *login) Prepare() {
	if l.locked && len(l.offers) > 0 {
		_ = l.open()
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.quiet = true
}

// sign signs with the key of o. The private half is in memory only meanwhile.
func (l *login) sign(o offer, data []byte, flags agent.SignatureFlags) (*ssh.Signature, error) {
	if err := l.open(); err != nil {
		return nil, err
	}
	e, err := l.keys.vault.Get(o.key.ID)
	if err != nil {
		return nil, err
	}
	defer clear(e.Data)
	private, err := ssh.ParseRawPrivateKey(e.Data)
	if err != nil {
		return nil, err
	}
	ring := agent.NewKeyring().(agent.ExtendedAgent)
	if err := ring.Add(agent.AddedKey{PrivateKey: private}); err != nil {
		return nil, err
	}
	return ring.SignWithFlags(o.public, data, flags)
}

// open makes sure that the vault is open. A no counts for the whole login, however many keys there are.
func (l *login) open() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.quiet && l.keys.vault.State() != vault.Open {
		return fsys.ErrUnasked
	}
	if l.refused == nil {
		l.refused = l.keys.open(l.ctx)
	}
	return l.refused
}

// answer is what one operation knows of the question for the passphrase.
type answer struct {
	// turn lets one login ask while the others of the operation wait for what comes of it.
	turn    chan struct{}
	refused error
}

// open makes sure that the vault is open. A no counts for the whole operation of ctx, until the person opens the vault
// in another way.
func (k *Keys) open(ctx context.Context) error {
	op := fsys.OperationOf(ctx)
	if op == nil {
		return k.need(ctx)
	}
	a := k.answer(op)
	select {
	case a.turn <- struct{}{}:
		defer func() { <-a.turn }()
	case <-ctx.Done():
		return context.Cause(ctx)
	}
	if a.refused != nil && k.vault.State() != vault.Open {
		return a.refused
	}
	err := k.need(ctx)
	// The end of a login is no answer.
	if err != nil && ctx.Err() == nil {
		a.refused = err
	}
	return err
}

func (k *Keys) answer(op *fsys.Operation) *answer {
	k.mu.Lock()
	defer k.mu.Unlock()
	a := k.answers[op]
	if a == nil {
		a = &answer{turn: make(chan struct{}, 1)}
		k.answers[op] = a
		op.After(func() {
			k.mu.Lock()
			defer k.mu.Unlock()
			delete(k.answers, op)
		})
	}
	return a
}

// served is the agent on one connection.
type served struct {
	*login
	// own is the ssh-agent of the person, nil for none.
	own agent.ExtendedAgent
}

var errRefused = errors.New("not for the agent of qfiles")

// List puts the keys for the host first, since a host takes few tries. While the vault is locked those of the person
// go before them, because they need no question.
func (s *served) List() ([]*agent.Key, error) {
	var own []*agent.Key
	if s.own != nil {
		// An agent that does not answer is as good as none.
		own, _ = s.own.List()
	}
	first, last := listed(s.offers), listed(s.others)
	if s.locked {
		return slices.Concat(own, first, last), nil
	}
	return slices.Concat(first, own, last), nil
}

func listed(offers []offer) []*agent.Key {
	var out []*agent.Key
	for _, o := range offers {
		out = append(out, &agent.Key{Format: o.public.Type(), Blob: o.public.Marshal(), Comment: o.key.Name})
	}
	return out
}

func (s *served) Sign(key ssh.PublicKey, data []byte) (*ssh.Signature, error) {
	return s.SignWithFlags(key, data, 0)
}

func (s *served) SignWithFlags(key ssh.PublicKey, data []byte, flags agent.SignatureFlags) (*ssh.Signature, error) {
	blob := key.Marshal()
	if s.own != nil {
		// The agent of the person signs what it holds itself, without the vault.
		if own, err := s.own.List(); err == nil && slices.ContainsFunc(own, func(o *agent.Key) bool { return bytes.Equal(o.Blob, blob) }) {
			return s.own.SignWithFlags(key, data, flags)
		}
	}
	for _, o := range slices.Concat(s.offers, s.others) {
		if bytes.Equal(o.public.Marshal(), blob) {
			return s.sign(o, data, flags)
		}
	}
	return nil, errRefused
}

// Extension goes to the agent of the person, which binds its keys to a host with one.
func (s *served) Extension(kind string, contents []byte) ([]byte, error) {
	if s.own == nil {
		return nil, agent.ErrExtensionUnsupported
	}
	return s.own.Extension(kind, contents)
}

// Add is for AddKeysToAgent in the configuration, which means the agent of the person.
func (s *served) Add(key agent.AddedKey) error {
	if s.own == nil {
		return errRefused
	}
	return s.own.Add(key)
}

func (s *served) Remove(ssh.PublicKey) error     { return errRefused }
func (s *served) RemoveAll() error               { return errRefused }
func (s *served) Lock([]byte) error              { return errRefused }
func (s *served) Unlock([]byte) error            { return errRefused }
func (s *served) Signers() ([]ssh.Signer, error) { return nil, errRefused }
