package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys/admin/first"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
)

// The exit codes of the process with more rights.
const (
	codeFailed    = 1
	codeNotAdmin  = 3
	codeNoProgram = 4
)

func init() {
	if len(os.Args) > 0 && first.Marked(os.Args[1:]) {
		os.Exit(answer(os.Args[1:], os.Stderr))
	}
}

// answer serves the process that started this one and returns the exit code. It writes the reason of a failure to said,
// which nobody sees but a test.
func answer(args []string, said io.Writer) int {
	err := serve(args, said)
	if err == nil {
		return 0
	}
	_, _ = fmt.Fprintln(said, "qfiles:", err)
	switch {
	case errors.Is(err, ErrNotAdmin):
		return codeNotAdmin
	case errors.Is(err, errProgram):
		return codeNoProgram
	}
	return codeFailed
}

func serve(args []string, said io.Writer) error {
	i, err := invited(args)
	if err != nil {
		return err
	}
	if err := withdraw(); err != nil {
		return err
	}
	if err := isAdmin(windows.GetCurrentProcessToken()); err != nil {
		return err
	}
	// The access lists below take this text, so it must be a user and nothing else.
	user, err := windows.StringToSid(i.user)
	if err != nil {
		return errInvitation
	}
	i.user = user.String()
	// No step below may hold up the end, whatever the other side does.
	late := time.AfterFunc(meetTime, func() { os.Exit(codeFailed) })
	defer late.Stop()
	if err := restrict(i.user, whoAccess); err != nil {
		return err
	}
	if err := showToken(i.user); err != nil {
		// The process that asks refuses this one if it cannot read it.
		_, _ = fmt.Fprintln(said, "qfiles: the rights may stay unknown:", err)
	}
	parent, err := i.asker()
	if err != nil {
		return fmt.Errorf("the process that asked: %w", err)
	}
	defer func() { _ = windows.CloseHandle(parent) }()
	conn, err := i.connect(parent)
	if err != nil {
		return err
	}
	late.Stop()

	ctx, end := context.WithCancel(context.Background())
	defer end()
	go func() {
		_, _ = windows.WaitForSingleObject(parent, windows.INFINITE)
		end()
	}()
	// Every reason for the end is a good one here. What the system still holds up then ends with this process.
	if err := wire.Serve(ctx, conn, local.New()); errors.Is(err, wire.ErrMessage) {
		return err
	}
	return nil
}

var errGone = errors.New("it has ended, and another one has its number")

// asker opens the process that asked, and no other one that has got its number meanwhile.
func (i invitation) asker() (windows.Handle, error) {
	parent, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE|whoAccess, false, i.pid)
	if err != nil {
		return 0, err
	}
	born, err := startOf(parent)
	if err == nil && born != i.born {
		err = errGone
	}
	if err != nil {
		_ = windows.CloseHandle(parent)
		return 0, err
	}
	return parent, nil
}

// startOf is when a process started, as exactly as Windows knows it.
func startOf(process windows.Handle) (int64, error) {
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(process, &created, &exited, &kernel, &user); err != nil {
		return 0, err
	}
	return created.Nanoseconds(), nil
}

// withdraw cuts this process off from where it was started: its folder, the libraries there and its console. Package first
// has taken the environment, and the two variables that the calls below need come from Windows itself.
func withdraw() error {
	if err := windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32); err != nil {
		return err
	}
	directory, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	if err := os.Chdir(directory); err != nil {
		return err
	}
	_, _, _ = freeConsole.Call() // It fails where there is none.
	root, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return err
	}
	if err := os.Setenv("SystemRoot", root); err != nil {
		return err
	}
	// Only Home needs it, which nobody asks this process for.
	if token, err := windows.OpenCurrentProcessToken(); err == nil {
		if home, err := token.GetUserProfileDirectory(); err == nil {
			_ = os.Setenv("USERPROFILE", home)
		}
		_ = token.Close()
	}
	return nil
}

// connect goes to the process that asked, which parent keeps from ending unnoticed, and proves that it is the right one.
func (i invitation) connect(parent windows.Handle) (conn io.ReadWriteCloser, err error) {
	// Whoever starts this process chooses the handle as well, so the program comes first.
	if err := sameProgram(parent); err != nil {
		return nil, err
	}
	secret, err := takeSecret(parent, windows.Handle(i.key))
	if err != nil {
		return nil, fmt.Errorf("the secret: %w", err)
	}
	defer clear(secret)
	ctx, cancel := context.WithTimeoutCause(context.Background(), meetTime, ErrTimeout)
	defer cancel()
	pipe, err := dial(ctx, i.name)
	if err != nil {
		return nil, err
	}
	if err := i.checkAsker(pipe, parent); err != nil {
		_ = windows.CloseHandle(pipe)
		return nil, err
	}
	c := os.NewFile(uintptr(pipe), pipePath(i.name))
	stop := context.AfterFunc(ctx, func() { _ = c.Close() })
	if err := proveAsServer(c, secret); err != nil || !stop() {
		_ = c.Close()
		return nil, errors.Join(err, context.Cause(ctx))
	}
	return c, nil
}

// takeSecret reads what keep has left in the process parent.
func takeSecret(parent, key windows.Handle) ([]byte, error) {
	var own windows.Handle
	if err := windows.DuplicateHandle(parent, key, windows.CurrentProcess(), &own, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return nil, err
	}
	defer func() { _ = windows.CloseHandle(own) }()
	if kind, err := windows.GetFileType(own); err != nil || kind != windows.FILE_TYPE_PIPE {
		return nil, errors.Join(errors.New("there is none"), err)
	}
	secret := make([]byte, secretSize)
	var n uint32
	if err := windows.ReadFile(own, secret, &n, nil); err != nil {
		return nil, err
	}
	if int(n) != len(secret) {
		clear(secret)
		return nil, errors.New("there is only a part of it")
	}
	return secret, nil
}
