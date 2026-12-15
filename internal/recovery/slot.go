package recovery

import (
	"sync"
	"time"
)

// Slot keeps the unsaved change of one text. The calls that Next has numbered may come in any order; only the latest
// counts.
type Slot struct {
	store *Store
	id    string

	// next is for one goroutine alone.
	next int

	mu   sync.Mutex
	done int
	// kept is what the disk holds, nil for nothing.
	kept *Change
}

// Slot returns an empty one.
func (s *Store) Slot(id string) *Slot { return &Slot{store: s, id: s.name + "." + id} }

// Next numbers the next call of Keep or Drop.
func (s *Slot) Next() int { s.next++; return s.next }

// turn takes the lock and reports whether the call n is the latest.
func (s *Slot) turn(n int) (release func(), latest bool) {
	s.mu.Lock()
	if n < s.done {
		return s.mu.Unlock, false
	}
	s.done = n
	return s.mu.Unlock, true
}

// Keep writes text for c, whose ID and time it sets. What was protected once stays in the vault alone.
func (s *Slot) Keep(n int, c Change, text string) error {
	release, latest := s.turn(n)
	defer release()
	if !latest {
		return nil
	}
	c.ID, c.Kept = s.id, time.Now().UTC()
	if s.kept != nil && s.kept.Protected != c.Protected {
		if err := s.store.Drop(*s.kept); err != nil {
			return err
		}
		s.kept = nil
	}
	if err := s.store.keep(c, text); err != nil {
		return err
	}
	s.kept = &c
	return nil
}

// Drop gives up what was kept. It also runs to its end when the program does not wait for it: see Store.Close.
func (s *Slot) Drop(n int) {
	s.store.work.Go(func() {
		release, latest := s.turn(n)
		defer release()
		if latest && s.kept != nil && s.store.Drop(*s.kept) == nil {
			s.kept = nil
		}
	})
}
