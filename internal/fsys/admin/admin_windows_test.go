package admin

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/admin/first"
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

// TestRefused starts something else than Open wants. The process has to see that itself and to say so.
func TestRefused(t *testing.T) {
	needAdmin(t)
	idle, err := run(t, self(t), []string{partIdle}, nil)
	must(t, err)
	keeping := func(secret string) string {
		h, err := keep([]byte(secret))
		must(t, err)
		t.Cleanup(func() { _ = windows.CloseHandle(h) })
		return strconv.FormatUint(uint64(h), 10)
	}
	file, err := os.Open(self(t))
	must(t, err)
	defer file.Close()

	argument := func(i int, change func(old string) string) func(string, []string) (string, []string) {
		return func(program string, args []string) (string, []string) {
			args[i] = change(args[i])
			return program, args
		}
	}
	is := func(value string) func(string) string { return func(string) string { return value } }
	later := func(old string) string {
		born, err := strconv.ParseInt(old, 10, 64)
		must(t, err)
		return strconv.FormatInt(born+100, 10)
	}
	for name, c := range map[string]struct {
		change func(string, []string) (string, []string)
		want   error
		says   string
	}{
		"another secret":       {argument(5, is(keeping(strings.Repeat("x", 32)))), ErrFailed, "the peer did not prove the secret"},
		"a part of a secret":   {argument(5, is(keeping("x"))), ErrFailed, "there is only a part of it"},
		"a file as the secret": {argument(5, is(strconv.FormatUint(uint64(file.Fd()), 10))), ErrFailed, "the secret: there is none"},
		"no such handle":       {argument(5, is("1000000")), ErrFailed, "the secret: " + windows.ERROR_INVALID_HANDLE.Error()},
		"another channel":      {argument(1, is("OTHER")), ErrFailed, windows.ERROR_FILE_NOT_FOUND.Error()},
		"another process":      {argument(2, is(strconv.Itoa(int(idle.pid())))), ErrFailed, errGone.Error()},
		"a later start":        {argument(3, later), ErrFailed, errGone.Error()},
		"another user":         {argument(4, is("S-1-5-18")), ErrOtherUser, ErrOtherUser.Error()},
	} {
		t.Run(name, func(t *testing.T) {
			w := &window{T: t, change: c.change}
			refuses(t, w.launch, c.want)
			w.server.ends("after a refusal")
			w.server.says(c.says)
		})
	}
}

// refuses wants no files from launch but the error want, which it returns.
func refuses(t *testing.T, launch launcher, want error) error {
	t.Helper()
	files, err := open(t.Context(), 0, launch)
	if err == nil {
		_ = files.Close()
		t.Fatal("it is open")
	}
	t.Log(err)
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
	return err
}

// TestNoMoreRights has the right process with the usual rights, as after an answer that changed nothing.
func TestNoMoreRights(t *testing.T) {
	needAdmin(t)
	var server *child
	refuses(t, func(_ string, args []string) (windows.Handle, error) {
		server = runUsual(t, args, nil)
		return server.handle()
	}, ErrFailed)
	server.ends("after a refusal")
	server.says(errNoMore.Error())
}

// accept takes the next one who proves the secret of o, whoever that is.
func accept(t *testing.T, o *offer) net.Conn {
	t.Helper()
	late := time.AfterFunc(testwait.Scaled(patient), func() { _ = o.listener.Close() })
	defer late.Stop()
	conn, err := o.listener.Accept()
	must(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// TestOtherProgram has a copy of the program file at either end, and wants the other one to refuse it alone.
func TestOtherProgram(t *testing.T) {
	needAdmin(t)
	const reason = "it runs another program"
	program := filepath.Join(t.TempDir(), "copy.exe")
	copyFile(t, self(t), program)
	t.Run("the one that asks", func(t *testing.T) {
		w := &window{T: t, change: func(_ string, args []string) (string, []string) { return program, append([]string{partGuest}, args...) }}
		if err := refuses(t, w.launch, ErrFailed); !strings.Contains(err.Error(), reason) {
			t.Errorf("got %v, want %s", err, reason)
		}
		w.server.ends("after a refusal")
	})
	t.Run("the one with more rights", func(t *testing.T) {
		o, err := newOffer()
		must(t, err)
		defer o.close()
		server, err := run(t, program, o.args(), nil)
		must(t, err)
		accept(t, o)
		server.ends("with another program")
		server.says(reason)
	})
}

// TestCheck looks at the right process and wants another number to be refused.
func TestCheck(t *testing.T) {
	needAdmin(t)
	o, err := newOffer()
	must(t, err)
	defer o.close()
	server, err := run(t, self(t), o.args(), nil)
	must(t, err)
	idle, err := run(t, self(t), []string{partIdle}, nil)
	must(t, err)
	conn := accept(t, o)
	if err := check(conn, server.pid()); err != nil {
		t.Errorf("the right one: %v", err)
	}
	if err := check(conn, idle.pid()); err == nil || !strings.Contains(err.Error(), errOther.Error()) {
		t.Errorf("another one: %v", err)
	}
}

// TestOtherListener has another process of the same program that knows the secret and takes the place of the one that asks.
func TestOtherListener(t *testing.T) {
	needAdmin(t)
	w := &window{T: t, change: func(program string, args []string) (string, []string) {
		i, err := invited(args)
		must(t, err)
		secret, err := takeSecret(windows.CurrentProcess(), windows.Handle(i.key))
		must(t, err)
		again, err := keep(secret)
		must(t, err)
		t.Cleanup(func() { _ = windows.CloseHandle(again) })
		l := talkTo(t, func(prepare func(*exec.Cmd)) *child {
			c, err := run(t, self(t), []string{partListener}, prepare)
			must(t, err)
			return c
		})
		i.name, i.key = "OTHER"+i.name, uint32(again)
		_, err = fmt.Fprintln(l.in, i.name, hex.EncodeToString(secret))
		must(t, err)
		l.next("listening")
		t.Cleanup(func() {
			if got := l.next("came"); got != "<nil>" {
				t.Errorf("the other listener got %s", got)
			}
		})
		return program, i.args()
	}}
	refuses(t, w.launch, ErrFailed)
	w.server.ends("after a refusal")
	w.server.says(errOther.Error())
}

// TestWithdraws starts the process in a folder and with an environment that it must not use.
func TestWithdraws(t *testing.T) {
	needAdmin(t)
	dir, kept := t.TempDir(), t.TempDir()
	w := &window{T: t, prepare: func(cmd *exec.Cmd) {
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "USERPROFILE="+kept, "SystemRoot="+kept)
	}}
	files, err := open(t.Context(), 0, w.launch)
	must(t, err)
	defer files.Close()
	token, err := windows.OpenCurrentProcessToken()
	must(t, err)
	defer token.Close()
	want, err := token.GetUserProfileDirectory()
	must(t, err)
	if home, err := files.Home(t.Context()); err != nil || home != fsys.ParsePath(want) {
		t.Errorf("home is %q, %v, want %q", home, err, want)
	}
	// Nobody can remove the folder a process is in.
	if _, err := run(t, self(t), []string{partIdle}, func(cmd *exec.Cmd) { cmd.Dir = kept }); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(kept); err == nil {
		t.Error("the folder of another process goes, so this test proves nothing")
	}
	if err := os.Remove(dir); err != nil {
		t.Errorf("the process is still where it was started: %v", err)
	}
}

// TestWithdrawsFromLibraries puts a file beside the program that Windows would take for a library.
func TestWithdrawsFromLibraries(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "copy.exe")
	copyFile(t, self(t), program)
	must(t, os.WriteFile(filepath.Join(dir, "planted.dll"), []byte("none"), 0o600))
	var out strings.Builder
	c, err := run(t, program, []string{partWithdrawn, "planted.dll"}, func(cmd *exec.Cmd) { cmd.Stdout = &out })
	must(t, err)
	c.ends("after it has looked")
	if out.String() != "true <nil> true\n" {
		t.Errorf("it found the file before, withdrew, and then did not: %q, %s", out.String(), c.text())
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

// TestStranger is on the channel before the right process, once without a word and once with many, and wants to be there
// after it.
func TestStranger(t *testing.T) {
	needAdmin(t)
	w := &window{T: t}
	connect := func(name string) (windows.Handle, error) {
		path, err := endpoint(name).Path()
		must(t, err)
		at, err := windows.UTF16PtrFromString(path)
		must(t, err)
		return windows.CreateFile(at, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	}
	talked := make(chan error, 1)
	files, err := open(t.Context(), 0, func(program string, args []string) (windows.Handle, error) {
		silent, err := connect(args[1])
		if err != nil {
			return 0, fmt.Errorf("the stranger does not get in at all: %w", err)
		}
		t.Cleanup(func() { _ = windows.CloseHandle(silent) })
		go func() {
			h, err := connect(args[1])
			for end := time.Now().Add(testwait.Scaled(patient)); errors.Is(err, windows.ERROR_PIPE_BUSY) && time.Now().Before(end); h, err = connect(args[1]) {
				time.Sleep(time.Millisecond)
			}
			if err == nil {
				err = talk(h)
				_ = windows.CloseHandle(h)
			}
			talked <- err
		}()
		return w.launch(program, args)
	})
	must(t, err)
	defer files.Close()
	must(t, <-talked)
	if _, err := files.Stat(t.Context(), "/"); err != nil {
		t.Error(err)
	}
	// The name stays as long as the connection does, but nobody listens there any more.
	if h, err := connect(w.server.name()); !errors.Is(err, windows.ERROR_PIPE_BUSY) {
		t.Errorf("a second connection: %v, %v", h, err)
	}
}

// talk says the first words of the right process and goes on as if it had proved the secret. It wants no answer to that.
func talk(h windows.Handle) error {
	const nonce, proof = 32, 32
	var n uint32
	if err := windows.WriteFile(h, make([]byte, nonce), &n, nil); err != nil {
		return fmt.Errorf("the first words: %w", err)
	}
	for got := 0; got < nonce+proof; got += int(n) {
		if err := windows.ReadFile(h, make([]byte, nonce+proof-got), &n, nil); err != nil {
			return fmt.Errorf("the proof of the other side: %w", err)
		}
	}
	// The connection may be gone before all of this is written.
	_ = windows.WriteFile(h, make([]byte, proof+512), &n, nil)
	if err := windows.ReadFile(h, make([]byte, 1), &n, nil); err == nil {
		return fmt.Errorf("the other side answers with %d bytes", n)
	}
	return nil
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
	me := invitation{name: "NOBODY", pid: windows.GetCurrentProcessId(), born: 1, user: user.String(), key: 1000000}
	ended := me
	ended.pid = gone.pid()
	for _, args := range [][]string{{first.Mark}, {first.Mark, "--help"}, me.args()[:5], me.args(), ended.args()} {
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
	// The secret is still there for it, since the number of the handle must not mean something else meanwhile.
	w.server.says(windows.ERROR_FILE_NOT_FOUND.Error())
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
	a.keepChannel(server)
	must(t, a.cmd.Process.Kill())
	a.ends("although it was killed")
	server.ends("after the one that asked has crashed")
	empty(t, dir)
}

// asker is a process that tells each step in a line.
type asker struct {
	*child
	lines *bufio.Scanner
}

func newAsker(t *testing.T, dir string) *asker {
	t.Helper()
	return talkTo(t, func(prepare func(*exec.Cmd)) *child { return runUsual(t, []string{partAsking, dir}, prepare) })
}

func talkTo(t *testing.T, start func(prepare func(*exec.Cmd)) *child) *asker {
	t.Helper()
	out, to, err := os.Pipe()
	must(t, err)
	t.Cleanup(func() { _ = out.Close() })
	c := start(func(cmd *exec.Cmd) { cmd.Stdout = to })
	must(t, to.Close())
	return &asker{c, bufio.NewScanner(out)}
}

// keepChannel takes the end of the channel to server from a and holds it, so that only the end of a itself can tell the
// server that a has gone.
func (a *asker) keepChannel(server *child) {
	a.Helper()
	from, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE, false, a.pid())
	must(a.T, err)
	defer func() { _ = windows.CloseHandle(from) }()
	found := false
	for number := windows.Handle(4); number < 4*2048; number += 4 {
		var h windows.Handle
		if windows.DuplicateHandle(from, number, windows.CurrentProcess(), &h, 0, false, windows.DUPLICATE_SAME_ACCESS) != nil {
			continue
		}
		var pid uint32
		if err := windows.GetNamedPipeClientProcessId(h, &pid); err != nil || pid != server.pid() {
			_ = windows.CloseHandle(h)
			continue
		}
		found = true
		a.Cleanup(func() { _ = windows.CloseHandle(h) })
	}
	if !found {
		a.Error("the channel is not among the handles, so the end of the connection tells the server as well")
	}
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
