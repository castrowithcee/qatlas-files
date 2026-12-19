package admin

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-kit/localipc"

	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
)

// Open asks the person in the window of Windows and returns the way to the files with the rights of an administrator. It
// fails with one of the errors of this package or that of ctx. The process ends once the Client closes and, unless
// limit is 0, by itself when that time is over and no call runs any more.
//
// The window cannot be closed from here. Where ctx ends earlier it stays, and an answer then has no effect.
func Open(ctx context.Context, limit time.Duration) (*wire.Client, error) {
	if err := Available(); err != nil {
		return nil, err
	}
	return open(ctx, limit, askWindows)
}

func open(ctx context.Context, limit time.Duration, launch launcher) (*wire.Client, error) {
	o, err := newOffer()
	if err != nil {
		return nil, failed(err)
	}
	defer o.close()
	if err := o.launch(ctx, launch); err != nil {
		return nil, err
	}
	conn, err := o.meet(ctx)
	if err != nil {
		return nil, err
	}
	greeting, cancel := context.WithTimeoutCause(ctx, meetTime, ErrTimeout)
	defer cancel()
	client, err := wire.New(greeting, conn, limit)
	switch {
	case err == nil:
		return client, nil
	case greeting.Err() != nil:
		return nil, context.Cause(greeting)
	}
	return nil, failed(err)
}

// offer is all that waits for the process with more rights.
type offer struct {
	invitation
	program string
	// file is open so that nobody replaces or renames it.
	file windows.Handle
	// keyEnd is where the secret can be read once.
	keyEnd   windows.Handle
	listener net.Listener
	// answer brings the process once the person has answered. It is nil before the question and after the answer.
	answer <-chan launched
	// process is the one with more rights, 0 where there is none, and met says that it has come.
	process windows.Handle
	met     bool
}

// launched is what a launcher returns.
type launched struct {
	process windows.Handle
	err     error
}

func newOffer() (_ *offer, err error) {
	o := &offer{}
	defer func() {
		if err != nil {
			o.close()
		}
	}()
	// Before there is anything to take from this process.
	if err := restrict(askerAccess); err != nil {
		return nil, err
	}
	if err := o.holdProgram(); err != nil {
		return nil, err
	}
	user, err := ownUser()
	if err != nil {
		return nil, err
	}
	secret := make([]byte, localipc.MinSecretSize)
	defer clear(secret)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	if o.keyEnd, err = keep(secret); err != nil {
		return nil, err
	}
	born, err := startOf(windows.CurrentProcess())
	if err != nil {
		return nil, err
	}
	o.invitation = invitation{name: rand.Text(), pid: windows.GetCurrentProcessId(), born: born, user: user.String(), key: uint32(o.keyEnd)}
	o.listener, err = endpoint(o.name).ListenWith(localipc.ListenOptions{CrossVersion: &localipc.CrossVersion{Secret: secret}})
	return o, err
}

func endpoint(name string) localipc.Endpoint {
	return localipc.Endpoint{PipePrefix: "qfiles-admin-", SocketBase: name, ErrorName: "channel for administrator rights"}
}

// keep puts secret into a pipe without a name and returns the end to read it from.
func keep(secret []byte) (windows.Handle, error) {
	var r, w windows.Handle
	if err := windows.CreatePipe(&r, &w, nil, 0); err != nil {
		return 0, err
	}
	var n uint32
	err := windows.WriteFile(w, secret, &n, nil)
	_ = windows.CloseHandle(w)
	if err == nil && int(n) != len(secret) {
		err = errors.New("the secret does not fit")
	}
	if err != nil {
		_ = windows.CloseHandle(r)
		return 0, err
	}
	return r, nil
}

// holdProgram finds the file this process runs from and keeps it as it is.
func (o *offer) holdProgram() error {
	path, _, err := localipc.ProgramReplaced()
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Others may only read it as long as this is open.
	file, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return err
	}
	o.file, o.program = file, path
	// Only now the answer stays true.
	_, replaced, err := localipc.ProgramReplaced()
	if err == nil && replaced {
		err = localipc.ErrProgramReplaced
	}
	return err
}

// close gives everything back. A process that nobody waits for any more may still come for the secret, as long as the window
// is open and after it. Until that one has ended its arguments keep their meaning: the number of the handle does not become
// that of something else, and the file is still the same.
func (o *offer) close() {
	if o.listener != nil {
		_ = o.listener.Close()
	}
	if o.met || o.answer == nil && o.process == 0 {
		o.release()
		return
	}
	go func() {
		if o.answer != nil {
			o.process = (<-o.answer).process
		}
		if o.process != 0 {
			_, _ = windows.WaitForSingleObject(o.process, uint32(2*meetTime/time.Millisecond))
		}
		o.release()
	}()
}

func (o *offer) release() {
	for _, h := range []windows.Handle{o.file, o.keyEnd, o.process} {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
	}
}

// launch waits for the answer of the person. A process that comes after the end of ctx finds nobody and ends.
func (o *offer) launch(ctx context.Context, start launcher) error {
	answer := make(chan launched, 1)
	o.answer = answer
	go func() {
		process, err := start(o.program, o.args())
		answer <- launched{process, err}
	}()
	waiting, cancel := context.WithTimeoutCause(ctx, windowTime, ErrTimeout)
	defer cancel()
	select {
	case r := <-answer:
		o.answer, o.process = nil, r.process
		return r.err
	case <-waiting.Done():
		return context.Cause(waiting)
	}
}

// meet waits until the process connects and proves who it is. Nobody else can connect afterwards.
func (o *offer) meet(ctx context.Context) (net.Conn, error) {
	pid, err := windows.GetProcessId(o.process)
	if err != nil {
		return nil, failed(err)
	}
	ctx, end := context.WithCancelCause(ctx)
	var watching sync.WaitGroup
	defer watching.Wait()
	defer end(nil)
	late := time.AfterFunc(meetTime, func() { end(ErrTimeout) })
	defer late.Stop()
	watching.Go(func() {
		if waitFor(ctx, o.process) {
			end(reasonOf(o.process))
		}
	})
	defer context.AfterFunc(ctx, func() { _ = o.listener.Close() })()
	for {
		conn, err := o.listener.Accept()
		if err == nil {
			if err = check(conn, pid); err == nil {
				o.met = true
				return conn, o.listener.Close()
			}
			_ = conn.Close()
		}
		var peer *localipc.PeerError
		switch {
		case ctx.Err() != nil:
			return nil, context.Cause(ctx)
		case !errors.As(err, &peer) || peer.PID == int(pid):
			return nil, failed(err)
		}
		// Somebody else was there, which must not keep the right one out.
	}
}

var errOther = errors.New("it is another process")

// check is for both ends: the process at the other end is the one with the number pid, which the caller holds open, and
// runs the program of this one as the same user.
func check(conn net.Conn, pid uint32) error {
	if err := localipc.VerifyPeer(conn); err != nil {
		return err
	}
	peer, err := localipc.PeerPID(conn)
	if err == nil && peer != int(pid) {
		err = errOther
	}
	if err != nil {
		return &localipc.PeerError{PID: peer, Err: err}
	}
	return nil
}

// waitFor reports whether process ended before ctx did.
func waitFor(ctx context.Context, process windows.Handle) bool {
	for ctx.Err() == nil {
		switch event, err := windows.WaitForSingleObject(process, 50); {
		case err != nil:
			<-ctx.Done()
		case event == windows.WAIT_OBJECT_0:
			return true
		}
	}
	return false
}

// reasonOf is why a process has ended that should have connected. Only the text depends on what it says.
func reasonOf(process windows.Handle) error {
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil {
		return failed(err)
	}
	if code == codeOtherUser {
		return ErrOtherUser
	}
	return failed(fmt.Errorf("it ended with the code %d", code))
}
