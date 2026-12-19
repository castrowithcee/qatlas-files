// Package vault keeps secrets of the person on this device, encrypted with a passphrase. The vault is voluntary:
// until Create, nothing of it is on the disk. It opens with the passphrase or the recovery key alone.
package vault

import (
	"errors"
	"sync"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/vault"
)

// State says what can be done with the vault.
type State uint8

// The states of the vault. Absent means that the person has not created one.
const (
	Absent State = iota
	Locked
	Open
)

var (
	// ErrAbsent reports that there is no vault.
	ErrAbsent = kit.ErrAbsent
	// ErrLocked reports that the vault has to be opened first.
	ErrLocked = kit.ErrLocked
	// ErrWrong reports a text that is neither the passphrase nor the recovery key.
	ErrWrong = errors.New("this is neither the passphrase nor the recovery key of the vault")
)

// checkEvery is how often an open vault looks whether its time is over. A single timer for the whole time would
// stand still while the device sleeps.
const checkEvery = 15 * time.Second

// Options configure a Vault.
type Options struct {
	// Dir is the folder of the vault. It is created with the vault.
	Dir string
	// Idle returns how long the vault stays open without use; 0 is until Lock. It is asked again and again, so a
	// new value counts at once.
	Idle func() time.Duration
	// WorkFactor makes the passphrase cheaper to check. Only tests can set it.
	WorkFactor int
	// Now is the time of a change. Without it the finest clock of the system counts. Only tests set it.
	Now func() time.Time
}

// Vault is the vault of this device. It is safe for concurrent use, also by several qfiles at once. Every method but
// State and Watch works on files and may take a second, so none belongs on an event loop.
type Vault struct {
	kit  *kit.Vault
	idle func() time.Duration
	now  func() time.Time

	// ops serialises what opens and locks the vault, so that state always follows the kit.
	ops sync.Mutex

	// mu guards what follows and is never held for long.
	mu      sync.Mutex
	state   State
	used    time.Time // by the wall clock
	timer   *time.Timer
	watcher []func()

	// queue guards waiting, the names of the waiting entries this Vault has added, by ID.
	queue   sync.Mutex
	waiting map[string]string
}

// New returns the vault in opts.Dir, locked or absent.
func New(opts Options) (*Vault, error) {
	k, err := kit.New(kit.Options{
		Dir: opts.Dir,
		Files: kit.Files{Key: "key.age", RecoveryKey: "recovery.age", Bridge: "bridge.age", PreviousKey: "previous.age",
			Recipient: "recipient", Document: "entries.age", Pending: "pending", Lock: "write.lock"},
		Schemas:    []int{schema},
		Merge:      mergePending,
		WorkFactor: opts.WorkFactor,
	})
	if err != nil {
		return nil, err
	}
	v := &Vault{kit: k, idle: opts.Idle, now: opts.Now, waiting: map[string]string{}}
	if v.now == nil {
		v.now = now
	}
	// A folder nobody can read is an error of Status, so that qfiles starts all the same.
	_ = v.hold(func() error { return nil })
	return v, nil
}

// State is what the vault was after the last call that touched its files. It never waits.
func (v *Vault) State() State {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.state
}

// Watch calls f after every change of the state or the entries, on the goroutine that made it.
func (v *Vault) Watch(f func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.watcher = append(v.watcher, f)
}

func (v *Vault) changed() {
	v.mu.Lock()
	watcher := v.watcher
	v.mu.Unlock()
	for _, f := range watcher {
		f()
	}
}

// hold runs f while nothing else opens or locks the vault, and takes the state from the kit afterwards.
func (v *Vault) hold(f func() error) error {
	v.ops.Lock()
	before := v.State()
	err := f()
	now, stateErr := v.kit.State()
	if stateErr == nil {
		v.set(now)
	}
	after := v.State()
	v.ops.Unlock()
	if before != after {
		v.changed()
	}
	return errors.Join(err, stateErr)
}

func (v *Vault) set(now kit.State) {
	v.mu.Lock()
	defer v.mu.Unlock()
	switch now {
	case kit.StateUnlocked:
		v.state, v.used = Open, wallClock()
		if v.timer == nil {
			v.timer = time.AfterFunc(checkEvery, v.tick)
		}
		return
	case kit.StateLocked:
		v.state = Locked
	default:
		v.state = Absent
	}
	if v.timer != nil {
		v.timer.Stop()
		v.timer = nil
	}
}

// wallClock is the time without the monotonic clock, which stands still while the device sleeps.
func wallClock() time.Time { return time.Now().Round(0) }

// tick locks the vault once its time is over.
func (v *Vault) tick() {
	if v.expire() {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.timer != nil {
		v.timer.Reset(checkEvery)
	}
}

func (v *Vault) expire() bool {
	idle := v.idle()
	v.mu.Lock()
	over := v.state == Open && idle > 0 && wallClock().Sub(v.used) >= idle
	v.mu.Unlock()
	if over {
		v.Lock()
	}
	return over
}

// use counts as use of the open vault, unless its time is over already.
func (v *Vault) use() {
	if v.expire() {
		return
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.used = wallClock()
}

// Create makes the vault, leaves it open and returns its recovery key, which nobody can read again. An error with
// the state Open means that only the recovery key is missing.
func (v *Vault) Create(passphrase []byte) (recoveryKey string, err error) {
	err = v.hold(func() error {
		empty, err := document{Schema: schema}.encode()
		if err != nil {
			return err
		}
		if err := v.kit.CreateBytes(passphrase, empty); err != nil {
			return err
		}
		recoveryKey, err = v.kit.NewRecoveryKey()
		return err
	})
	return recoveryKey, err
}

// Unlock opens the vault with the passphrase or the recovery key and takes over the waiting entries. Any other text
// is ErrWrong. Like every method that takes a secret, it keeps no copy, and the caller overwrites secret after use.
func (v *Vault) Unlock(secret []byte) error {
	return v.hold(func() error {
		_, err := v.kit.UnlockWithRecoveryKeyBytes(secret)
		if noRecoveryKey(err) {
			_, err = v.kit.UnlockBytes(secret)
		}
		return wrong(err)
	})
}

// Lock drops the key and everything read from the vault.
func (v *Vault) Lock() {
	_ = v.hold(func() error { v.kit.Forget(); return nil })
}

// SetPassphrase replaces the passphrase. secret is the one until now or the recovery key, which stays valid; any
// other text is ErrWrong.
func (v *Vault) SetPassphrase(secret, passphrase []byte) error {
	return v.hold(func() error {
		err := v.kit.ResetPassphraseBytes(secret, passphrase)
		if noRecoveryKey(err) {
			err = v.kit.ChangePassphraseBytes(secret, passphrase)
		}
		return wrong(err)
	})
}

// NewRecoveryKey replaces the recovery key of the open vault and returns the new one, which nobody can read again.
func (v *Vault) NewRecoveryKey() (recoveryKey string, err error) {
	err = v.hold(func() error { recoveryKey, err = v.kit.NewRecoveryKey(); return err })
	return recoveryKey, err
}

func noRecoveryKey(err error) bool {
	return errors.Is(err, kit.ErrWrongRecoveryKey) || errors.Is(err, kit.ErrNoKey)
}

func wrong(err error) error {
	if errors.Is(err, kit.ErrWrongPassphrase) {
		return ErrWrong
	}
	return err
}

// Status is what can be told without opening the vault.
type Status struct {
	State State
	// Waiting is how many entries were added while the vault was locked.
	Waiting int
	// RecoveryKey says whether the vault has one.
	RecoveryKey bool
}

// Status reads the state from the disk, where another qfiles may have changed it. It counts as use of an open vault.
func (v *Vault) Status() (Status, error) {
	v.use()
	var out Status
	err := v.hold(func() error {
		s, err := v.kit.Status()
		out.Waiting, out.RecoveryKey = s.Pending, s.RecoveryKey != kit.KeyAbsent
		return err
	})
	out.State = v.State()
	return out, err
}
