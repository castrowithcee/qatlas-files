//go:build unix

package sftp

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func TestMain(m *testing.M) {
	flag.Parse()
	// The tests over a slow connection only wait, so the number of processors is no limit for them.
	_ = flag.Set("test.parallel", "32")
	os.Exit(m.Run())
}

// device is this device as a host: the service of its OpenSSH and its commands.
type device struct {
	*local.FS
	server string
	// trip is how long a packet takes from here to there and back.
	trip time.Duration

	mu     sync.Mutex
	starts int
	last   *stream
}

func newDevice(t testing.TB) *device {
	t.Helper()
	for _, path := range []string{"/usr/lib/openssh/sftp-server", "/usr/libexec/openssh/sftp-server", "/usr/libexec/sftp-server", "/usr/lib/ssh/sftp-server"} {
		if _, err := os.Stat(path); err == nil {
			return &device{FS: local.New(), server: path}
		}
	}
	t.Skip("this device has no sftp-server")
	return nil
}

func (d *device) Serve(context.Context) (io.ReadWriteCloser, error) {
	cmd := exec.Command(d.server)
	cmd.Dir = os.Getenv("HOME")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &stream{Reader: out, in: in, stop: sync.OnceFunc(func() { _ = cmd.Process.Kill(); _ = in.Close(); go func() { _ = cmd.Wait() }() })}
	if d.trip > 0 {
		s.Reader, s.in = delayed(out, d.trip/2), delayedWriter(in, d.trip/2)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.starts++
	d.last = s
	return s, nil
}

// cut ends the running service as a lost connection does.
func (d *device) cut() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.last.stop()
}

type stream struct {
	io.Reader
	in   io.WriteCloser
	stop func()
}

func (s *stream) Write(p []byte) (int, error) { return s.in.Write(p) }
func (s *stream) Close() error                { s.stop(); return nil }

// delayed passes on what from holds after d, however much is on its way.
func delayed(from io.Reader, d time.Duration) io.Reader {
	type piece struct {
		data []byte
		due  time.Time
	}
	way, out := make(chan piece, 1<<16), (*io.PipeWriter)(nil)
	r, w := io.Pipe()
	out = w
	go func() {
		defer close(way)
		for {
			buf := make([]byte, 64<<10)
			n, err := from.Read(buf)
			if n > 0 {
				way <- piece{buf[:n], time.Now().Add(d)}
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		for p := range way {
			time.Sleep(time.Until(p.due))
			_, _ = out.Write(p.data)
		}
		_ = out.Close()
	}()
	return r
}

type delayedPipe struct {
	*io.PipeWriter
}

func delayedWriter(to io.WriteCloser, d time.Duration) io.WriteCloser {
	r, w := io.Pipe()
	go func() {
		_, _ = io.Copy(to, delayed(r, d))
		_ = to.Close()
	}()
	return delayedPipe{w}
}

func target(t *testing.T, d *device) fsystest.Target {
	f := New(d)
	t.Cleanup(f.Close)
	return fsystest.Target{
		FS: f, Dir: t.TempDir(), Root: os.Geteuid() == 0, UTF8Only: runtime.GOOS == "darwin", Link: os.Link,
		Inode: func(path string) (uint64, error) {
			st, err := os.Stat(path)
			if err != nil {
				return 0, err
			}
			return st.Sys().(*syscall.Stat_t).Ino, nil
		},
	}
}

func fill(dir string, n int) error {
	for i := range n {
		if err := os.WriteFile(fmt.Sprintf("%s/file-%06d", dir, i), nil, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func TestContract(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		out := target(t, newDevice(t))
		out.Fill = fill
		return out
	})
}

func TestContractOverASlowConnection(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		t.Parallel()
		d := newDevice(t)
		d.trip = 100 * time.Millisecond
		return target(t, d)
	})
}

// TestRenameWithoutLinks is the way for files the host refuses to link.
func TestRenameWithoutLinks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	f, dir, ctx := New(newDevice(t)), t.TempDir(), t.Context()
	defer f.Close()
	for name, text := range map[string]string{"a": "a", "b": "b"} {
		if err := f.Create(ctx, dir+"/"+name, 0o600, strings.NewReader(text)); err != nil {
			t.Fatal(err)
		}
	}
	c, err := f.conn(ctx, fsys.OpRename, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.renameReserved(ctx, c, fsys.OpRename, dir+"/a", dir+"/b"); !errors.Is(err, fsys.ErrExist) {
		t.Errorf("error %v", err)
	}
	if err := f.renameReserved(ctx, c, fsys.OpRename, dir+"/a", dir+"/c"); err != nil {
		t.Error(err)
	}
	for name, want := range map[string]string{"b": "b", "c": "a"} {
		if got, err := os.ReadFile(dir + "/" + name); string(got) != want {
			t.Errorf("%s holds %q, %v", name, got, err)
		}
	}
}

func TestNamesOfOwners(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	group, err := user.LookupGroupId(me.Gid)
	if err != nil {
		t.Fatal(err)
	}
	f := New(newDevice(t))
	defer f.Close()
	if info, err := f.Stat(t.Context(), os.Getenv("HOME")); err != nil || info.User != me.Username {
		t.Errorf("owner %q, %v, want %q", info.User, err, me.Username)
	}
	names := map[int]string{}
	gid, _ := strconv.Atoi(me.Gid)
	f.lookUp(t.Context(), "group", "group", "gid", []int{gid, 987654}, names)
	if names[gid] != group.Name || names[987654] != "" {
		t.Errorf("groups %v, want %q", names, group.Name)
	}
}

// TestSlowConnectionIsFast lists a folder and reads and writes a file with 100 ms between question and answer.
func TestSlowConnectionIsFast(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	d := newDevice(t)
	d.trip = 100 * time.Millisecond
	f := New(d)
	defer f.Close()
	dir := t.TempDir()
	if err := fill(dir, 1000); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	l, err := f.List(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for {
		part, err := l.Next(t.Context())
		n += len(part)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if took := time.Since(start); n != 1000 || took > testwait.Scaled(time.Second) {
		t.Errorf("%d entries in %v", n, took)
	}

	content := bytes.Repeat([]byte("0123456789abcdef"), 1<<19)
	start = time.Now()
	if err := f.Create(t.Context(), dir+"/large", 0o644, bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	h, err := f.Open(t.Context(), dir+"/large")
	if err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(content))
	if _, err := h.ReadAt(t.Context(), got, 0); err != nil && err != io.EOF || !bytes.Equal(got, content) {
		t.Errorf("another content, %v", err)
	}
	// One request after the other would take 50 seconds.
	if took := time.Since(start); took > testwait.Scaled(5*time.Second) {
		t.Errorf("8 MiB there and back took %v", took)
	}
}

// cutter loses the connection at the second block.
type cutter struct {
	*bytes.Reader
	cut   func()
	reads int
}

func (c *cutter) ReadAt(p []byte, off int64) (int, error) {
	if c.reads++; c.reads == 2 {
		c.cut()
	}
	return c.Reader.ReadAt(p, off)
}

func (c *cutter) Read(p []byte) (int, error) {
	if c.reads++; c.reads == 2 {
		c.cut()
	}
	return c.Reader.Read(p)
}

func TestLostConnection(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	d := newDevice(t)
	f, dir, ctx := New(d), t.TempDir(), t.Context()
	defer f.Close()
	lost := func(what string, err error) {
		t.Helper()
		if !errors.Is(err, fsys.ErrDisconnected) {
			t.Errorf("%s: error %v", what, err)
		}
	}
	content := bytes.Repeat([]byte("new content line"), blockSize/4)
	lost("create", f.Create(ctx, dir+"/new", 0o644, &cutter{Reader: bytes.NewReader(content), cut: d.cut}))
	if _, err := os.Lstat(dir + "/new"); !os.IsNotExist(err) {
		t.Errorf("a part of the content has the name: %v", err)
	}

	// The next call starts the service again.
	file := dir + "/file"
	if err := f.Create(ctx, file, 0o644, strings.NewReader("old")); err != nil {
		t.Fatal(err)
	}
	state, err := f.Stat(ctx, file)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Replace(ctx, file, &cutter{Reader: bytes.NewReader(content), cut: d.cut}, state.Version())
	lost("replace", err)
	if !errors.Is(err, fsys.ErrIncomplete) {
		t.Errorf("error %v does not say that the content is incomplete", err)
	}
	if state, err = f.Stat(ctx, file); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Replace(ctx, file, bytes.NewReader(content), state.Version()); err != nil {
		t.Errorf("the file cannot be repaired: %v", err)
	}

	h, err := f.Open(ctx, file)
	l, lerr := f.List(ctx, dir)
	if err != nil || lerr != nil {
		t.Fatal(err, lerr)
	}
	starts := d.starts
	d.cut()
	_, err = h.ReadAt(ctx, make([]byte, len(content)), 0)
	lost("read", err)
	if part, err := l.Next(ctx); err == nil {
		if len(part) == 0 {
			t.Error("the list is empty")
		}
	} else {
		lost("list", err)
	}
	if _, err := f.Stat(ctx, file); err != nil || d.starts != starts+1 {
		t.Errorf("%d starts, %v", d.starts-starts, err)
	}
}

// script answers every request of this package with what a hostile host could say.
type script struct {
	fsys.Runner
	answer func(kind byte, n int) (byte, []byte)
}

func (s script) Serve(context.Context) (io.ReadWriteCloser, error) {
	in, requests := io.Pipe()
	answers, out := io.Pipe()
	go func() {
		defer out.Close()
		for n := 0; ; n++ {
			head := make([]byte, packetHeader)
			if _, err := io.ReadFull(in, head); err != nil {
				return
			}
			if _, err := io.CopyN(io.Discard, in, int64(binary.BigEndian.Uint32(head))-5); err != nil {
				return
			}
			kind, body := byte(typeVersion), []byte(nil)
			if n > 0 {
				kind, body = s.answer(head[4], n)
				body = append(bytes.Clone(head[5:]), body...)
			} else {
				body = []byte{0, 0, 0, 3}
			}
			packet := binary.BigEndian.AppendUint32(nil, uint32(1+len(body)))
			if _, err := out.Write(append(append(packet, kind), body...)); err != nil {
				return
			}
		}
	}()
	return &stream{Reader: answers, in: requests, stop: func() { _ = out.Close(); _ = in.Close() }}, nil
}

func text(s string) []byte { return append(binary.BigEndian.AppendUint32(nil, uint32(len(s))), s...) }

func TestHostileHost(t *testing.T) {
	entry := func(name string) []byte {
		out := append(binary.BigEndian.AppendUint32(nil, 1), text(name)...)
		return append(append(out, text("")...), 0, 0, 0, 0)
	}
	for what, body := range map[string][]byte{
		"a name with a slash": entry("../../etc/passwd"), "no name": entry(""), "a short answer": {0, 0}, "a count too high": {0xff, 0xff, 0xff, 0xff},
		"a length too high": {0, 0, 0, 1, 0xff, 0xff, 0xff, 0xff},
	} {
		f := New(script{answer: func(kind byte, _ int) (byte, []byte) {
			if kind == typeOpendir {
				return typeHandle, text("h")
			}
			return typeName, body
		}})
		l, err := f.List(t.Context(), "/x")
		if err != nil {
			t.Fatal(err)
		}
		if part, err := l.Next(t.Context()); err == nil || err == io.EOF {
			t.Errorf("%s: %+v, %v", what, part, err)
		}
		f.Close()
	}

	// A list without an end ends.
	many := binary.BigEndian.AppendUint32(nil, 10_000)
	for range 10_000 {
		many = append(append(append(many, text("x")...), text("")...), 0, 0, 0, 0)
	}
	f := New(script{answer: func(kind byte, _ int) (byte, []byte) {
		if kind == typeOpendir {
			return typeHandle, text("h")
		}
		return typeName, many
	}})
	defer f.Close()
	l, err := f.List(t.Context(), "/x")
	for err == nil {
		_, err = l.Next(t.Context())
	}
	if err == io.EOF || !strings.Contains(err.Error(), "too many") {
		t.Errorf("error %v", err)
	}
}

// TestSilentHost gives up calls without an answer, also when the host no longer takes any.
func TestSilentHost(t *testing.T) {
	f := New(script{answer: func(byte, int) (byte, []byte) { select {} }})
	defer f.Close()
	calls := []func(context.Context) error{
		func(ctx context.Context) error { _, err := f.Stat(ctx, "/x"); return err },
		func(ctx context.Context) error { _, err := f.List(ctx, "/x"); return err },
	}
	for i := range 6 {
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		if err := calls[i%2](ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("call %d: error %v", i, err)
		}
		cancel()
	}
}
