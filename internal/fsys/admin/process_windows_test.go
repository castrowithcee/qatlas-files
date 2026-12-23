package admin

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// The test program plays every part itself. The process with more rights never gets as far as TestMain, see package admin.
const (
	// partAsking asks without more rights, partThief is another program without them, and partIdle only waits for the end of
	// its input.
	partAsking = "as-asking"
	partThief  = "as-thief"
	partIdle   = "as-idle"
	// partGuest comes for the files without a look at who offers them, and partListener offers a channel of its own.
	partGuest    = "as-guest"
	partListener = "as-listener"
	// partWithdrawn looks for a library before and after it has withdrawn.
	partWithdrawn = "as-withdrawn"
)

func TestMain(m *testing.M) {
	if len(os.Args) < 2 {
		os.Exit(m.Run())
	}
	switch args := os.Args[2:]; os.Args[1] {
	case partAsking:
		asking(args)
	case partThief:
		thief(args)
	case partIdle:
		_, _ = io.Copy(io.Discard, os.Stdin)
	case partGuest:
		guest(args)
	case partListener:
		listener()
	case partWithdrawn:
		withdrawn(args[0])
	default:
		os.Exit(m.Run())
	}
	os.Exit(0)
}

// patient is longer than meetTime, after which a process gives up at the latest.
const patient = time.Minute

// needAdmin skips a test for a person without all rights. The CI always has them.
func needAdmin(t *testing.T) {
	t.Helper()
	if windows.GetCurrentProcessToken().IsElevated() {
		return
	}
	if os.Getenv("CI") != "" {
		t.Fatal("the CI has no administrator rights, so nothing here is tested")
	}
	t.Skip("only an administrator with all rights can start the process")
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func system(t *testing.T) string {
	t.Helper()
	dir, err := windows.GetSystemDirectory()
	must(t, err)
	return dir
}

func self(t *testing.T) string {
	t.Helper()
	name, err := os.Executable()
	must(t, err)
	return name
}

// child is a process of a test.
type child struct {
	*testing.T
	cmd  *exec.Cmd
	in   io.WriteCloser
	gone chan struct{}
	// process has every right.
	process windows.Handle
	mu      sync.Mutex
	said    bytes.Buffer
}

func (c *child) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.said.Write(p)
}

func (c *child) text() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.said.String()
}

// run starts a process that ends with the test at the latest and shows what it said where the test fails.
func run(t *testing.T, program string, args []string, prepare func(*exec.Cmd)) (*child, error) {
	return runBy(t, func(cmd *exec.Cmd) (process windows.Handle, wait func(), err error) {
		if err := cmd.Start(); err != nil {
			return 0, nil, err
		}
		// The process may end at any time, and its number then means nothing.
		var dup error
		err = cmd.Process.WithHandle(func(h uintptr) {
			dup = windows.DuplicateHandle(windows.CurrentProcess(), windows.Handle(h), windows.CurrentProcess(), &process, 0, false, windows.DUPLICATE_SAME_ACCESS)
		})
		return process, func() { _ = cmd.Wait() }, errors.Join(err, dup)
	}, program, args, prepare)
}

// starter starts cmd and returns its process and what waits for its end and all that it says.
type starter func(cmd *exec.Cmd) (process windows.Handle, wait func(), err error)

func runBy(t *testing.T, start starter, program string, args []string, prepare func(*exec.Cmd)) (*child, error) {
	c := &child{T: t, cmd: exec.Command(program, args...), gone: make(chan struct{})}
	c.cmd.Stderr = c
	in, err := c.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	c.in = in
	if prepare != nil {
		prepare(c.cmd)
	}
	process, wait, err := start(c.cmd)
	if err != nil {
		return nil, err
	}
	c.process = process
	go func() { wait(); close(c.gone) }()
	t.Cleanup(func() {
		select {
		case <-c.gone:
		default:
			c.kill()
			<-c.gone
		}
		if t.Failed() {
			t.Logf("process %d, %.60q, ended with %d and said:\n%s", c.pid(), args, c.code(), c.text())
		}
		_ = windows.CloseHandle(c.process)
	})
	return c, nil
}

func (c *child) pid() uint32 {
	c.Helper()
	pid, err := windows.GetProcessId(c.process)
	must(c.T, err)
	return pid
}

func (c *child) kill() { _ = windows.TerminateProcess(c.process, 1) }

func (c *child) code() (code uint32) {
	c.Helper()
	must(c.T, windows.GetExitCodeProcess(c.process, &code))
	return code
}

func (c *child) ends(when string) {
	c.Helper()
	select {
	case <-c.gone:
	case <-time.After(testwait.Scaled(patient)):
		c.Fatalf("the process goes on %s", when)
	}
}

// says wants the process to have ended for want and no other reason.
func (c *child) says(want string) {
	c.Helper()
	if code := c.code(); code == 0 || !strings.Contains(c.text(), want) {
		c.Errorf("it ended with %d and said %q, want %q", code, c.text(), want)
	}
}

// handle is what Windows gives the program that has shown its window. The caller closes it.
func (c *child) handle() (h windows.Handle, err error) {
	err = windows.DuplicateHandle(windows.CurrentProcess(), c.process, windows.CurrentProcess(), &h, whoAccess, false, 0)
	return h, err
}

// window stands in for the window of Windows with a person who agrees.
type window struct {
	*testing.T
	// change makes something else of the start, and prepare of the process.
	change  func(program string, args []string) (string, []string)
	prepare func(*exec.Cmd)
	server  *child
}

func (w *window) launch(program string, args []string) (windows.Handle, error) {
	if w.change != nil {
		program, args = w.change(program, args)
	}
	var err error
	if w.server, err = run(w.T, program, args, w.prepare); err != nil {
		return 0, err
	}
	return w.server.handle()
}

// describe is what Windows says about the rights of a process, for who reads the output of a test.
func describe(token windows.Token) string {
	number := func(class uint32) string {
		var n, size uint32
		if err := windows.GetTokenInformation(token, class, (*byte)(unsafe.Pointer(&n)), 4, &size); err != nil {
			return err.Error()
		}
		return strconv.Itoa(int(n))
	}
	level := "unknown"
	label := make([]uintptr, 32)
	var size uint32
	if err := windows.GetTokenInformation(token, windows.TokenIntegrityLevel, (*byte)(unsafe.Pointer(&label[0])), uint32(len(label))*uint32(unsafe.Sizeof(label[0])), &size); err == nil {
		level = (*windows.Tokenmandatorylabel)(unsafe.Pointer(&label[0])).Label.Sid.String()
	} else {
		level = err.Error()
	}
	return fmt.Sprintf("elevated %v, elevation type %s, level %s, mandatory policy %s", token.IsElevated(), number(windows.TokenElevationType), level, number(windows.TokenMandatoryPolicy))
}

var (
	advapi32                = windows.NewLazySystemDLL("advapi32.dll")
	createRestrictedToken   = advapi32.NewProc("CreateRestrictedToken")
	createProcessWithLogonW = advapi32.NewProc("CreateProcessWithLogonW")
)

// usualRights is the token of this user as it is without the window of Windows: the group of the administrators only takes
// rights away, there are no privileges, and the level is the medium one.
func usualRights(t *testing.T) windows.Token {
	t.Helper()
	const tokenAll = 0xf01ff
	var own, token windows.Token
	must(t, windows.OpenProcessToken(windows.CurrentProcess(), tokenAll, &own))
	defer own.Close()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	must(t, err)
	off := windows.SIDAndAttributes{Sid: admins}
	const noPrivileges = 1 // DISABLE_MAX_PRIVILEGE
	if ok, _, err := createRestrictedToken.Call(uintptr(own), noPrivileges, 1, uintptr(unsafe.Pointer(&off)), 0, 0, 0, 0, uintptr(unsafe.Pointer(&token))); ok == 0 {
		t.Fatalf("CreateRestrictedToken: %v", err)
	}
	t.Cleanup(func() { _ = token.Close() })

	name, err := ownUser()
	must(t, err)
	user, err := windows.StringToSid(name)
	must(t, err)
	owner := struct{ sid *windows.SID }{user}
	if err := windows.SetTokenInformation(token, windows.TokenOwner, (*byte)(unsafe.Pointer(&owner)), uint32(unsafe.Sizeof(owner))); err != nil {
		t.Fatalf("the owner of what it makes: %v", err)
	}
	sd, err := windows.SecurityDescriptorFromString("D:(A;;GA;;;" + name + ")(A;;GA;;;SY)")
	must(t, err)
	list, _, err := sd.DACL()
	must(t, err)
	access := struct{ list *windows.ACL }{list}
	if err := windows.SetTokenInformation(token, windows.TokenDefaultDacl, (*byte)(unsafe.Pointer(&access)), uint32(unsafe.Sizeof(access))); err != nil {
		t.Fatalf("the rights of what it makes: %v", err)
	}
	medium, err := windows.CreateWellKnownSid(windows.WinMediumLabelSid)
	must(t, err)
	label := windows.Tokenmandatorylabel{Label: windows.SIDAndAttributes{Sid: medium, Attributes: windows.SE_GROUP_INTEGRITY}}
	if err := windows.SetTokenInformation(token, windows.TokenIntegrityLevel, (*byte)(unsafe.Pointer(&label)), label.Size()); err != nil {
		t.Fatalf("the level: %v", err)
	}
	return token
}

// runUsual starts a part of this program with the usual rights, as a program without a console.
func runUsual(t *testing.T, args []string, prepare func(*exec.Cmd)) *child {
	t.Helper()
	token := usualRights(t)
	c, err := run(t, self(t), args, func(cmd *exec.Cmd) {
		cmd.SysProcAttr = &syscall.SysProcAttr{Token: syscall.Token(token), CreationFlags: windows.DETACHED_PROCESS}
		if prepare != nil {
			prepare(cmd)
		}
	})
	if err != nil {
		t.Fatalf("a process with the usual rights: %v", err)
	}
	return c
}

// asking is qfiles without more rights, for the time args[1]. It tells the test each step in a line. The test is its window: it
// starts the other process and puts the handle of that into this one, as the service of Windows does.
func asking(args []string) {
	fmt.Println("me", describe(windows.GetCurrentProcessToken()), "available:", Available())
	limit, err := time.ParseDuration(args[1])
	if err != nil {
		fmt.Println("failed", err)
		return
	}
	in := bufio.NewScanner(os.Stdin)
	files, err := open(context.Background(), limit, func(_ string, args []string) (windows.Handle, error) {
		fmt.Println("start", strings.Join(args, " "))
		if !in.Scan() {
			return 0, errors.New("the test is gone")
		}
		n, err := strconv.ParseUint(in.Text(), 10, 32)
		return windows.Handle(n), err
	})
	if err != nil {
		fmt.Println("failed", err)
		return
	}
	fmt.Println("open")
	if limit > 0 {
		<-files.Done()
		_, err := files.Stat(context.Background(), "/")
		fmt.Println("over", err)
		return
	}
	at := fsys.ParsePath(args[0])
	fmt.Println("plain", local.New().Create(context.Background(), at+"/plain", 0o600, strings.NewReader("x")))
	fmt.Println("admin", files.Create(context.Background(), at+"/admin", 0o600, strings.NewReader("content")))
	content := io.MultiReader(strings.NewReader("half"), readFunc(func([]byte) (int, error) {
		fmt.Println("writing")
		select {}
	}))
	fmt.Println("over", files.Create(context.Background(), at+"/partial", 0o600, content))
}

type readFunc func(p []byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

// thief is another program without more rights. It says whether it can open the channel args[0], and for each process of the rest
// whether it can do more with it than look at it.
func thief(args []string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	pipe, err := dial(ctx, args[0])
	if err == nil {
		_ = windows.CloseHandle(pipe)
	}
	fmt.Printf("channel: open: %v\n", err)
	for _, text := range args[1:] {
		pid, _ := strconv.ParseUint(text, 10, 32)
		for _, right := range []struct {
			name string
			bit  uint32
		}{
			{"look", windows.PROCESS_QUERY_LIMITED_INFORMATION}, {"take handles", windows.PROCESS_DUP_HANDLE}, {"read memory", windows.PROCESS_VM_READ},
			{"write memory", windows.PROCESS_VM_WRITE | windows.PROCESS_VM_OPERATION}, {"start a thread", windows.PROCESS_CREATE_THREAD},
			{"start as its child", windows.PROCESS_CREATE_PROCESS}, {"change rights", windows.WRITE_DAC}, {"own", windows.WRITE_OWNER},
		} {
			h, err := windows.OpenProcess(right.bit, false, uint32(pid))
			if err == nil {
				_ = windows.CloseHandle(h)
			}
			fmt.Printf("%s: %s: %v\n", text, right.name, err)
		}
		for _, right := range []struct {
			name string
			bit  uint32
		}{{"look at the token", windows.TOKEN_QUERY}, {"take the token", windows.TOKEN_DUPLICATE}, {"change the token", windows.WRITE_DAC}} {
			fmt.Printf("%s: %s: %v\n", text, right.name, openToken(uint32(pid), right.bit))
		}
	}
}

func openToken(pid, access uint32) error {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var token windows.Token
	if err := windows.OpenProcessToken(h, access, &token); err != nil {
		return err
	}
	return token.Close()
}

// guest takes the secret and connects, as the process with more rights does, but never looks at who is there.
func guest(args []string) {
	err := func() error {
		i, err := invited(args)
		if err != nil {
			return err
		}
		parent, err := i.asker()
		if err != nil {
			return err
		}
		secret, err := takeSecret(parent, windows.Handle(i.key))
		if err != nil {
			return err
		}
		pipe, err := dial(context.Background(), i.name)
		if err != nil {
			return err
		}
		conn := os.NewFile(uintptr(pipe), "")
		if err := proveAsServer(conn, secret); err != nil {
			return err
		}
		_, err = io.Copy(io.Discard, conn)
		return err
	}()
	fmt.Fprintln(os.Stderr, "the guest ends with", err)
}

// listener reads the name of a channel and the secret for it, offers it and tells who came.
func listener() {
	var name, text string
	_, err := fmt.Scanln(&name, &text)
	secret, hexErr := hex.DecodeString(text)
	user, userErr := ownUser()
	if err := errors.Join(err, hexErr, userErr); err != nil {
		fmt.Println("failed", err)
		return
	}
	c, err := newChannel(name, user)
	if err != nil {
		fmt.Println("failed", err)
		return
	}
	fmt.Println("listening")
	fmt.Println("came", c.wait(context.Background()))
	fmt.Println("proved", proveAsAsker(c.conn(), secret))
}

// withdrawn says what Windows answers when this process looks for library, which lies beside the program but is none.
func withdrawn(library string) {
	_, before := windows.LoadLibrary(library)
	start, startErr := os.Getwd()
	err := withdraw()
	now, nowErr := os.Getwd()
	system, systemErr := windows.GetSystemDirectory()
	moved := errors.Join(startErr, nowErr, systemErr) == nil && !strings.EqualFold(start, system) && strings.EqualFold(now, system)
	_, after := windows.LoadLibrary(library)
	fmt.Println(before != nil && before != windows.ERROR_MOD_NOT_FOUND, err, after == windows.ERROR_MOD_NOT_FOUND, moved)
	fmt.Fprintln(os.Stderr, "before:", before, "after:", after, "folder before:", start, "folder after:", now)
}
