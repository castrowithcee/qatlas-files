package wire

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const patient = 10 * time.Second

// service is a server in this process with its client.
type service struct {
	*Client
	// why is the result of Serve.
	why chan error
}

func serve(t *testing.T, files Files, limit time.Duration) service {
	t.Helper()
	here, there := net.Pipe()
	why := make(chan error, 1)
	go func() { why <- Serve(context.Background(), there, files) }()
	c, err := New(t.Context(), here, limit)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return service{c, why}
}

func (s service) ended(t *testing.T, want error) {
	t.Helper()
	select {
	case err := <-s.why:
		if !errors.Is(err, want) {
			t.Errorf("the server ended with %v, want %v", err, want)
		}
	case <-time.After(testwait.Scaled(patient)):
		t.Fatal("the server goes on")
	}
}

func TestContract(t *testing.T) {
	// Home must not be the real one.
	for _, name := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(name, t.TempDir())
	}
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		return fsystest.Target{
			FS: serve(t, local.New(), 0), Dir: fsys.ParsePath(t.TempDir()), Root: os.Geteuid() == 0, UTF8Only: runtime.GOOS == "darwin",
			Link: func(from, to string) error { return os.Link(fsys.Native("", from), fsys.Native("", to)) },
		}
	})
}

// TestContractInMemory has what takes long or cannot be had on this device: a huge folder and a full disk.
func TestContractInMemory(t *testing.T) {
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		f := memfs.New()
		return fsystest.Target{
			FS: serve(t, f, 0), Dir: memfs.HomeDir, Link: f.Link, Inode: f.Inode, SetFree: f.SetFree,
			Fill: func(dir string, n int) error {
				names := make([]string, n)
				for i := range names {
					names[i] = fmt.Sprintf("file-%06d", i)
				}
				return f.Fill(dir, names)
			},
		}
	})
}

func TestSecurity(t *testing.T) {
	f := memfs.New()
	f.Windows = true
	fsystest.Security(t, fsystest.Target{FS: serve(t, f, 0), Dir: memfs.HomeDir})
}

// TestNoCommands has a server that could run commands.
func TestNoCommands(t *testing.T) {
	f := memfs.New()
	ran := false
	f.Command = func(context.Context, fsys.Command) (int, error) { ran = true; return 0, nil }
	if !f.Can(fsys.CanRun) {
		t.Fatal("the files run no commands")
	}
	s := serve(t, f, 0)
	if _, err := s.Run(t.Context(), fsys.Command{Args: []string{"true"}}); !errors.Is(err, fsys.ErrUnsupported) || s.Can(fsys.CanRun) {
		t.Errorf("got %v", err)
	}
	// Every number of a call that this package does not use ends the connection.
	for n := range 256 {
		if handlers[call(n)] != nil {
			continue
		}
		raw := dial(t, f)
		raw.send(kindCall, 1, request{Call: call(n), Path: "true", To: "true", Asked: []string{"true"}})
		raw.refused(t)
	}
	if ran {
		t.Error("a command ran")
	}
	if len(handlers) != reflect.TypeFor[Files]().NumMethod()-1+4 {
		t.Errorf("%d calls for %d methods without Can and four for what is open", len(handlers), reflect.TypeFor[Files]().NumMethod())
	}
}

// raw is the client end of a server for messages that no Client sends.
type raw struct {
	*link
	why chan error
}

func dial(t *testing.T, files Files) raw {
	t.Helper()
	r := greeting(t, files)
	r.send(kindBegin, 0, begin{})
	if m, err := r.receive(); err != nil || m.kind != kindReady {
		t.Fatalf("got %+v, %v", m, err)
	}
	return r
}

func greeting(t *testing.T, files Files) raw {
	here, there := net.Pipe()
	r := raw{&link{conn: here}, make(chan error, 1)}
	go func() { r.why <- Serve(context.Background(), there, files) }()
	t.Cleanup(func() { _ = here.Close() })
	return r
}

func (r raw) refused(t *testing.T) {
	t.Helper()
	service{why: r.why}.ended(t, ErrMessage)
	if _, err := r.receive(); err == nil {
		t.Error("the connection is still open")
	}
}

func TestForgedMessages(t *testing.T) {
	frame := func(size uint32, rest ...byte) []byte {
		return append(binary.BigEndian.AppendUint32(nil, size), rest...)
	}
	body := appendValue(nil, request{Call: callStat, Path: "/"})
	whole := append([]byte{byte(kindCall), 0, 0, 0, 0, 0, 0, 0, 1}, body...)
	for name, write := range map[string]func(r raw){
		"too long":            func(r raw) { _, _ = r.conn.Write(frame(maxFrame + 1)) },
		"as long as possible": func(r raw) { _, _ = r.conn.Write(frame(1<<32 - 1)) },
		"too short":           func(r raw) { _, _ = r.conn.Write(frame(3)) },
		"unknown kind":        func(r raw) { r.send(99, 1, nothing{}) },
		"kind of the server":  func(r raw) { r.send(kindReply, 1, reply{}) },
		"second greeting":     func(r raw) { r.send(kindBegin, 0, begin{}) },
		"cut off":             func(r raw) { _, _ = r.conn.Write(frame(uint32(len(whole)-1), whole[:len(whole)-1]...)) },
		"more than the call":  func(r raw) { _, _ = r.conn.Write(frame(uint32(len(whole)+1), append(whole, 0)...)) },
		"a text of no end": func(r raw) {
			_, _ = r.conn.Write(frame(20, append(whole[:10:10], 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1)...))
		},
		"content nobody wants": func(r raw) {
			r.send(kindCall, 1, request{Call: callSpace, Path: "/"})
			r.send(kindBlock, 1, block{Data: []byte("x")})
		},
		"a block that is too big": func(r raw) { r.send(kindCall, 1, request{Call: callRead, Size: blockSize + 1}) },
		"content of less than nothing": func(r raw) {
			r.send(kindCall, 1, request{Call: callReplace, Path: memfs.HomeDir, Size: -1})
		},
		"a number twice": func(r raw) {
			r.send(kindCall, 1, request{Call: callCreate, Path: memfs.HomeDir + "/new"})
			_, _ = r.receive()
			r.send(kindCall, 1, request{Call: callHome})
		},
	} {
		t.Run(name, func(t *testing.T) {
			files := memfs.New()
			files.Before = func(ctx context.Context, op fsys.Op, _ string) error {
				if op == fsys.OpSpace {
					<-ctx.Done() // This call goes on until the end.
				}
				return ctx.Err()
			}
			r := dial(t, files)
			go write(r)
			service{why: r.why}.ended(t, ErrMessage)
			if entries, err := fsys.Entries(t.Context(), files, memfs.HomeDir); err != nil || len(entries) != 0 {
				t.Errorf("left %v, %v", entries, err)
			}
		})
	}
	for name, first := range map[string]func(r raw){
		"a call first": func(r raw) { r.send(kindCall, 1, request{Call: callHome}) },
		"no time":      func(r raw) { r.send(kindBegin, 0, begin{Limit: -1}) },
	} {
		t.Run(name, func(t *testing.T) {
			r := greeting(t, memfs.New())
			go first(r)
			service{why: r.why}.ended(t, ErrMessage)
		})
	}
}

// TestTooManyCalls keeps one call more than allowed waiting for content.
func TestTooManyCalls(t *testing.T) {
	r := dial(t, memfs.New())
	go func() { _, _ = io.Copy(io.Discard, r.conn) }()
	for i := range uint64(maxCalls + 1) {
		r.send(kindCall, i+1, request{Call: callCreate, Path: fmt.Sprintf("%s/%d", memfs.HomeDir, i)})
	}
	service{why: r.why}.ended(t, ErrMessage)
}

// TestWrongAnswers has a server that does not keep to the rules.
func TestWrongAnswers(t *testing.T) {
	for name, answer := range map[string]func(l *link, id uint64){
		"another call":   func(l *link, id uint64) { _ = l.send(kindReply, id+1, reply{}) },
		"wants content":  func(l *link, id uint64) { _ = l.send(kindWant, id, want{Size: 1}) },
		"unknown kind":   func(l *link, id uint64) { _ = l.send(kindReady, id, ready{}) },
		"no reply":       func(l *link, id uint64) { _ = l.send(kindReply, id, nothing{}) },
		"too many":       func(l *link, id uint64) { _ = l.send(kindReply, id, reply{}); _ = l.send(kindReply, id, reply{}) },
		"a huge message": func(l *link, _ uint64) { _, _ = l.conn.Write([]byte{255, 255, 255, 255}) },
		"gone":           func(l *link, _ uint64) { _ = l.conn.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			here, there := net.Pipe()
			l := &link{conn: there}
			go func() {
				_, _ = l.receive()
				_ = l.send(kindReady, 0, ready{})
				m, _ := l.receive()
				answer(l, m.id)
			}()
			c, err := New(t.Context(), here, 0)
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Stat(t.Context(), "/")
			if name != "too many" && !errors.Is(err, fsys.ErrDisconnected) {
				t.Errorf("got %v", err)
			}
			select {
			case <-c.Done():
			case <-time.After(testwait.Scaled(patient)):
				t.Fatal("the connection goes on")
			}
			if _, err := c.Stat(t.Context(), "/"); !errors.Is(err, fsys.ErrDisconnected) {
				t.Errorf("after the end: %v", err)
			}
		})
	}
}

// slow hands out a first block and then waits, as content from far away.
type slow struct {
	first   *strings.Reader
	waiting chan struct{}
	once    *sync.Once
	release chan struct{}
}

func newSlow() slow {
	return slow{strings.NewReader("half"), make(chan struct{}), &sync.Once{}, make(chan struct{})}
}

func (s slow) Read(p []byte) (int, error) {
	if s.first.Len() > 0 {
		return s.first.Read(p)
	}
	s.once.Do(func() { close(s.waiting) })
	<-s.release
	return 0, io.EOF
}

// TestEndsInTheMiddle loses the client while a file is being written, and wants nothing of it to stay.
func TestEndsInTheMiddle(t *testing.T) {
	dir := t.TempDir()
	s := serve(t, local.New(), 0)
	content := newSlow()
	defer close(content.release)
	result := make(chan error, 1)
	go func() {
		result <- s.Create(context.Background(), fsys.ParsePath(dir)+"/new", 0o600, content)
	}()
	select {
	case <-content.waiting:
	case err := <-result:
		t.Fatalf("it ended too early: %v", err)
	}
	_ = s.Close()
	s.ended(t, io.EOF)
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("left %v, %v", entries, err)
	}
	select {
	case err := <-result:
		t.Errorf("the call ended before its content: %v", err)
	default:
	}
	<-s.Done()
	if _, err := s.Stat(t.Context(), "/"); !errors.Is(err, fsys.ErrDisconnected) {
		t.Errorf("after the end: %v", err)
	}
}

// TestTimeIsOver lets the client finish what it does when its time ends, and does not wait for it to close.
func TestTimeIsOver(t *testing.T) {
	for name, c := range map[string]struct {
		// busy is how long the system holds up a call that began at once, 0 for no call, and more how long after it
		// another one begins.
		busy, more time.Duration
		// open keeps a file open from the beginning on.
		open bool
		want time.Duration
	}{
		"nothing runs":      {0, 0, false, time.Minute},
		"it ended just now": {time.Minute - time.Second, 0, false, time.Minute - time.Second + quietTime},
		"a call still runs": {time.Hour, 0, false, time.Hour + quietTime},
		"one after another": {time.Hour, quietTime - time.Second, false, time.Hour + 2*quietTime - time.Second},
		"a slow copy":       {time.Hour, peerTime - time.Second, true, time.Hour + 2*peerTime - time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := memfs.New()
				start, s := time.Now(), serve(t, f, time.Minute)
				f.Before = func(_ context.Context, op fsys.Op, _ string) error {
					if op == fsys.OpSpace {
						time.Sleep(c.busy)
					}
					return nil
				}
				if c.open {
					file := memfs.HomeDir + "/file"
					if err := s.Create(t.Context(), file, 0o600, strings.NewReader("x")); err != nil {
						t.Fatal(err)
					}
					if _, err := s.Open(t.Context(), file); err != nil {
						t.Fatal(err)
					}
				}
				if c.busy > 0 {
					if _, err := s.Space(t.Context(), "/"); err != nil {
						t.Error(err)
					}
				}
				if c.more > 0 {
					time.Sleep(c.more)
					if _, err := s.Stat(t.Context(), "/"); err != nil {
						t.Error(err)
					}
				}
				<-s.Done()
				if got := time.Since(start); got < c.want || got > c.want+quietTime {
					t.Errorf("it ended after %v, want %v", got, c.want)
				}
				if err := <-s.why; !errors.Is(err, ErrOver) {
					t.Errorf("it ended with %v", err)
				}
			})
		})
	}
}

// endsWith wants the server of why to end after about want because its time was over.
func endsWith(t *testing.T, why <-chan error, start time.Time, want time.Duration) {
	t.Helper()
	if err := <-why; !errors.Is(err, ErrOver) {
		t.Errorf("it ended with %v", err)
	}
	if got := time.Since(start); got < want || got > want+2*quietTime+endTime {
		t.Errorf("it ended after %v, want about %v", got, want)
	}
}

// TestClientThatHangs has clients that keep the connection after their time and do nothing any more.
func TestClientThatHangs(t *testing.T) {
	const limit = 2 * time.Minute
	t.Run("in its content", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			f, start := memfs.New(), time.Now()
			s, content, result := serve(t, f, limit), newSlow(), make(chan error)
			time.Sleep(limit - peerTime/2)
			go func() { result <- s.Create(t.Context(), memfs.HomeDir+"/new", 0o600, content) }()
			endsWith(t, s.why, start, limit+peerTime/2)
			if entries, err := fsys.Entries(t.Context(), f, memfs.HomeDir); err != nil || len(entries) != 0 {
				t.Errorf("left %v, %v", entries, err)
			}
			close(content.release)
			if err := <-result; !errors.Is(err, fsys.ErrDisconnected) {
				t.Errorf("got %v", err)
			}
		})
	})
	t.Run("before a reply", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start, r := time.Now(), greeting(t, memfs.New())
			r.send(kindBegin, 0, begin{Limit: limit})
			if _, err := r.receive(); err != nil {
				t.Fatal(err)
			}
			r.send(kindCall, 1, request{Call: callHome})
			endsWith(t, r.why, start, limit)
		})
	})
}

// stuck has files that the system does not let go of.
type stuck struct {
	*memfs.FS
	release chan struct{}
}

func (s stuck) Open(ctx context.Context, name string) (fsys.File, error) {
	f, err := s.FS.Open(ctx, name)
	return stuckFile{f, s.release}, err
}

type stuckFile struct {
	fsys.File
	release chan struct{}
}

func (s stuckFile) Close() error { <-s.release; return s.File.Close() }
func (s stuckFile) ReadAt(context.Context, []byte, int64) (int, error) {
	<-s.release
	return 0, io.EOF
}

// TestSystemThatHangs ends nevertheless, whether a call or the close of a file does not come back.
func TestSystemThatHangs(t *testing.T) {
	for _, reads := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			files := stuck{memfs.New(), make(chan struct{})}
			if err := files.Create(t.Context(), memfs.HomeDir+"/file", 0o600, strings.NewReader("x")); err != nil {
				t.Fatal(err)
			}
			s, start := serve(t, files, 0), time.Now()
			f, err := s.Open(t.Context(), memfs.HomeDir+"/file")
			if err != nil {
				t.Fatal(err)
			}
			if reads {
				go func() { _, _ = f.ReadAt(t.Context(), make([]byte, 1), 0) }()
				synctest.Wait()
			}
			_ = s.Close()
			if err := <-s.why; !errors.Is(err, io.EOF) {
				t.Errorf("it ended with %v", err)
			}
			if got := time.Since(start); got != endTime {
				t.Errorf("it ended after %v, want %v", got, endTime)
			}
			close(files.release)
		})
	}
}

// TestLostReplace tells that a file may hold a part of the new content.
func TestLostReplace(t *testing.T) {
	f := memfs.New()
	s := serve(t, f, 0)
	path := memfs.HomeDir + "/file"
	if err := s.Create(t.Context(), path, 0o600, strings.NewReader("old content")); err != nil {
		t.Fatal(err)
	}
	info, err := s.Stat(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Replace(t.Context(), path, closing{strings.NewReader("new"), s}, info.Version())
	if !errors.Is(err, fsys.ErrDisconnected) || !errors.Is(err, fsys.ErrIncomplete) {
		t.Errorf("got %v", err)
	}
}

type closing struct {
	*strings.Reader
	s service
}

func (c closing) ReadAt(p []byte, off int64) (int, error) {
	_ = c.s.Close()
	return c.Reader.ReadAt(p, off)
}

// TestManyCallsAtOnce copies files with the content of each coming over the same connection.
func TestManyCallsAtOnce(t *testing.T) {
	s := serve(t, memfs.New(), 0)
	content := strings.Repeat("0123456789", 80_000)
	from := memfs.HomeDir + "/from"
	if err := s.Create(t.Context(), from, 0o600, strings.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	var all sync.WaitGroup
	for i := range 50 {
		all.Go(func() {
			f, err := s.Open(t.Context(), from)
			if err != nil {
				t.Error(err)
				return
			}
			defer f.Close()
			to := fmt.Sprintf("%s/to-%d", memfs.HomeDir, i)
			if err := s.Create(t.Context(), to, 0o600, io.NewSectionReader(fsys.ReaderAt(t.Context(), f), 0, int64(len(content)))); err != nil {
				t.Error(err)
			}
			if info, err := s.Stat(t.Context(), to); err != nil || info.Size != int64(len(content)) {
				t.Errorf("got %+v, %v", info, err)
			}
		})
	}
	all.Wait()
	if s.open != 0 {
		t.Errorf("%d files are still open", s.open)
	}
}

func TestOpenFilesAreLimited(t *testing.T) {
	f := memfs.New()
	s := serve(t, f, 0)
	for range maxOpen {
		if _, err := s.List(t.Context(), "/"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.List(t.Context(), "/"); !errors.Is(err, errTooMany) {
		t.Errorf("got %v", err)
	}
	// The server does not rely on that.
	s.open = 0
	if _, err := s.List(t.Context(), "/"); err == nil || err.(*fsys.Error).Err.Error() != errTooMany.Error() {
		t.Errorf("got %v", err)
	}
	if _, err := s.Stat(t.Context(), "/"); err != nil {
		t.Error(err)
	}
}

func TestTooMuchForAMessage(t *testing.T) {
	s := serve(t, memfs.New(), 0)
	if _, err := s.Accounts(t.Context(), []string{strings.Repeat("x", maxFrame)}); !errors.Is(err, fsys.ErrInvalid) {
		t.Errorf("got %v", err)
	}
	if _, err := s.Stat(t.Context(), "/"); err != nil {
		t.Error(err)
	}
}

func TestErrorsKeepTheirMeaning(t *testing.T) {
	for _, want := range known {
		if want == context.Canceled || want == context.DeadlineExceeded || want == errContent {
			continue // These depend on the side that asks.
		}
		got := failureOf(fsys.OpStat, "/x", &fsys.Error{Op: fsys.OpOpen, Path: "/y", Kind: fsys.ErrUnsupported, Incomplete: true, Err: fmt.Errorf("because: %w", want)}).err(t.Context(), nil)
		var e *fsys.Error
		if !errors.As(got, &e) || e.Op != fsys.OpOpen || e.Path != "/y" || !strings.Contains(got.Error(), "because: "+want.Error()) {
			t.Errorf("%v became %v", want, got)
		}
		for _, is := range append([]error{fsys.ErrIncomplete}, known...) {
			if errors.Is(got, is) != (is == want || is == fsys.ErrUnsupported || is == fsys.ErrIncomplete) {
				t.Errorf("%v became %v, which is or is not %v", want, got, is)
			}
		}
	}
	var no syscall.Errno
	if got := failureOf(fsys.OpStat, "/x", syscall.Errno(5)).err(t.Context(), nil); !errors.As(got, &no) || no != 5 {
		t.Errorf("got %v", got)
	}
}

// TestWhoseContextEnded tells the end of the context of the caller from that of the server.
func TestWhoseContextEnded(t *testing.T) {
	ended, cancel := context.WithDeadline(t.Context(), time.Unix(1, 0))
	defer cancel()
	stopped := failureOf(fsys.OpStat, "/x", context.Canceled)
	if got := stopped.err(ended, nil); !errors.Is(got, context.DeadlineExceeded) || errors.Is(got, context.Canceled) {
		t.Errorf("after the time of the caller: %v", got)
	}
	if got := stopped.err(t.Context(), nil); !errors.Is(got, fsys.ErrDisconnected) || errors.Is(got, context.Canceled) {
		t.Errorf("when the server ends: %v", got)
	}
}

func TestValuesGoBothWays(t *testing.T) {
	now := time.Now().Round(0)
	in := reply{Failure: failure{Failed: true, Is: []uint8{1, 2}, Errno: 1 << 40}, End: true, Text: "bad\xff\x00", Handle: 1<<64 - 1,
		Infos:    []fsys.Info{{Name: "a", Size: -1, ModTime: now, UID: -1, Disk: fsys.Disk{Known: true, Inode: 1 << 63}}, {}},
		Security: fsys.Security{ACL: []byte{}, Attributes: 7}, Identity: fsys.Identity{Groups: []fsys.IdentityGroup{{SID: "x", DenyOnly: true}}}}
	var out reply
	if err := read(appendValue(nil, in), &out); err != nil || !reflect.DeepEqual(in, out) {
		t.Errorf("got\n%+v, %v, want\n%+v", out, err, in)
	}
	if !out.Info.ModTime.IsZero() || out.Data != nil {
		t.Errorf("got %+v", out.Info)
	}
}

func FuzzMessages(f *testing.F) {
	f.Add(appendValue(nil, request{Call: callSetSecurity, Path: "/x", Was: fsys.Security{ACL: []byte{1}}, Asked: []string{"a"}}))
	f.Add(appendValue(nil, reply{Infos: []fsys.Info{{Name: "a"}}, Accounts: []fsys.Account{{}}}))
	f.Fuzz(func(t *testing.T, body []byte) {
		var q request
		if err := read(body, &q); err != nil && !errors.Is(err, ErrMessage) {
			t.Error(err)
		}
		var r reply
		if err := read(body, &r); err == nil {
			_ = r.Failure.err(t.Context(), nil)
		}
	})
}
