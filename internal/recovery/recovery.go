// Package recovery keeps unsaved changes on this device until they are saved or given up, so that the end of qfiles
// loses none. The text of a file that only root can read goes into the vault and nowhere else.
package recovery

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const (
	// format is the version of the files.
	format = 1

	ending     = ".json"
	lockEnding = ".lock"
	// halfEnding is for a file that is not complete yet.
	halfEnding = ".half"
)

// Change is an unsaved change without its text.
type Change struct {
	// ID is the name of its file without the ending: the qfiles that made it and its own name.
	ID   string `json:"-"`
	Host string `json:"host"`
	Path string `json:"path"`
	// Kept is when the text was kept last.
	Kept time.Time `json:"kept"`
	// Protected says that the text is in the vault.
	Protected bool `json:"protected"`
}

// Content is what a Change holds.
type Content struct {
	// Origin is the state of the file the text was made from. Its sum could confirm a guess at a short content, so
	// that of a protected file goes into the vault as well.
	Origin document.Origin `json:"origin"`
	// Text may be no valid UTF-8.
	Text []byte `json:"text"`
}

// file is a Change as the disk holds it.
type file struct {
	Format int `json:"format"`
	Change
	// Content is nil for a protected one.
	Content *Content `json:"content,omitempty"`
}

// Store holds the changes of all qfiles on this device. It is safe for concurrent use.
type Store struct {
	dir   string
	vault *vault.Vault
	// name stands for this qfiles.
	name string

	mu sync.Mutex
	// lock is held from the first change on, so that other qfiles leave the changes of this one alone.
	lock   *os.File
	closed bool
	work   sync.WaitGroup
}

// New returns the Store in dir, which is made with the first change.
func New(dir string, v *vault.Vault) *Store { return &Store{dir: dir, vault: v, name: rand.Text()} }

// Vault says whether there is a place for the text of protected files.
func (s *Store) Vault() bool { return s.vault.State() != vault.Absent }

// Close waits for what is still to be done. Changes that were kept stay for the next qfiles.
func (s *Store) Close() {
	s.work.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	if s.lock != nil {
		// The changes stay without the lock file too, and then belong to nobody.
		_ = os.Remove(s.lock.Name())
		_ = s.lock.Close()
		s.lock = nil
	}
}

// hold takes the lock of this qfiles.
func (s *Store) hold() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return os.ErrClosed
	}
	if s.lock != nil {
		return nil
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return err
	}
	at := filepath.Join(s.dir, s.name+lockEnding)
	for {
		f, err := os.OpenFile(at, os.O_RDWR|os.O_CREATE, 0o600)
		if err != nil {
			return err
		}
		if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err == nil {
			// Another qfiles may have cleared the file away before it was locked.
			mine, err1 := f.Stat()
			there, err2 := os.Stat(at)
			if err1 == nil && err2 == nil && os.SameFile(mine, there) {
				s.lock = f
				return nil
			}
		} else if !errors.Is(err, unix.EWOULDBLOCK) {
			return errors.Join(err, f.Close())
		}
		_ = f.Close()
	}
}

// runs reports whether the qfiles with this name still runs, and clears the lock file away where it does not.
func (s *Store) runs(name string) (bool, error) {
	if name == s.name {
		return true, nil
	}
	at := filepath.Join(s.dir, name+lockEnding)
	f, err := os.OpenFile(at, os.O_RDWR, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		if errors.Is(err, unix.EWOULDBLOCK) {
			return true, nil
		}
		return false, err
	}
	return false, os.Remove(at)
}

// Left are the changes of every qfiles that runs no more, the latest first. The error names what could not be read
// beside them.
func (s *Store) Left() ([]Change, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	errs := []error{err}
	var out []Change
	running := map[string]bool{}
	for _, e := range entries {
		id, whole := strings.CutSuffix(e.Name(), ending)
		half := strings.HasSuffix(e.Name(), halfEnding)
		owner, _, known := strings.Cut(id, ".")
		if !whole && !half || !known || owner == "" {
			continue
		}
		if _, asked := running[owner]; !asked {
			alive, err := s.runs(owner)
			// Who cannot be asked may still run.
			running[owner] = alive || err != nil
			errs = append(errs, err)
		}
		if running[owner] {
			continue
		}
		if half {
			// Its qfiles ended while it wrote. The state before is there as a whole.
			errs = append(errs, os.Remove(filepath.Join(s.dir, e.Name())))
			continue
		}
		f, err := s.read(id)
		if errors.Is(err, fs.ErrNotExist) {
			continue // another qfiles was faster
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, f.Change)
	}
	slices.SortFunc(out, func(a, b Change) int { return b.Kept.Compare(a.Kept) })
	return out, errors.Join(errs...)
}

func (s *Store) at(id string) string { return filepath.Join(s.dir, id+ending) }

func (s *Store) read(id string) (file, error) {
	var f file
	data, err := os.ReadFile(s.at(id))
	if err != nil {
		return f, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("%s: %w", s.at(id), err)
	}
	if f.Format != format {
		return f, fmt.Errorf("%s has the format %d, which this qfiles does not know", s.at(id), f.Format)
	}
	f.ID = id
	return f, nil
}

// Content reads what c holds. For a protected one the vault has to be open.
func (s *Store) Content(c Change) (Content, error) {
	var out Content
	if c.Protected {
		e, err := s.vault.Get(c.ID)
		if err != nil {
			return out, err
		}
		return out, json.Unmarshal(e.Data, &out)
	}
	f, err := s.read(c.ID)
	if err == nil && f.Content == nil {
		err = fmt.Errorf("%s holds no text", s.at(c.ID))
	}
	if err != nil {
		return out, err
	}
	return *f.Content, nil
}

// Drop gives c up for good.
func (s *Store) Drop(c Change) error {
	if c.Protected {
		// First, since without the file nobody would find the entry.
		if err := s.vault.Discard(c.ID); err != nil && !errors.Is(err, vault.ErrAbsent) {
			return err
		}
	}
	if err := os.Remove(s.at(c.ID)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// DropSoon is Drop without a wait for its end, see Close. What fails stays in the list.
func (s *Store) DropSoon(c Change) { s.work.Go(func() { _ = s.Drop(c) }) }

// keep writes c with its content in place of what has its ID.
func (s *Store) keep(c Change, content Content) error {
	if err := s.hold(); err != nil {
		return err
	}
	f := file{Format: format, Change: c}
	if c.Protected {
		name := c.Path
		if c.Host != "" {
			name = c.Host + ":" + name
		}
		data, err := json.Marshal(content)
		if err != nil {
			return err
		}
		if _, err := s.vault.Put(vault.Entry{ID: c.ID, Kind: vault.UnsavedChange, Name: name, Data: data}); err != nil {
			return err
		}
	} else {
		f.Content = &content
	}
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return s.write(s.at(c.ID), data)
}

// write puts a file in place in one step.
func (s *Store) write(at string, data []byte) error {
	tmp, err := os.CreateTemp(s.dir, s.name+".*"+halfEnding) // mode 0600
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Close()); err == nil {
		err = os.Rename(tmp.Name(), at)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}
