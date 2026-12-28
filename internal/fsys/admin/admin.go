// Package admin reaches the files of this device with the full rights of an administrator on Windows, after the person
// has agreed in the window that Windows shows for that.
//
// Windows gives these rights to a process and not to a call. Open therefore starts the running program once more, and that
// process does nothing but answer the calls of package wire with package local. It has no interface, runs no command, makes
// no channel of its own and reads neither a configuration nor a variable. It ends with the connection, with the process that
// started it and by itself once the time that came with the start is over and no call runs any more.
//
// All of that happens while this package is initialized, so that main and every package that needs more than this one never
// start there. Package first has emptied the environment even before that.
//
// The person may agree with another account, which an account that is no administrator has to, and Windows itself takes one of
// its own where its administrator protection is on. The process with more rights then runs as that user, and so does all
// that it does with files. Nothing here takes the two for the same user.
//
// # How both find each other
//
// The process that asks, which has the usual rights, makes a named pipe with a random name that only administrators can open.
// The pipe has a single end, so nobody can add another one to the name, and takes nobody from the network. That process starts
// the other one with the name, its own process number and start time, its user and the number of a handle. None of these is a
// secret. The secret lies in a pipe without a name behind that handle, and only who may take handles from the process that asks
// can get it. Before the start that process leaves this right to administrators and the system alone, so the process with more
// rights fetches the secret, and no program with the usual rights does, whoever its user is. Each end then proves to the other
// that it knows the secret, without sending it.
//
// Before that each end has Windows say who the other one is. Both want the same program file and the very process:
//
//   - The one that asks holds the handle that the window gave it, and takes only that process from the pipe. It also wants its
//     token to have all rights of an administrator. Which user has them does not matter, since that is the choice of the person.
//   - The other one knows only a number at first, which belongs to somebody else if the one that asked has ended while the
//     window was open. It therefore opens that process, compares its start time and holds it from then on. This process has to
//     be the one that made the pipe, and the pipe has to belong to the user of the start, which only that user and
//     administrators can bring about.
//
// Whatever cannot be looked at is refused. The user that asks may look at the process with more rights and at its token and
// wait for its end, and no more than that.
//
// # What this keeps out
//
// All of this holds for programs that do not control the qfiles that asks, see below.
//
//   - Other programs without more rights, of the user that asks, of the administrator that agreed or of anybody else: they
//     cannot open the pipe, take the handles of either process, read the secret or put themselves in the place of either end.
//     Those of the user that asks can keep the two from meeting, which only means that there are no more rights.
//   - The network, which the pipe does not take.
//   - A program file that is replaced: it is held from the look at it until both have met, and a process whose own file has
//     been replaced starts nothing.
//
// # What it cannot keep out
//
//   - Administrators and the system, which have these rights already.
//   - A program of the same user that controls the qfiles that asks: by a handle it had before, by its threads, by a file put
//     in the place of the program before it starts, or by keys sent to its terminal. It gets these rights with it, as it does
//     with sudo on other systems. Windows does not part programs of one user from each other. Where another account agrees,
//     that one trusts the user that asks, and everybody who may write to the folder of the program. The threads stay open because Go starts new ones at any time, and Windows gives each the
//     access list that the files and programs of this process get as well.
//   - A program of the same user that shows the window itself. Whoever agrees there without having asked for anything gives
//     the rights away, with or without qfiles.
package admin

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys/admin/first"
)

// The reasons why there are no more rights; test for them with errors.Is.
var (
	// ErrElevated means that this process has all rights of an administrator already.
	ErrElevated = errors.New("these rights are there already")
	// ErrNotAdmin means that the process has started without the rights of an administrator, such as where Windows does not
	// ask for them at all.
	ErrNotAdmin = errors.New("the account that agreed has no administrator rights")
	// ErrNoWindow means that Windows has no place for the window, such as in a session over SSH.
	ErrNoWindow = errors.New("Windows cannot show its window here")
	// ErrDeclined means that the person said no in the window.
	ErrDeclined = errors.New("declined in the window of Windows")
	// ErrNoProgram means that the account that agreed does not see the program file as this one does, such as one on a drive
	// in the network.
	ErrNoProgram = errors.New("the account that agreed cannot open the program file")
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

// invitation is what the process with more rights gets as its arguments. Everybody may read it.
type invitation struct {
	// name is the random part of the name of the pipe.
	name string
	// pid is the process that asks, and born when it started, since Windows gives the number of an ended process to another
	// one. user is the SID of its user, and key its handle with the secret.
	pid  uint32
	born int64
	user string
	key  uint32
}

func (i invitation) args() []string {
	return []string{first.Mark, i.name, strconv.FormatUint(uint64(i.pid), 10), strconv.FormatInt(i.born, 10), i.user, strconv.FormatUint(uint64(i.key), 10)}
}

var errInvitation = errors.New("this is for qfiles alone")

func invited(args []string) (invitation, error) {
	// The name becomes a part of a path, so it holds no more than rand.Text gives.
	other := func(r rune) bool { return (r < 'A' || r > 'Z') && (r < '2' || r > '7') }
	if len(args) != 6 || args[0] != first.Mark || args[1] == "" || strings.ContainsFunc(args[1], other) || args[4] == "" {
		return invitation{}, errInvitation
	}
	pid, pidErr := strconv.ParseUint(args[2], 10, 32)
	born, bornErr := strconv.ParseInt(args[3], 10, 64)
	// Windows uses no more than 32 bits of a handle.
	key, keyErr := strconv.ParseUint(args[5], 10, 31)
	if pidErr != nil || bornErr != nil || keyErr != nil || pid == 0 || born <= 0 || key == 0 {
		return invitation{}, errInvitation
	}
	return invitation{name: args[1], pid: uint32(pid), born: born, user: args[4], key: uint32(key)}, nil
}
