// Package sudo reaches files with the rights of root, or of an administrator on Windows, where those of the user do not
// do.
//
// Every call tries the rights of the user first. Where they do not do, the person is asked, and a service then stays
// open for that host as long as the settings say. Only this service has more rights, and never the interface, an editor
// or a command. With sudo it is the SFTP service of OpenSSH, on this device as on any other host, and the password goes
// to sudo once and stays nowhere. On this device with Windows it is a process of package admin, once the person has also
// agreed in the window of Windows.
package sudo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// The reasons why there are no more rights; test for them with errors.Is. Window brings those of package admin as well.
var (
	// ErrDeclined means that the person does not want sudo.
	ErrDeclined = errors.New("sudo declined")
	// ErrWrong means that sudo took none of the passwords.
	ErrWrong = errors.New("wrong password for sudo")
	// ErrNotAllowed means that the user may not use sudo on the host, or not for this.
	ErrNotAllowed = errors.New("sudo is not allowed")
	// ErrNoSudo means that the host has no sudo.
	ErrNoSudo = errors.New("sudo is not installed")
	// ErrNoServer means that the host has no SFTP service of OpenSSH.
	ErrNoServer = errors.New("sftp-server is not installed")
	// ErrFailed is every other failure of sudo.
	ErrFailed = errors.New("sudo failed")

	// ErrRoot means that the user is root, or an administrator with all rights, so that there are no more.
	ErrRoot = errors.New("already root")
	// errQuiet means that nobody may be asked.
	errQuiet = errors.New("nobody to ask")
)

// Error says why sudo gave no rights.
type Error struct {
	// Kind is one of the errors above or of package admin, or fsys.ErrNotOnWindows on another host with Windows.
	Kind error
	// Detail is what sudo or Windows said last, empty where Kind says it all. It is untrusted text.
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return e.Kind.Error()
	}
	return fmt.Sprintf("%v: %q", e.Kind, e.Detail)
}

func (e *Error) Unwrap() error { return e.Kind }

// Question asks whether to go on with more rights.
type Question struct {
	// Host is empty for this device.
	Host string
	// Path is what the rights of the user do not do for.
	Path string
	// Password says that sudo wants one. Otherwise a yes is enough.
	Password bool
	// Again says that the last password was wrong.
	Again bool
	// Window says that these are the rights of an administrator, and that Windows asks in a window of its own after a yes.
	Window bool
	// Length is how long they then stay open, see New.
	Length time.Duration
}

// Asker puts q to the person and returns the password where q wants one. An error is a no. ctx ends when nobody needs
// the answer any more. The text returned is overwritten after use.
type Asker func(ctx context.Context, q Question) ([]byte, error)

// Starter runs a script in the standard shell of a host with the rights of the user and returns its input and output.
// Its error output goes to said, all of it before a Read fails. Closing closes the input of the script.
type Starter interface {
	Start(ctx context.Context, script string, said io.Writer) (io.ReadWriteCloser, error)
}

// Device is the Starter for this device.
type Device struct{}

// Start implements Starter.
func (Device) Start(_ context.Context, script string, said io.Writer) (io.ReadWriteCloser, error) {
	return local.Start([]string{"/bin/sh", "-c", script}, said)
}

// The lengths that are no time, as New takes them.
const (
	OneOperation time.Duration = 0
	UntilClose   time.Duration = -1
)

// Keeper holds the rights on all hosts. It is safe for concurrent use.
type Keeper struct {
	length  func() time.Duration
	ask     Asker
	changed func()

	mu     sync.Mutex
	doors  map[string]*door
	closed bool
}

// New returns a Keeper. length is how long sudo stays open from the password on: a time, OneOperation or UntilClose.
// It must not call the Keeper.
func New(length func() time.Duration) *Keeper {
	return &Keeper{length: length, doors: map[string]*door{}, changed: func() {},
		ask: func(context.Context, Question) ([]byte, error) { return nil, ErrDeclined }}
}

// Attach names who answers questions and who hears that a State has changed. Both run outside of the event loop.
// Without it every question is declined. It comes before the first call of a FS.
func (k *Keeper) Attach(ask Asker, changed func()) { k.ask, k.changed = ask, changed }

// FS is plain with the rights of root where plain lacks them. host is empty for this device. There is one FS per host.
func (k *Keeper) FS(host string, plain fsys.FS, start Starter) fsys.FS {
	k.mu.Lock()
	defer k.mu.Unlock()
	d := &door{keeper: k, host: host, start: start, plain: plain, live: map[*session]bool{}, operations: map[*fsys.Operation]*session{}}
	d.root = errors.Is(d.lacks(), ErrRoot)
	k.doors[host] = d
	return &files{plain: plain, door: d}
}

// State is how the rights stand on a host.
type State struct {
	// Admin says that they are those of an administrator on Windows and come without sudo.
	Admin bool
	// Waiting says that the window of Windows is open, which may take minutes.
	Waiting bool
	// Open says that calls get the rights of root without a question.
	Open bool
	// Left is how long it stays open, 0 for until the Keeper closes.
	Left time.Duration
	// Ending says that an operation still runs with these rights that nothing else gets.
	Ending bool
}

// State returns the state on host.
func (k *Keeper) State(host string) State {
	k.mu.Lock()
	defer k.mu.Unlock()
	d := k.doors[host]
	if d == nil {
		return State{}
	}
	s := State{Open: d.current() != nil, Waiting: d.windows > 0}
	_, s.Admin = d.start.(Opener)
	if s.Open && !d.open.until.IsZero() {
		s.Left = time.Until(d.open.until)
	}
	s.Ending = !s.Open && len(d.live) > 0
	return s
}

// Open reports whether any host has a service with the rights of root.
func (k *Keeper) Open() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	for _, d := range k.doors {
		if len(d.live) > 0 {
			return true
		}
	}
	return false
}

// End takes the rights on host away. What runs with them goes on to its end.
func (k *Keeper) End(host string) {
	k.mu.Lock()
	if d := k.doors[host]; d != nil {
		d.expire(d.open)
	}
	k.mu.Unlock()
	k.changed()
}

// EndAll is End for every host.
func (k *Keeper) EndAll() {
	k.mu.Lock()
	for _, d := range k.doors {
		d.expire(d.open)
	}
	k.mu.Unlock()
	k.changed()
}

// Close ends every service at once. No call gets more rights afterwards.
func (k *Keeper) Close() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.closed = true
	for _, d := range k.doors {
		if d.starting != nil {
			d.starting.cancel()
		}
		for s := range d.live {
			d.drop(s)
		}
	}
}
