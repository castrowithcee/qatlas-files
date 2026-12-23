package admin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pipeBuffer = 64 << 10
	// clientAccess does not hold the right to make another end of the pipe, which GENERIC_WRITE has.
	clientAccess = windows.FILE_READ_DATA | windows.FILE_WRITE_DATA | windows.FILE_READ_ATTRIBUTES | windows.READ_CONTROL | windows.SYNCHRONIZE
)

func pipePath(name string) string { return `\\.\pipe\qfiles-admin-` + name }

// channel is the only end of the pipe that waits for the process with more rights.
type channel struct {
	name string
	pipe windows.Handle
	// connecting is a part of this value since Windows writes to it while the stack of a goroutine may move.
	connecting windows.Overlapped
}

// newChannel makes the pipe name for user, who is the one of this process. Only administrators can open it: the entry for the
// owner takes from the other programs of user the right to change that.
func newChannel(name, user string) (*channel, error) {
	sd, err := windows.SecurityDescriptorFromString(fmt.Sprintf("O:%sD:P(D;;GA;;;NU)(A;;%#x;;;BA)(A;;RC;;;OW)", user, clientAccess))
	if err != nil {
		return nil, err
	}
	at, err := windows.UTF16PtrFromString(pipePath(name))
	if err != nil {
		return nil, err
	}
	const (
		flags = windows.PIPE_ACCESS_DUPLEX | windows.FILE_FLAG_OVERLAPPED | windows.FILE_FLAG_FIRST_PIPE_INSTANCE
		mode  = windows.PIPE_TYPE_BYTE | windows.PIPE_READMODE_BYTE | windows.PIPE_WAIT | windows.PIPE_REJECT_REMOTE_CLIENTS
	)
	access := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), SecurityDescriptor: sd}
	pipe, err := windows.CreateNamedPipe(at, flags, mode, 1, pipeBuffer, pipeBuffer, 0, &access)
	if err != nil {
		return nil, fmt.Errorf("the pipe: %w", err)
	}
	return &channel{name: name, pipe: pipe}, nil
}

// accept waits for the process pid, which the caller holds open, and sends everybody else away without a word.
func (c *channel) accept(ctx context.Context, pid uint32) error {
	for {
		if err := c.wait(ctx); err != nil {
			return err
		}
		var peer uint32
		if err := windows.GetNamedPipeClientProcessId(c.pipe, &peer); err == nil && peer == pid {
			return nil
		}
		if err := windows.DisconnectNamedPipe(c.pipe); err != nil {
			return err
		}
	}
}

// wait returns once somebody has connected, who may be gone again.
func (c *channel) wait(ctx context.Context) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(event) }()
	c.connecting = windows.Overlapped{HEvent: event}
	err = windows.ConnectNamedPipe(c.pipe, &c.connecting)
	switch {
	case err == nil, errors.Is(err, windows.ERROR_PIPE_CONNECTED), errors.Is(err, windows.ERROR_NO_DATA):
		return nil
	case !errors.Is(err, windows.ERROR_IO_PENDING):
		return err
	}
	var n uint32
	if waitFor(ctx, event) {
		return windows.GetOverlappedResult(c.pipe, &c.connecting, &n, true)
	}
	// Windows must be done with the memory before anybody uses it again.
	_ = windows.CancelIoEx(c.pipe, &c.connecting)
	_ = windows.GetOverlappedResult(c.pipe, &c.connecting, &n, true)
	return context.Cause(ctx)
}

// conn is the connection to who has come. It takes the pipe over.
func (c *channel) conn() *os.File {
	pipe := c.pipe
	c.pipe = 0
	return os.NewFile(uintptr(pipe), pipePath(c.name))
}

func (c *channel) close() {
	if c.pipe != 0 {
		_ = windows.CloseHandle(c.pipe)
		c.pipe = 0
	}
}

// dial opens the other end of the pipe name. Whoever made it learns who this process is, but cannot act in its name.
func dial(ctx context.Context, name string) (windows.Handle, error) {
	at, err := windows.UTF16PtrFromString(pipePath(name))
	if err != nil {
		return 0, err
	}
	for {
		pipe, err := windows.CreateFile(at, clientAccess, 0, nil, windows.OPEN_EXISTING,
			windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
		if err == nil {
			if kind, err := windows.GetFileType(pipe); err != nil || kind != windows.FILE_TYPE_PIPE {
				_ = windows.CloseHandle(pipe)
				return 0, errors.Join(errors.New("there is no pipe of this name"), err)
			}
			return pipe, nil
		}
		// Somebody else may be there until the other end has sent it away.
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return 0, fmt.Errorf("the pipe: %w", err)
		}
		select {
		case <-ctx.Done():
			return 0, fmt.Errorf("the pipe: %w", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
}
