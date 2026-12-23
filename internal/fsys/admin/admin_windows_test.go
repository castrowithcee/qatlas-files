package admin

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		"another user":         {argument(4, is("S-1-5-18")), ErrFailed, errUser.Error()},
		"more than a user":     {argument(4, func(user string) string { return user + ")(A;;GA;;;WD" }), ErrFailed, errInvitation.Error()},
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
	err := refuses(t, func(_ string, args []string) (windows.Handle, error) {
		server = runUsual(t, args, nil)
		return server.handle()
	}, ErrFailed)
	if !errors.Is(err, ErrNotAdmin) {
		t.Errorf("got %v, want %v", err, ErrNotAdmin)
	}
	server.ends("after a refusal")
	server.says(ErrNotAdmin.Error())
}

// comes waits for the next one on the channel of o, whoever that is.
func comes(t *testing.T, o *offer) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), testwait.Scaled(patient))
	defer cancel()
	must(t, o.channel.wait(ctx))
}

// TestOtherProgram has a copy of the program file at either end, and wants the other one to refuse it alone.
func TestOtherProgram(t *testing.T) {
	needAdmin(t)
	reason := errProgram.Error()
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
		comes(t, o)
		server.ends("with another program")
		server.says(reason)
	})
}

// TestCheck has each end look at the right process and at others, one thing wrong at a time.
func TestCheck(t *testing.T) {
	needAdmin(t)
	o, err := newOffer()
	must(t, err)
	defer o.close()
	pipe, err := dial(t.Context(), o.name)
	must(t, err)
	defer func() { _ = windows.CloseHandle(pipe) }()
	program := filepath.Join(t.TempDir(), "copy.exe")
	copyFile(t, self(t), program)
	foreign, err := run(t, program, []string{partIdle}, nil)
	must(t, err)
	usual := runUsual(t, []string{partIdle}, nil)

	other, somebody := o.invitation, o.invitation
	other.pid, somebody.user = foreign.pid(), "S-1-5-18"
	me := windows.CurrentProcess()
	for name, c := range map[string]struct{ got, want error }{
		"the one that asks":           {o.checkAsker(pipe, me), nil},
		"another number":              {other.checkAsker(pipe, me), errOther},
		"another user":                {somebody.checkAsker(pipe, me), errUser},
		"another program that asks":   {o.checkAsker(pipe, foreign.process), errProgram},
		"the one with more rights":    {checkServer(me), nil},
		"another program with rights": {checkServer(foreign.process), errProgram},
		"the usual rights":            {checkServer(usual.process), ErrNotAdmin},
	} {
		if !errors.Is(c.got, c.want) {
			t.Errorf("%s: got %v, want %v", name, c.got, c.want)
		}
	}
}

// TestOnlyEnd wants nobody to add an end to the pipe of another one or to take its name, and the pipe to be for this device alone.
func TestOnlyEnd(t *testing.T) {
	user, err := ownUser()
	must(t, err)
	c, err := newChannel("ONLY"+rand.Text(), user)
	must(t, err)
	defer c.close()
	if again, err := newChannel(c.name, user); err == nil {
		again.close()
		t.Error("the name can be taken again")
	}
	// Somebody else would not ask to be the first.
	at, err := windows.UTF16PtrFromString(pipePath(c.name))
	must(t, err)
	second, err := windows.CreateNamedPipe(at, windows.PIPE_ACCESS_DUPLEX, windows.PIPE_TYPE_BYTE, windows.PIPE_UNLIMITED_INSTANCES, 0, 0, 0, nil)
	if err == nil {
		_ = windows.CloseHandle(second)
		t.Error("the name has a second end")
	}
	at, err = windows.UTF16PtrFromString(`\\localhost\pipe\` + strings.TrimPrefix(pipePath(c.name), `\\.\pipe\`))
	must(t, err)
	h, err := windows.CreateFile(at, clientAccess, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err == nil {
		_ = windows.CloseHandle(h)
		t.Error("it takes somebody from the network")
	}
	t.Logf("over the network: %v", err)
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
				t.Errorf("nobody came to the other listener: %s", got)
			}
			if got := l.next("proved"); got == "<nil>" {
				t.Error("the process with more rights has proved the secret to the other listener")
			}
		})
		return program, i.args()
	}}
	refuses(t, w.launch, ErrFailed)
	w.server.ends("after a refusal")
	w.server.says(errOther.Error())
}

// TestWithdraws starts the process with an environment that it must not use.
func TestWithdraws(t *testing.T) {
	needAdmin(t)
	other := t.TempDir()
	w := &window{T: t, prepare: func(cmd *exec.Cmd) {
		cmd.Env = append(os.Environ(), "USERPROFILE="+other, "SystemRoot="+other)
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
}

// TestWithdrawsFromLibraries puts a file beside the program that Windows would take for a library, and starts the program in
// that folder.
func TestWithdrawsFromLibraries(t *testing.T) {
	dir := t.TempDir()
	program := filepath.Join(dir, "copy.exe")
	copyFile(t, self(t), program)
	must(t, os.WriteFile(filepath.Join(dir, "planted.dll"), []byte("none"), 0o600))
	var out strings.Builder
	c, err := run(t, program, []string{partWithdrawn, "planted.dll"}, func(cmd *exec.Cmd) { cmd.Stdout, cmd.Dir = &out, dir })
	must(t, err)
	c.ends("after it has looked")
	if out.String() != "true <nil> true true\n" {
		t.Errorf("it found the file before, withdrew, then did not, and left the folder: %q, %s", out.String(), c.text())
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
		at, err := windows.UTF16PtrFromString(pipePath(name))
		must(t, err)
		return windows.CreateFile(at, clientAccess, 0, nil, windows.OPEN_EXISTING, 0, 0)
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

// talk says the first words of the right process and wants no answer to that.
func talk(h windows.Handle) error {
	var n uint32
	// The other side may have ended the connection before all of this is written.
	_ = windows.WriteFile(h, make([]byte, nonceSize), &n, nil)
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
	me := invitation{name: "NOBODY", pid: windows.GetCurrentProcessId(), born: 1, user: user, key: 1000000}
	ended := me
	ended.pid = gone.pid()
	for _, args := range [][]string{{first.Mark}, {first.Mark, "--help"}, me.args()[:5], me.args(), ended.args()} {
		c, err := run(t, self(t), args, nil)
		must(t, err)
		c.ends("although nobody asked")
		if c.code() == 0 {
			t.Errorf("%q ended as if somebody had: %s", args, c.text())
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
	if code := server.code(); code != 0 {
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
		windows.ERROR_ACCESS_DENIED: ErrFailed, windows.ERROR_PATH_NOT_FOUND: ErrNoProgram, windows.ERROR_LOGON_FAILURE: ErrNoProgram,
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

// TestAcrossLevels has a process with the usual rights that asks one with all rights, as qfiles does behind the window.
func TestAcrossLevels(t *testing.T) {
	needAdmin(t)
	t.Logf("the test: %s", describe(windows.GetCurrentProcessToken()))
	dir := onlyFor(t, "")
	a := newAsker(t, runUsual, dir, 0)
	a.crosses(self(t), dir, runUsual)
}

// onlyFor is a folder for administrators, the system and whom more names.
func onlyFor(t *testing.T, more string) string {
	t.Helper()
	dir := t.TempDir()
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;BA)(A;OICI;FA;;;SY)" + more)
	must(t, err)
	list, _, err := sd.DACL()
	must(t, err)
	must(t, windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil))
	return dir
}

// crosses gives a the process with all rights. It keeps other programs out of both, those of the user of a, which same starts,
// and those of anybody else. Then a writes to dir, where its user may not, and crashes.
func (a *asker) crosses(program, dir string, same unelevated, others ...unelevated) {
	a.Helper()
	t := a.T
	a.next("me")
	args := a.asks()
	pids := []uint32{a.pid()}
	for _, start := range append(others, same) {
		stolen(t, start, args[1], pids)
	}
	server := a.answer(program, args)
	a.next("open")
	pids = append(pids, server.pid())
	looked := stolen(t, same, args[1], pids)
	for _, right := range []string{"look", "look at the token"} {
		if want := fmt.Sprintf("%d: %s: <nil>", server.pid(), right); !slices.Contains(looked, want) {
			t.Errorf("the user that asks cannot %s", right)
		}
	}
	for _, start := range others {
		stolen(t, start, args[1], pids)
	}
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
	a.kill()
	a.ends("although it was killed")
	server.ends("after the one that asked has crashed")
	empty(t, dir)
}

// asker is a process that tells each step in a line.
type asker struct {
	*child
	lines *bufio.Scanner
}

// unelevated starts a part of this program without more rights.
type unelevated func(t *testing.T, args []string, prepare func(*exec.Cmd)) *child

// newAsker asks for limit, and for the files of dir where that is 0.
func newAsker(t *testing.T, start unelevated, dir string, limit time.Duration) *asker {
	t.Helper()
	return talkTo(t, func(prepare func(*exec.Cmd)) *child {
		return start(t, []string{partAsking, dir, limit.String()}, prepare)
	})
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
	late := time.AfterFunc(testwait.Scaled(patient), a.kill)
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

// asks returns the arguments for the process that a wants.
func (a *asker) asks() []string {
	a.Helper()
	return strings.Fields(a.next("start"))
}

// answer starts program with args and says to a that this is the process it wants.
func (a *asker) answer(program string, args []string) *child {
	a.Helper()
	server, err := run(a.T, program, args, nil)
	must(a.T, err)
	a.gets(server)
	return server
}

// gets tells a that server is the process it wants.
func (a *asker) gets(server *child) {
	a.Helper()
	_, err := fmt.Fprintln(a.in, uint64(a.give(server.process, whoAccess)))
	must(a.T, err)
}

// give puts another handle for h into a. An access of 0 stands for the one that h has.
func (a *asker) give(h windows.Handle, access uint32) (there windows.Handle) {
	a.Helper()
	to, err := windows.OpenProcess(windows.PROCESS_DUP_HANDLE, false, a.pid())
	must(a.T, err)
	defer func() { _ = windows.CloseHandle(to) }()
	var options uint32
	if access == 0 {
		options = windows.DUPLICATE_SAME_ACCESS
	}
	must(a.T, windows.DuplicateHandle(windows.CurrentProcess(), h, to, &there, access, false, options))
	return there
}

// stolen has a program that start starts look for a way into the channel name, the process that asks and, behind that one in
// pids, the one with all rights. It returns what the program said.
func stolen(t *testing.T, start unelevated, name string, pids []uint32) []string {
	t.Helper()
	args := []string{partThief, name}
	for _, pid := range pids {
		args = append(args, strconv.Itoa(int(pid)))
	}
	var out strings.Builder
	c := start(t, args, func(cmd *exec.Cmd) { cmd.Stdout = &out })
	c.ends("after it has looked")
	t.Logf("another program, for the channel, the one that asks and the one with all rights:\n%s", out.String())
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1+11*len(pids) {
		t.Fatalf("%d lines", len(lines))
	}
	// Once the one with all rights has come, the pipe may turn everybody away for that.
	busy := len(pids) > 1 && strings.Contains(lines[0], windows.ERROR_PIPE_BUSY.Error())
	if !busy && !strings.Contains(lines[0], windows.ERROR_ACCESS_DENIED.Error()) {
		t.Errorf("another program: %s", lines[0])
	}
	// The token of the one that asks has nothing that the other programs of its user do not have.
	usual := fmt.Sprintf("%d: ", pids[0])
	for _, line := range lines[1:] {
		if strings.HasSuffix(line, ": <nil>") && !strings.Contains(line, ": look") && !(strings.HasPrefix(line, usual) && strings.Contains(line, " token: ")) {
			t.Errorf("another program: %s", line)
		}
	}
	return lines
}
