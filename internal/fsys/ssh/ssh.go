// Package ssh keeps one connection per host that everything in qfiles shares.
//
// It runs the ssh of this device, so its configuration, jump hosts, hardware keys and known hosts apply as they do
// for a person who types "ssh <name>". One ssh per host logs in and listens on a private socket; every later
// session goes through that socket without another login. What ssh asks meanwhile goes to the Asker of the Pool,
// because ssh starts this program as its SSH_ASKPASS; see Helping.
//
// The ssh of Windows cannot share a connection. There every session is an ssh that logs in itself, and sessions for
// commands serve one command after another, so that few logins do. An ssh with the terminal of qfiles asks there.
//
// An answer is never stored and passes only through a private socket and the pipe to ssh. What ssh or the host say
// is untrusted text.
package ssh

import (
	"context"
	"errors"
	"fmt"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// QuestionKind is what a Question wants.
type QuestionKind int

const (
	// Secret wants text that is never shown: a password, a passphrase, a PIN or a code.
	Secret QuestionKind = iota
	// Trust wants a yes before ssh remembers the key of a new host. Text holds the fingerprint.
	Trust
	// Confirm wants any other yes or no.
	Confirm
	// Notice wants something done elsewhere, such as a touch of a security key. Its answer means nothing.
	Notice
)

// Question is what ssh asks during a login.
type Question struct {
	// Host is the host of the connection. With a jump host the question may be about that one; Text names it.
	Host string
	Kind QuestionKind
	// Text is the question as ssh writes it.
	Text string
	// Again says that the same question came before in this login, so the last answer was wrong.
	Again bool
	// More says that the host is connected, and another session asks because each logs in itself.
	More bool
}

// Asker puts q to the person and returns the text for a Secret, which the login overwrites after use. Without an error
// the answer to Trust and Confirm is yes. An error is a no, which ends the login except after Confirm and Notice. With
// fsys.ErrUnasked it ends after a Notice as well, since nobody has seen that. ctx ends when ssh stops waiting.
type Asker func(ctx context.Context, q Question) ([]byte, error)

// State is the state of the connection to a host.
type State int

const (
	// Disconnected is also the state of a host nobody has connected to yet.
	Disconnected State = iota
	Connecting
	Connected
)

// The reasons for a connection that fails or ends; test for them with errors.Is.
var (
	// ErrNoProgram means that this device has no ssh.
	ErrNoProgram = errors.New("ssh is not installed")
	// ErrOldProgram means that the ssh of this device cannot ask through this program.
	ErrOldProgram = errors.New("ssh is too old")
	// ErrKeyChanged means that the host shows another key than the known one.
	ErrKeyChanged = errors.New("the key of the host has changed")
	// ErrDeclined means that the person answered no or closed the question.
	ErrDeclined = errors.New("login cancelled")
	// ErrLogin means that the host refused every way to log in.
	ErrLogin = errors.New("login refused")
	// ErrConnect is every other failure to connect.
	ErrConnect = errors.New("cannot connect")
	// ErrClosed means that the Pool is closed.
	ErrClosed = errors.New("qfiles is closing")
)

// Error says why there is no connection to Host.
type Error struct {
	Host string
	// Kind is one of the errors above, fsys.ErrDisconnected for a connection that ended, or fsys.ErrUnasked.
	Kind error
	// Detail is what ssh said last, empty where Kind says it all.
	Detail string
}

func (e *Error) Error() string {
	text := fmt.Sprintf("%s: %v", e.Host, e.Kind)
	if e.Detail != "" {
		text += fmt.Sprintf(": %q", e.Detail)
	}
	return text
}

func (e *Error) Unwrap() error { return e.Kind }

// CheckHost refuses what is no host in a Location, above all what ssh would take for an option.
func CheckHost(host string) error {
	if got, err := fsys.ParseLocation(fsys.Location{Host: host}.String()); err != nil || got.Host != host || host == "" {
		return fmt.Errorf("%w: host %q", fsys.ErrInvalid, host)
	}
	return nil
}
