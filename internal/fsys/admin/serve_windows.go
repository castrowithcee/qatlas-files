package admin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-kit/localipc"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
)

// The exit codes of the process with more rights.
const (
	codeFailed    = 1
	codeOtherUser = 3
)

// Serving reports whether this process was started by Open. It then only calls Serve, before it does anything else.
func Serving(args []string) bool { return len(args) > 0 && args[0] == mark }

// Serve answers the calls of the process that started this one and returns the exit code. It writes the reason of a
// failure to said, which nobody sees but a test.
func Serve(args []string, said io.Writer) int {
	err := serve(args, said)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrOtherUser):
		_, _ = fmt.Fprintln(said, err)
		return codeOtherUser
	}
	_, _ = fmt.Fprintln(said, "qfiles:", err)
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
	user, err := ownUser()
	if err != nil {
		return err
	}
	if user.String() != i.user {
		return ErrOtherUser
	}
	if !windows.GetCurrentProcessToken().IsElevated() {
		return errors.New("there are no more rights than before")
	}
	// No step below may hold up the end, whatever the other side does.
	late := time.AfterFunc(meetTime, func() { os.Exit(codeFailed) })
	defer late.Stop()
	if err := restrict(whoAccess); err != nil {
		return err
	}
	if err := showUser(); err != nil {
		// The process that asks refuses this one if it cannot read it.
		_, _ = fmt.Fprintln(said, "qfiles: the user may stay unknown:", err)
	}
	parent, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE|whoAccess, false, i.pid)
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
	// Every reason for the end is a good one here.
	if err := wire.Serve(ctx, conn, local.New()); errors.Is(err, wire.ErrMessage) {
		return err
	}
	return nil
}

// withdraw cuts this process off from where it was started: its folder, the libraries there and its console.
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
	return nil
}

// connect goes to the process that asked, which parent keeps from ending unnoticed, and proves that it is the right one.
func (i invitation) connect(parent windows.Handle) (conn io.ReadWriteCloser, err error) {
	secret, err := takeSecret(parent, windows.Handle(i.key))
	if err != nil {
		return nil, fmt.Errorf("the secret: %w", err)
	}
	defer clear(secret)
	ctx, cancel := context.WithTimeout(context.Background(), meetTime)
	defer cancel()
	c, err := endpoint(i.name).DialWith(ctx, localipc.DialOptions{CrossVersion: &localipc.CrossVersion{Secret: secret}})
	if err != nil {
		return nil, err
	}
	if err := check(c, i.pid); err != nil {
		_ = c.Close()
		return nil, err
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
	secret := make([]byte, localipc.MinSecretSize)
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
