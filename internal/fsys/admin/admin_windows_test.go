package admin

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// start opens the files over a process of their own.
func start(t *testing.T, limit time.Duration) (*wire.Client, *child) {
	t.Helper()
	needAdmin(t)
	w := &window{T: t}
	files, err := open(t.Context(), limit, w.launch)
	must(t, err)
	t.Cleanup(func() { _ = files.Close() })
	return files, w.server
}

// TestContract leaves the huge folder to the tests of package wire, since it takes long on Windows.
func TestContract(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	files, _ := start(t, 0)
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		return fsystest.Target{
			FS: files, Dir: fsys.ParsePath(t.TempDir()),
			Link: func(from, to string) error { return os.Link(fsys.Native("", from), fsys.Native("", to)) },
		}
	})
}

func TestAvailable(t *testing.T) {
	err := Available()
	t.Logf("%v: %s, with a desktop %v", err, describe(windows.GetCurrentProcessToken()), hasDesktop())
	if windows.GetCurrentProcessToken().IsElevated() != errors.Is(err, ErrElevated) {
		t.Errorf("got %v", err)
	}
}

// TestRefused starts something else than Open wants. Nobody gets the files, and no process stays.
func TestRefused(t *testing.T) {
	needAdmin(t)
	idle, err := run(t, self(t), []string{partIdle}, nil)
	must(t, err)
	otherKey, err := keep([]byte(strings.Repeat("x", 32)))
	must(t, err)
	defer func() { _ = windows.CloseHandle(otherKey) }()
	short, err := keep([]byte("x"))
	must(t, err)
	defer func() { _ = windows.CloseHandle(short) }()
	file, err := os.Open(self(t))
	must(t, err)
	defer file.Close()
	program := filepath.Join(t.TempDir(), "copy.exe")
	copyFile(t, self(t), program)

	argument := func(i int, value string) func(string, []string) (string, []string) {
		return func(program string, args []string) (string, []string) { args[i] = value; return program, args }
	}
	number := func(h uintptr) string { return strconv.FormatUint(uint64(h), 10) }
	for name, c := range map[string]struct {
		change func(string, []string) (string, []string)
		want   error
	}{
		"another secret":       {argument(4, number(uintptr(otherKey))), ErrFailed},
		"a part of a secret":   {argument(4, number(uintptr(short))), ErrFailed},
		"a file as the secret": {argument(4, number(file.Fd())), ErrFailed},
		"no such handle":       {argument(4, "1000000"), ErrFailed},
		"another channel":      {argument(1, "OTHER"), ErrFailed},
		"another process":      {argument(2, strconv.Itoa(int(idle.pid()))), ErrFailed},
		"another user":         {argument(3, "S-1-5-18"), ErrOtherUser},
		"a copy of the file":   {func(_ string, args []string) (string, []string) { return program, args }, ErrFailed},
	} {
		t.Run(name, func(t *testing.T) {
			w := &window{T: t, change: c.change}
			files, err := open(t.Context(), 0, w.launch)
			if err == nil {
				_ = files.Close()
				t.Fatal("it is open")
			}
			t.Log(err)
			// Waiting for a secret that never comes ends with the time as well.
			if !errors.Is(err, c.want) && (c.want != ErrFailed || !errors.Is(err, ErrTimeout)) {
				t.Errorf("got %v, want %v", err, c.want)
			}
			w.server.ends("after a refusal")
			t.Logf("it ended with %v and said %q", w.server.cmd.ProcessState, w.server.text())
		})
	}
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	in, err := os.Open(from)
	must(t, err)
	defer in.Close()
	out, err := os.Create(to)
	must(t, err)
	_, err = io.Copy(out, in)
	must(t, errors.Join(err, out.Close()))
}

// TestTheWrongProcess has the right program with the right secret in a process that Windows has not started.
func TestTheWrongProcess(t *testing.T) {
	needAdmin(t)
	old := meetTime
	meetTime = testwait.Scaled(3 * time.Second)
	t.Cleanup(func() { meetTime = old })
	w := &window{T: t}
	files, err := open(t.Context(), 0, func(program string, args []string) (windows.Handle, error) {
		if h, err := w.launch(program, args); err == nil {
			_ = windows.CloseHandle(h)
		}
		started, err := run(t, program, []string{partIdle}, nil)
		if err != nil {
			return 0, err
		}
		return started.handle()
	})
	if err == nil {
		_ = files.Close()
	}
	if !errors.Is(err, ErrTimeout) {
		t.Errorf("got %v, want %v", err, ErrTimeout)
	}
	w.server.ends("after a refusal")
}

// TestStranger is on the channel before the right process, and wants to be there after it.
func TestStranger(t *testing.T) {
	needAdmin(t)
	w := &window{T: t}
	connect := func() (windows.Handle, error) {
		path, err := endpoint(w.server.name()).Path()
		must(t, err)
		name, err := windows.UTF16PtrFromString(path)
		must(t, err)
		return windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	}
	files, err := open(t.Context(), 0, func(program string, args []string) (windows.Handle, error) {
		// Not yet running, it only knows the name.
		w.server = &child{cmd: exec.Command(program, args...)}
		h, err := connect()
		if err != nil {
			return 0, fmt.Errorf("the stranger does not get in at all: %w", err)
		}
		t.Cleanup(func() { _ = windows.CloseHandle(h) })
		return w.launch(program, args)
	})
	must(t, err)
	defer files.Close()
	if _, err := files.Stat(t.Context(), "/"); err != nil {
		t.Error(err)
	}
	// The name stays as long as the connection does, but nobody listens there any more.
	if h, err := connect(); !errors.Is(err, windows.ERROR_PIPE_BUSY) {
		t.Errorf("a second connection: %v, %v", h, err)
	}
}

// name is the random part of the name of the channel.
func (c *child) name() string { return c.cmd.Args[2] }

func TestNobodyAsked(t *testing.T) {
	user, err := ownUser()
	must(t, err)
	gone, err := run(t, self(t), []string{partIdle}, nil)
	must(t, err)
	must(t, gone.in.Close())
	gone.ends("without input")
	me := invitation{name: "NOBODY", pid: windows.GetCurrentProcessId(), user: user.String(), key: 1000000}
	ended := me
	ended.pid = gone.pid()
	for _, args := range [][]string{{mark}, {mark, "--help"}, me.args()[:4], me.args(), ended.args()} {
		c, err := run(t, self(t), args, nil)
		must(t, err)
		c.ends("although nobody asked")
		if c.cmd.ProcessState.ExitCode() != codeFailed {
			t.Errorf("%q ended with %v: %s", args, c.cmd.ProcessState, c.text())
		}
	}
}

// held writes a file whose last content comes only once release closes, and returns after the first one was sent.
func held(t *testing.T, files *wire.Client, dir string) (release chan struct{}, result chan error) {
	t.Helper()
	writing, release, result := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	go func() {
		result <- files.Create(context.Background(), fsys.ParsePath(dir)+"/partial", 0o600, io.MultiReader(strings.NewReader("half"), readFunc(func([]byte) (int, error) {
			close(writing)
			<-release
			return 0, io.EOF
		})))
	}()
	select {
	case <-writing:
	case <-time.After(testwait.Scaled(patient)):
		t.Fatal("nothing is written")
	}
	return release, result
}

// TestEnds wants the process to go, and with it a file that is not complete.
func TestEnds(t *testing.T) {
	files, server := start(t, 0)
	dir := t.TempDir()
	release, _ := held(t, files, dir)
	defer close(release)
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("while it writes there are %v, %v", entries, err)
	}
	_ = files.Close()
	server.ends("after the end")
	empty(t, dir)
	gone(t, files, server)
}

// TestEndsAfterItsTime lets the process finish what it does, and wants it to go by itself afterwards.
func TestEndsAfterItsTime(t *testing.T) {
	const limit = 2 * time.Second
	files, server := start(t, limit)
	dir := t.TempDir()
	release, result := held(t, files, dir)
	time.Sleep(limit + time.Second)
	close(release)
	must(t, <-result)
	if got, err := os.ReadFile(filepath.Join(dir, "partial")); err != nil || string(got) != "half" {
		t.Errorf("the file holds %q, %v", got, err)
	}
	server.ends("after its time")
	gone(t, files, server)
}

func gone(t *testing.T, files *wire.Client, server *child) {
	t.Helper()
	if code := server.cmd.ProcessState.ExitCode(); code != 0 {
		t.Errorf("it ended with %d", code)
	}
	if _, err := files.Stat(t.Context(), "/"); !errors.Is(err, fsys.ErrDisconnected) {
		t.Errorf("after the end: %v", err)
	}
}

func empty(t *testing.T, dir string) {
	t.Helper()
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("left %v, %v", entries, err)
	}
}

func TestWindowAnswers(t *testing.T) {
	for from, want := range map[error]error{
		windows.ERROR_CANCELLED: ErrDeclined, windows.ERROR_REQUIRES_INTERACTIVE_WINDOWSTATION: ErrNoWindow, windows.ERROR_TIMEOUT: ErrTimeout,
		windows.ERROR_ACCESS_DENIED: ErrFailed,
	} {
		_, err := open(t.Context(), 0, func(string, []string) (windows.Handle, error) { return 0, windowError(from) })
		if !errors.Is(err, want) || want == ErrFailed && !errors.Is(err, from) {
			t.Errorf("%v became %v", from, err)
		}
	}
}

// TestLateAnswer agrees after nobody wants it any more.
func TestLateAnswer(t *testing.T) {
	needAdmin(t)
	w := &window{T: t}
	ctx, cancel := context.WithCancel(t.Context())
	asked, answer, answered := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { <-asked; cancel() }()
	_, err := open(ctx, 0, func(program string, args []string) (windows.Handle, error) {
		defer close(answered)
		close(asked)
		<-answer
		return w.launch(program, args)
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	close(answer)
	<-answered
	w.server.ends("although nobody waits for it")
	if w.server.cmd.ProcessState.ExitCode() == 0 {
		t.Error("it found somebody")
	}
}

// TestAcrossLevels has a process with the usual rights that asks one with all rights, as qfiles does behind the window. It
// keeps other programs of the user out of both, writes where the user may not, and then crashes.
func TestAcrossLevels(t *testing.T) {
	needAdmin(t)
	t.Logf("the test: %s", describe(windows.GetCurrentProcessToken()))
	dir := t.TempDir()
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;BA)(A;OICI;FA;;;SY)")
	must(t, err)
	list, _, err := sd.DACL()
	must(t, err)
	must(t, windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil))

	a := newAsker(t, dir)
	a.next("me")
	server := a.answer()
	a.next("open")
	stolen(t, a.pid(), server.pid())
	if got := a.next("plain"); !strings.Contains(got, fsys.ErrPermission.Error()) {
		t.Errorf("without more rights: %s", got)
	}
	if got := a.next("admin"); got != "<nil>" {
		t.Errorf("with more rights: %s", got)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "admin")); err != nil || string(got) != "content" {
		t.Errorf("the file holds %q, %v", got, err)
	}
	a.next("writing")
	must(t, os.Remove(filepath.Join(dir, "admin")))
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("while it writes there are %v, %v", entries, err)
	}
	must(t, a.cmd.Process.Kill())
	a.ends("although it was killed")
	server.ends("after the one that asked has crashed")
	empty(t, dir)
}

// asker is the process that runs asking.
type asker struct {
	*child
	lines *bufio.Scanner
}

func newAsker(t *testing.T, dir string) *asker {
	t.Helper()
	out, to, err := os.Pipe()
	must(t, err)
	t.Cleanup(func() { _ = out.Close() })
	c := runUsual(t, []string{partAsking, dir}, func(cmd *exec.Cmd) { cmd.Stdout = to })
	must(t, to.Close())
	return &asker{c, bufio.NewScanner(out)}
}

// next returns the rest of the next line, which has to begin with want.
func (a *asker) next(want string) string {
	a.Helper()
	late := time.AfterFunc(testwait.Scaled(patient), func() { _ = a.cmd.Process.Kill() })
	defer late.Stop()
	if !a.lines.Scan() {
		a.Fatalf("it said nothing instead of %q: %v", want, a.lines.Err())
	}
	a.Logf("it says: %s", a.lines.Text())
	word, rest, _ := strings.Cut(a.lines.Text(), " ")
	if word != want {
		a.Fatalf("it said %q, want %q", a.lines.Text(), want)
	}
	return rest
}

// answer starts the process that a wants and hands its handle over.
func (a *asker) answer() *child {
	a.Helper()
	w := &window{T: a.T}
	process, err := w.launch(self(a.T), strings.Fields(a.next("start")))
	must(a.T, err)
	defer func() { _ = windows.CloseHandle(process) }()
	to, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE, false, a.pid())
	must(a.T, err)
	defer func() { _ = windows.CloseHandle(to) }()
	var there windows.Handle
	must(a.T, windows.DuplicateHandle(windows.CurrentProcess(), process, to, &there, 0, false, windows.DUPLICATE_SAME_ACCESS))
	_, err = fmt.Fprintln(a.in, uint64(there))
	must(a.T, err)
	return w.server
}

// stolen lets another program with the usual rights look for a way into both processes.
func stolen(t *testing.T, pids ...uint32) {
	t.Helper()
	args := []string{partThief}
	for _, pid := range pids {
		args = append(args, strconv.Itoa(int(pid)))
	}
	var out strings.Builder
	c := runUsual(t, args, func(cmd *exec.Cmd) { cmd.Stdout = &out })
	c.ends("after it has looked")
	t.Logf("another program of the user, for the one that asks and the one with all rights:\n%s", out.String())
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 8*len(pids) {
		t.Fatalf("%d lines", len(lines))
	}
	for _, line := range lines {
		if allowed := strings.HasSuffix(line, ": <nil>"); allowed != strings.Contains(line, ": look: ") {
			t.Errorf("another program: %s", line)
		}
	}
}
