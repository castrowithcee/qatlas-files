package ssh

import (
	"cmp"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const pipeFolder = `\\.\pipe\`

// ownAgent is the ssh-agent that ssh uses by itself, which is the service of Windows.
func ownAgent() string { return cmp.Or(os.Getenv("SSH_AUTH_SOCK"), pipeFolder+"openssh-ssh-agent") }

// agentPath is where the agent of the login base listens.
func agentPath(base string) string {
	return pipeFolder + "qfiles-agent-" + filepath.Base(filepath.Dir(base)) + "-" + filepath.Base(base)
}

// busyDelay is how long an agent that serves someone else gets.
const busyDelay = 2 * time.Second

// DialAgent connects to an ssh-agent, at a pipe or a socket. At a pipe it learns who connects but cannot act as that
// user.
func DialAgent(ctx context.Context, path string) (io.ReadWriteCloser, error) {
	if !strings.HasPrefix(strings.ToLower(filepath.FromSlash(path)), pipeFolder) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	for end := time.Now().Add(busyDelay); ; {
		h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
			windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
		if err == nil {
			return os.NewFile(uintptr(h), path), nil
		}
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) || time.Now().After(end) {
			return nil, &os.PathError{Op: "open", Path: path, Err: err}
		}
		select {
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// ours is true, because Windows lets only this user open the pipe.
func ours(net.Conn) bool { return true }

// pipes listens at a named pipe. The one of localipc takes only programs that know its protocol, which ssh does not.
type pipes struct {
	path    string
	rights  *windows.SecurityAttributes
	closing windows.Handle

	// accepting is held by the one call that waits.
	accepting sync.Mutex
	mu        sync.Mutex
	closed    bool
	// next is the pipe for the next client, 0 while a call waits at it.
	next windows.Handle
}

func listenAgent(path string) (net.Listener, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	rights, err := windows.SecurityDescriptorFromString("D:P(D;;GA;;;NU)(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return nil, err
	}
	p := &pipes{path: path, rights: &windows.SecurityAttributes{SecurityDescriptor: rights}}
	p.rights.Length = uint32(unsafe.Sizeof(*p.rights))
	// Being the first one shows that nobody else has taken the name.
	if p.next, err = p.make(windows.FILE_FLAG_FIRST_PIPE_INSTANCE); err != nil {
		return nil, err
	}
	if p.closing, err = windows.CreateEvent(nil, 1, 0, nil); err != nil {
		_ = windows.CloseHandle(p.next)
		return nil, err
	}
	return p, nil
}

func (p *pipes) make(flags uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(p.path)
	if err != nil {
		return 0, err
	}
	const size = 64 << 10
	return windows.CreateNamedPipe(name, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_OVERLAPPED|flags,
		windows.PIPE_TYPE_BYTE|windows.PIPE_READMODE_BYTE|windows.PIPE_WAIT|windows.PIPE_REJECT_REMOTE_CLIENTS,
		windows.PIPE_UNLIMITED_INSTANCES, size, size, 0, p.rights)
}

func (p *pipes) Accept() (net.Conn, error) {
	p.accepting.Lock()
	defer p.accepting.Unlock()
	p.mu.Lock()
	h := p.next
	p.next = 0
	closed := p.closed
	p.mu.Unlock()
	if closed || h == 0 {
		return nil, net.ErrClosed
	}
	if err := p.client(h); err != nil {
		_ = windows.CloseHandle(h)
		return nil, err
	}
	next, err := p.make(0)
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil || p.closed {
		_ = windows.CloseHandle(h)
		if err == nil {
			_ = windows.CloseHandle(next)
		}
		return nil, net.ErrClosed
	}
	p.next = next
	return pipe{os.NewFile(uintptr(h), p.path)}, nil
}

// client waits until someone has opened the pipe or Close is called.
func (p *pipes) client(h windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	waiting := &windows.Overlapped{HEvent: event}
	err = windows.ConnectNamedPipe(h, waiting)
	if err == nil || errors.Is(err, windows.ERROR_PIPE_CONNECTED) || errors.Is(err, windows.ERROR_NO_DATA) {
		return nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return err
	}
	which, err := windows.WaitForMultipleObjects([]windows.Handle{event, p.closing}, false, windows.INFINITE)
	if err != nil || which != windows.WAIT_OBJECT_0 {
		_ = windows.CancelIoEx(h, waiting)
	}
	var n uint32
	// Also after a cancellation the system writes into waiting until this returns.
	if done := windows.GetOverlappedResult(h, waiting, &n, true); err == nil && which == windows.WAIT_OBJECT_0 {
		return done
	}
	return net.ErrClosed
}

func (p *pipes) Close() error {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil
	}
	p.closed = true
	if p.next != 0 {
		_ = windows.CloseHandle(p.next)
		p.next = 0
	}
	p.mu.Unlock()
	_ = windows.SetEvent(p.closing)
	p.accepting.Lock()
	defer p.accepting.Unlock()
	return windows.CloseHandle(p.closing)
}

func (p *pipes) Addr() net.Addr { return pipeName(p.path) }

type pipeName string

func (pipeName) Network() string  { return "pipe" }
func (n pipeName) String() string { return string(n) }

// pipe is a client of pipes.
type pipe struct{ *os.File }

func (p pipe) LocalAddr() net.Addr  { return pipeName(p.Name()) }
func (p pipe) RemoteAddr() net.Addr { return pipeName(p.Name()) }
