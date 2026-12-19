// Package admin reaches the files of this device with the full rights of an administrator on Windows, after the person
// has agreed in the window that Windows shows for that.
//
// Windows gives these rights to a process and not to a call. Open therefore starts the running program once more, and that
// process does nothing but answer the calls of package wire with package local. It has no interface, runs no command, makes
// no channel of its own and reads neither a configuration nor a variable of qfiles. It ends with the connection, with the
// process that started it and by itself once the time that came with the start is over and no call runs any more.
//
// # How both find each other
//
// The process that asks, which has the usual rights, listens on a named pipe with a random name that only its user can
// open and that takes nobody from the network. It starts the other one with that name, its own process number, its user and
// the number of a handle. None of these is a secret. The secret lies in a pipe without a name behind that handle, and only
// who may take handles from the process that asks can get it. Before the start that process leaves this right to
// administrators and the system alone, so the process with more rights fetches the secret and no program with the usual
// rights of the same user does. Each end then proves to the other that it knows the secret, without sending it.
//
// Beside that each end has Windows say who the other one is, and wants the same user, the same program file and the very
// process: the one that the window has started and the one that asked for it. Both are held by a handle, so that nobody
// else can get their number meanwhile. Whatever cannot be looked at is refused. After the right process has come nobody
// else can connect.
//
// # What this keeps out
//
//   - Other programs of the same user without more rights: they neither reach the channel of a running process, nor can they
//     take its handles, read the secret or put themselves in the place of either end. They can keep the two from meeting,
//     which only means that there are no more rights.
//   - Other users without more rights, and the network: they cannot open the pipe.
//   - A program file that is replaced: it is held from the look at it until both have met, and a process whose own file has
//     been replaced starts nothing.
//
// # What it cannot keep out
//
//   - Administrators and the system, which have these rights already.
//   - A program of the same user that controls this one: by a handle it had before, by its threads, by a file put in the
//     place of the program before it starts, or by keys sent to its terminal. Windows does not part programs of one user
//     from each other, and Microsoft calls its window no such border either.
//   - A program of the same user that shows the window itself. Whoever agrees there without having asked for anything gives
//     the rights away, with or without qfiles.
package admin

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// The reasons why there are no more rights; test for them with errors.Is.
var (
	// ErrElevated means that this process has all rights of an administrator already.
	ErrElevated = errors.New("these rights are there already")
	// ErrNotAdmin means that the account is no administrator. In the window only another account could agree, and that is
	// somebody else.
	ErrNotAdmin = errors.New("the account is no administrator")
	// ErrNoWindow means that Windows has no place for the window, such as in a session over SSH.
	ErrNoWindow = errors.New("Windows cannot show its window here")
	// ErrDeclined means that the person said no in the window.
	ErrDeclined = errors.New("declined in the window of Windows")
	// ErrOtherUser means that the person agreed with another account. Windows itself takes another one where its
	// administrator protection is on.
	ErrOtherUser = errors.New("another account agreed")
	// ErrTimeout means that nobody answered the window, or that the process did not come.
	ErrTimeout = errors.New("no answer in time")
	// ErrFailed is every other failure.
	ErrFailed = errors.New("the process with administrator rights did not start")
)

func failed(err error) error { return fmt.Errorf("%w: %w", ErrFailed, err) }

// windowTime is how long the person may take. Windows closes its window earlier by itself.
const windowTime = 5 * time.Minute

// meetTime is how long both processes may take to find each other. It is a variable for the tests.
var meetTime = 30 * time.Second

// mark is the first argument of the process with more rights. No help names it, since a person has no use for it.
const mark = "--files-for-qfiles"

// invitation is what the process with more rights gets as its arguments. Everybody may read it.
type invitation struct {
	// name is the random part of the name of the pipe.
	name string
	// pid is the process that asks, user the SID of its user, and key its handle with the secret.
	pid  uint32
	user string
	key  uint32
}

func (i invitation) args() []string {
	return []string{mark, i.name, strconv.FormatUint(uint64(i.pid), 10), i.user, strconv.FormatUint(uint64(i.key), 10)}
}

var errInvitation = errors.New("this is for qfiles alone")

func invited(args []string) (invitation, error) {
	if len(args) != 5 || args[0] != mark || args[1] == "" || args[3] == "" {
		return invitation{}, errInvitation
	}
	pid, err := strconv.ParseUint(args[2], 10, 32)
	if err != nil || pid == 0 {
		return invitation{}, errInvitation
	}
	// Windows uses no more than 32 bits of a handle.
	key, err := strconv.ParseUint(args[4], 10, 31)
	if err != nil || key == 0 {
		return invitation{}, errInvitation
	}
	return invitation{name: args[1], pid: uint32(pid), user: args[3], key: uint32(key)}, nil
}
