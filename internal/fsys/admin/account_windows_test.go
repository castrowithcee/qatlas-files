package admin

import (
	"crypto/rand"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// account is a second user of this device, who is no administrator and lasts as long as the test.
type account struct{ name, password string }

// newAccount makes one on a runner of the CI and nowhere else.
func newAccount(t *testing.T) *account {
	t.Helper()
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		if os.Getenv("CI") != "" {
			t.Fatal("this CI is no runner that a test may make an account on, so nothing here is tested")
		}
		t.Skip("only a runner of the CI gets a second account")
	}
	needAdmin(t)
	// Windows wants letters of both cases, digits or signs, and a name of at most 20 characters.
	a := &account{"qfiles-" + rand.Text()[:10], "aA1!" + rand.Text()}
	net := func(args ...string) {
		if out, err := exec.Command(filepath.Join(system(t), "net.exe"), append([]string{"user", a.name}, args...)...).CombinedOutput(); err != nil {
			t.Errorf("net user %s %s: %v\n%s", a.name, args[len(args)-1], err, out)
		}
	}
	t.Cleanup(func() { net("/delete") })
	// Without the last argument it asks about a password of more than 14 characters.
	net(a.password, "/add", "/y")
	if t.Failed() {
		t.FailNow()
	}
	return a
}

// start is a starter. Windows wants a right for the function of os/exec that administrators do not have.
func (a *account) start(cmd *exec.Cmd) (process windows.Handle, wait func(), err error) {
	stdin := cmd.Stdin.(*os.File)
	defer func() { _ = stdin.Close() }()
	ends := []*os.File{stdin}
	var copying sync.WaitGroup
	for _, to := range []io.Writer{cmd.Stdout, cmd.Stderr} {
		if file, ok := to.(*os.File); ok {
			ends = append(ends, file)
			continue
		}
		if to == nil {
			to = io.Discard
		}
		from, end, err := os.Pipe()
		if err != nil {
			return 0, nil, err
		}
		defer func() { _ = end.Close() }()
		copying.Go(func() { _, _ = io.Copy(to, from); _ = from.Close() })
		ends = append(ends, end)
	}
	var given [3]windows.Handle
	for i, end := range ends {
		given[i] = windows.Handle(end.Fd())
		if err := windows.SetHandleInformation(given[i], windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
			return 0, nil, err
		}
	}
	process, err = a.create(cmd, given)
	return process, func() { _, _ = windows.WaitForSingleObject(process, windows.INFINITE); copying.Wait() }, err
}

func (a *account) create(cmd *exec.Cmd, given [3]windows.Handle) (windows.Handle, error) {
	directory, err := windows.GetSystemDirectory()
	if err != nil {
		return 0, err
	}
	var texts [6]*uint16
	for i, text := range []string{a.name, ".", a.password, cmd.Path, windows.ComposeCommandLine(cmd.Args), directory} {
		if texts[i], err = windows.UTF16PtrFromString(text); err != nil {
			return 0, err
		}
	}
	start := windows.StartupInfo{Flags: windows.STARTF_USESTDHANDLES, StdInput: given[0], StdOutput: given[1], StdErr: given[2]}
	start.Cb = uint32(unsafe.Sizeof(start))
	var made windows.ProcessInformation
	ok, _, err := createProcessWithLogonW.Call(uintptr(unsafe.Pointer(texts[0])), uintptr(unsafe.Pointer(texts[1])), uintptr(unsafe.Pointer(texts[2])), 0,
		uintptr(unsafe.Pointer(texts[3])), uintptr(unsafe.Pointer(texts[4])), windows.CREATE_NO_WINDOW, 0, uintptr(unsafe.Pointer(texts[5])),
		uintptr(unsafe.Pointer(&start)), uintptr(unsafe.Pointer(&made)))
	if ok == 0 {
		return 0, os.NewSyscallError("CreateProcessWithLogonW", err)
	}
	return made.Process, windows.CloseHandle(made.Thread)
}

// shared is a copy of this program that every account can start.
func shared(t *testing.T) string {
	t.Helper()
	program := filepath.Join(onlyFor(t, "(A;OICI;FRFX;;;BU)"), "shared.exe")
	copyFile(t, self(t), program)
	return program
}

// starts is for parts of the program at program that run as a.
func (a *account) starts(program string) unelevated {
	return func(t *testing.T, args []string, prepare func(*exec.Cmd)) *child {
		t.Helper()
		c, err := runBy(t, a.start, program, args, prepare)
		if err != nil {
			t.Fatalf("a process of the second account: %v", err)
		}
		return c
	}
}

// TestOtherAccount has an account that is no administrator, which asks for the rights of another one: the user of the test.
func TestOtherAccount(t *testing.T) {
	second, program := newAccount(t), shared(t)
	start := second.starts(program)

	t.Run("files", func(t *testing.T) {
		dir := onlyFor(t, "")
		newAsker(t, start, dir, 0).crosses(program, dir, start, runUsual)
	})
	t.Run("the end of the time", func(t *testing.T) {
		a := newAsker(t, start, "", 2*time.Second)
		a.next("me")
		server := a.answer(program, a.asks())
		a.next("open")
		server.ends("after its time")
		if got := a.next("over"); server.code() != 0 || !strings.Contains(got, fsys.ErrDisconnected.Error()) {
			t.Errorf("the process ended with %d, and the one that asks says %s", server.code(), got)
		}
	})
	t.Run("the offer", func(t *testing.T) {
		if got := newAsker(t, start, "", 0).next("me"); !strings.HasSuffix(got, "available: <nil>") && !strings.HasSuffix(got, "available: "+ErrNoWindow.Error()) {
			t.Errorf("an account that is no administrator is %s", got)
		}
	})
}

// TestOtherAccountRefused has the same two accounts and something that is not right.
func TestOtherAccountRefused(t *testing.T) {
	second, program := newAccount(t), shared(t)
	start := second.starts(program)
	begin := func(t *testing.T) (*asker, []string) {
		a := newAsker(t, start, "", 0)
		a.next("me")
		return a, a.asks()
	}
	refused := func(a *asker, server *child, why string) {
		a.Helper()
		server.ends("after a refusal")
		server.says(why)
		a.next("failed")
	}

	t.Run("another secret", func(t *testing.T) {
		a, args := begin(t)
		wrong, err := keep([]byte(strings.Repeat("x", secretSize)))
		must(t, err)
		defer func() { _ = windows.CloseHandle(wrong) }()
		args[5] = strconv.FormatUint(uint64(a.give(wrong, 0)), 10)
		refused(a, a.answer(program, args), errSecret.Error())
	})
	t.Run("another user", func(t *testing.T) {
		a, args := begin(t)
		user, err := ownUser()
		must(t, err)
		args[4] = user
		refused(a, a.answer(program, args), errUser.Error())
	})
	t.Run("no administrator", func(t *testing.T) {
		a, args := begin(t)
		server := start(t, args, nil)
		a.gets(server)
		server.ends("without more rights")
		server.says(ErrNotAdmin.Error())
		if got := a.next("failed"); !strings.Contains(got, ErrNotAdmin.Error()) {
			t.Errorf("the one that asks says %s", got)
		}
	})
	t.Run("another process", func(t *testing.T) {
		a, args := begin(t)
		idle, err := run(t, program, []string{partIdle}, nil)
		must(t, err)
		a.gets(idle)
		server, err := run(t, program, args, nil)
		must(t, err)
		server.ends("although the window has started another one")
		if server.code() == 0 {
			t.Error("it has served the one that asks")
		}
		must(t, idle.in.Close())
		a.next("failed")
	})
}
