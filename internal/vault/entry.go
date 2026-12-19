package vault

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/vault"
)

// Kind says what an entry holds.
type Kind string

// The kinds of entries. There is none for passwords, because qfiles never stores one.
const (
	SSHKey        Kind = "ssh-key"
	UnsavedChange Kind = "unsaved-change"
	// GitToken is a token for the API of a Git host.
	GitToken Kind = "git-token"
)

// Kinds are all kinds in the order the interface shows them.
var Kinds = []Kind{SSHKey, GitToken, UnsavedChange}

// Entry is one secret in the vault.
type Entry struct {
	// ID stays the same for good. Put gives a new entry one.
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
	// Name is what a person knows the entry by.
	Name string `json:"name"`
	// Changed is when the entry was put into the vault.
	Changed time.Time `json:"changed"`
	// Data belongs to the kind.
	Data []byte `json:"data,omitempty"`
	// Gone marks a waiting entry that takes the one with its ID out of the vault.
	Gone bool `json:"gone,omitempty"`
}

// ErrNotFound reports an entry the vault does not hold.
var ErrNotFound = errors.New("the vault has no such entry")

func (e Entry) check() error {
	if e.Gone && e.ID != "" {
		return nil
	}
	if !slices.Contains(Kinds, e.Kind) {
		return fmt.Errorf("the vault takes no entry of the kind %q", e.Kind)
	}
	if e.ID == "" || e.Name == "" {
		return errors.New("an entry of the vault needs an ID and a name")
	}
	return nil
}

// schema is the version of document.
const schema = 1

// SchemaVersion is the version of the document that holds the entries.
func SchemaVersion() int { return schema }

// document is everything in the vault.
type document struct {
	Schema  int     `json:"schema"`
	Entries []Entry `json:"entries"`
}

func (d document) encode() ([]byte, error) { return json.Marshal(d) }

func (d *document) index(id string) int {
	return slices.IndexFunc(d.Entries, func(e Entry) bool { return e.ID == id })
}

func (d *document) put(e Entry) {
	if i := d.index(e.ID); i >= 0 {
		d.Entries[i] = e
	} else {
		d.Entries = append(d.Entries, e)
	}
}

// read returns the document in raw with the waiting entries and the names of those it took. An entry it does not
// understand, such as one of a newer qfiles, goes on waiting.
func read(raw []byte, pending []kit.Pending) (document, []string, error) {
	d := document{Schema: schema}
	if raw != nil {
		if err := json.Unmarshal(raw, &d); err != nil {
			return d, nil, kit.ErrDamaged // the text of err could hold a piece of the document
		}
	}
	var done []string
	var waiting []Entry
	for _, p := range pending {
		var e Entry
		if json.Unmarshal(p.Payload, &e) != nil || e.check() != nil {
			continue
		}
		waiting, done = append(waiting, e), append(done, p.Name)
	}
	// The names of waiting entries say nothing about their order.
	slices.SortStableFunc(waiting, func(a, b Entry) int { return a.Changed.Compare(b.Changed) })
	for _, e := range waiting {
		i := d.index(e.ID)
		switch {
		case i >= 0 && d.Entries[i].Changed.After(e.Changed):
		case !e.Gone:
			d.put(e)
		case i >= 0:
			d.Entries = slices.Delete(d.Entries, i, i+1)
		}
	}
	return d, done, nil
}

func mergePending(raw []byte, pending []kit.Pending) ([]byte, []string, error) {
	d, done, err := read(raw, pending)
	if err != nil {
		return nil, nil, err
	}
	merged, err := d.encode()
	return merged, done, err
}

// update runs change on the entries as they are on the disk, waiting ones included, and keeps them where change
// returns true. It needs the open vault.
func (v *Vault) update(change func(*document) bool) error {
	v.use()
	wrote := false
	_, err := v.kit.Update(func(raw []byte, pending []kit.Pending) ([]byte, []string, error) {
		d, done, err := read(raw, pending)
		if err != nil {
			return nil, nil, err
		}
		if !change(&d) && len(done) == 0 {
			return nil, nil, kit.ErrNoChange
		}
		wrote = true
		next, err := d.encode()
		return next, done, err
	})
	if err == nil && wrote {
		v.changed()
	}
	return err
}

// List returns every entry without its Data.
func (v *Vault) List() ([]Entry, error) {
	var out []Entry
	err := v.update(func(d *document) bool {
		out = slices.Clone(d.Entries)
		return false
	})
	for i := range out {
		out[i].Data = nil
	}
	return out, err
}

// Get returns the entry id with its Data. The caller drops it once the vault locks, see Watch.
func (v *Vault) Get(id string) (Entry, error) {
	e, found := Entry{}, false
	err := v.update(func(d *document) bool {
		if i := d.index(id); i >= 0 {
			e, found = d.Entries[i], true
		}
		return false
	})
	if err == nil && !found {
		err = ErrNotFound
	}
	return e, err
}

// Put adds e, or replaces the entry with its ID, and returns the ID. It needs no passphrase: in a locked vault the
// entry waits encrypted until the next Unlock.
func (v *Vault) Put(e Entry) (id string, err error) {
	if e.ID == "" {
		e.ID = rand.Text()
	}
	e.Changed = time.Now().UTC()
	if err := e.check(); err != nil {
		return "", err
	}
	err = v.update(func(d *document) bool { d.put(e); return true })
	if errors.Is(err, ErrLocked) {
		if err = v.wait(e); err == nil {
			v.changed()
		}
	}
	return e.ID, err
}

// wait adds e to the waiting entries in place of the one with its ID from before, so that they do not pile up.
func (v *Vault) wait(e Entry) error {
	payload, err := json.Marshal(e)
	if err != nil {
		return err
	}
	v.queue.Lock()
	defer v.queue.Unlock()
	name, err := v.kit.AddPending(payload)
	if err != nil {
		return err
	}
	if before := v.waiting[e.ID]; before != "" {
		// One that stays is older, so it does no harm.
		_ = v.kit.RemovePending(before)
	}
	v.waiting[e.ID] = name
	return nil
}

// Discard takes the entry id, which Put has made, out of the vault for good, also while that is locked. Then the rest
// goes with the next Unlock.
func (v *Vault) Discard(id string) error {
	err := v.Delete(id)
	if errors.Is(err, ErrLocked) {
		if err = v.wait(Entry{ID: id, Gone: true, Changed: time.Now().UTC()}); err == nil {
			v.changed()
		}
	}
	return err
}

// Delete removes the entry id for good. One that is gone already is no error.
func (v *Vault) Delete(id string) error {
	return v.update(func(d *document) bool {
		i := d.index(id)
		if i >= 0 {
			d.Entries = slices.Delete(d.Entries, i, i+1)
		}
		return i >= 0
	})
}
