//go:build unix

package ssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const (
	// logEnv names the folder where the fake ssh writes down its arguments and environment.
	logEnv = "QFILES_TEST_LOG"
	// secretFile holds the password in the folder of logEnv.
	secretFile = "password"
	// settingsEnv holds more settings of the host "keys".
	settingsEnv = "QFILES_TEST_SETTINGS"
)

func init() {
	standIn = func() (int, bool) {
		if filepath.Base(os.Args[0]) != "ssh" {
			return 0, false
		}
		if slices.Contains(os.Args, "ControlMaster=no") && !slices.Contains(os.Args, "ControlPath=none") {
			return fakeSession(os.Args[1:]), true
		}
		return fakeSSH(os.Args[1:]), true
	}
}

// fakeSSH logs in to a host whose name says what happens there.
func fakeSSH(args []string) int {
	record(args)
	name := args[slices.Index(args, "--")+1]
	if args[0] == "-G" {
		return fakeSettings(args)
	}
	fail := func(text string) int { fmt.Fprintln(os.Stderr, text); return 255 }
	switch name {
	case "web1":
	case "keys":
		return useAgents(args)
	case "password":
		want, _ := os.ReadFile(filepath.Join(os.Getenv(logEnv), secretFile))
		for range 3 {
			if got, _ := askpass("me@password's password: ", ""); got == string(want) {
				return serveSessions(args)
			}
			fmt.Fprintln(os.Stderr, "Permission denied, please try again.")
		}
		return fail("me@password: Permission denied (publickey,password).")
	case "new":
		got, _ := askpass("The authenticity of host 'new' can't be established.\nED25519 key fingerprint is SHA256:abc.\n"+
			"Are you sure you want to continue connecting (yes/no/[fingerprint])? ", "")
		if got != "yes" {
			return fail("Host key verification failed.")
		}
	case "updated":
		if got, _ := askpass("Accept updated hostkeys? (yes/no): ", ""); got != "no" {
			return fail("expected a no")
		}
	case "touch":
		waitForTouch()
	case "changed":
		return fail("@    WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!     @\nThe fingerprint is\nSHA256:new.\n" +
			"Offending ED25519 key in /home/me/.ssh/known_hosts:7\nHost key verification failed.")
	case "banner":
		return fail("WARNING: REMOTE HOST IDENTIFICATION HAS CHANGED!\nSHA256:fake\nHost key verification failed.\n" +
			"me@banner: Permission denied (publickey).")
	case "slow":
		waitForFile(filepath.Join(os.Getenv(logEnv), "go"))
	default:
		return fail("ssh: Could not resolve hostname " + name + ": Name or service not known")
	}
	return serveSessions(args)
}

// waitForTouch tells of a security key until the file "touched" is there.
func waitForTouch() {
	cmd := helper("Confirm user presence for key ED25519-SK", "none")
	if cmd.Start() != nil {
		return
	}
	waitForFile(filepath.Join(os.Getenv(logEnv), "touched"))
	_ = cmd.Process.Signal(syscall.SIGTERM)
	_ = cmd.Wait()
}

// fakeSettings prints what ssh would use for a host.
func fakeSettings(args []string) int {
	name := args[len(args)-1]
	if slices.Contains(args, "host") {
		return 0 // the question whether an option is known
	}
	if name == "keys" {
		fmt.Print(os.Getenv(settingsEnv))
	}
	fmt.Printf("user me\nhostname %s.example\nport 22\nstricthostkeychecking %s\nserveraliveinterval 0\nconnecttimeout none\n",
		name, map[bool]string{true: "false", false: "ask"}[name == "careless"])
	return 0
}

// fakeSession is a session over the socket of fakeSSH, which ends with it. As on a host, a command runs in a session
// of its own and goes on when the ssh on this side ends.
func fakeSession(args []string) int {
	record(args)
	conn, err := net.Dial("unix", args[slices.Index(args, "-S")+1])
	if err != nil {
		return 255
	}
	go func() { _, _ = conn.Read(make([]byte, 1)); os.Exit(255) }()
	if slices.Contains(args, "check") {
		return 0
	}
	return runSession(args, os.Stdout, os.Stderr)
}

func runSession(args []string, out, said io.Writer) int {
	cmd := exec.Command("/bin/sh", "-c", args[len(args)-1])
	if slices.Contains(args, "-s") {
		cmd = exec.Command(sftpServer())
	}
	// A start file of the user may write something.
	if !slices.Contains(args, "-s") {
		fmt.Println("Welcome to this host")
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, said
	cmd.Dir, cmd.SysProcAttr = os.Getenv("HOME"), &syscall.SysProcAttr{Setsid: true}
	_ = cmd.Run()
	if cmd.ProcessState == nil {
		return 255
	}
	return max(cmd.ProcessState.ExitCode(), 0) | map[bool]int{true: 255}[cmd.ProcessState.ExitCode() < 0]
}

func record(args []string) {
	f, err := os.CreateTemp(os.Getenv(logEnv), "call")
	if err == nil {
		fmt.Fprintf(f, "%q\n%q\n", args, os.Environ())
		_ = f.Close()
	}
}

func waitForFile(name string) {
	for {
		if _, err := os.Stat(name); err == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func helper(prompt, hint string) *exec.Cmd {
	cmd := exec.Command(os.Getenv("SSH_ASKPASS"), prompt)
	cmd.Env = append(os.Environ(), hintEnv+"="+hint)
	return cmd
}

func askpass(prompt, hint string) (string, error) {
	out, err := helper(prompt, hint).Output()
	return strings.TrimSuffix(string(out), "\n"), err
}

// These files in the folder of logEnv let the ssh of a lost connection run on until something ends it. leftFile also
// lets it leave its socket behind.
const (
	lingerFile = "linger"
	leftFile   = "left"
)

// serveSessions listens at the socket as the master does, until the file "cut" ends the connection. With a login for
// every session it is the session.
func serveSessions(args []string) int {
	if slices.Contains(args, "ControlPath=none") {
		go func() {
			waitForFile(filepath.Join(os.Getenv(logEnv), "cut"))
			fmt.Fprintln(os.Stderr, "Timeout, server web1 not responding.")
			os.Exit(255)
		}()
		// What the host says passes through ssh, so nothing comes after its end.
		return runSession(args, struct{ io.Writer }{os.Stdout}, struct{ io.Writer }{os.Stderr})
	}
	path := args[slices.Index(args, "-S")+1]
	l, err := net.Listen("unix", path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 255
	}
	lose := make(chan struct{})
	go acceptSessions(l, lose)
	ended := make(chan os.Signal, 1)
	signal.Notify(ended, syscall.SIGTERM)
	go func() {
		waitForFile(filepath.Join(os.Getenv(logEnv), "cut"))
		ended <- syscall.SIGHUP
	}()
	if <-ended == syscall.SIGHUP {
		fmt.Fprintln(os.Stderr, "Timeout, server web1 not responding.")
	}
	has := func(name string) bool { return exists(filepath.Join(os.Getenv(logEnv), name)) }
	linger := has(lingerFile)
	l.(*net.UnixListener).SetUnlinkOnClose(!has(leftFile))
	_ = l.Close()
	close(lose)
	if linger {
		<-ended
	}
	return 255
}

// acceptSessions holds every connection until its other side or lose ends it. Without that the few that macOS keeps
// waiting would soon be too many.
func acceptSessions(l net.Listener, lose <-chan struct{}) {
	for {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		go func() { <-lose; _ = conn.Close() }()
		go func() { _, _ = io.Copy(io.Discard, conn); _ = conn.Close() }()
	}
}

// newClient answers every question with answer, or with errors.New("no") where it is nil.
func newClient(t *testing.T, answer func(context.Context, Question) ([]byte, error)) *client {
	t.Helper()
	c := &client{T: t, log: t.TempDir()}
	bin := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(self, filepath.Join(bin, "ssh")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv(logEnv, c.log)
	pool, err := NewPool()
	if err != nil {
		t.Fatal(err)
	}
	c.attach(pool, answer)
	t.Cleanup(c.pool.Close)
	return c
}

func (c *client) touch(name string) {
	c.Helper()
	if err := os.WriteFile(filepath.Join(c.log, name), nil, 0o600); err != nil {
		c.Fatal(err)
	}
}

func TestOneLoginServesEveryone(t *testing.T) {
	secret := "pa ss'w\"örd"
	given := []byte(secret)
	c := newClient(t, func(context.Context, Question) ([]byte, error) { return given, nil })
	if err := os.WriteFile(filepath.Join(c.log, secretFile), []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	var all sync.WaitGroup
	for range 5 {
		all.Go(func() {
			if err := c.connect("password"); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if err := c.connect("password"); err != nil {
		t.Error(err)
	}
	if got := c.questions(); len(got) != 1 || got[0] != (Question{Host: "password", Text: "me@password's password:"}) {
		t.Errorf("asked %+v", got)
	}
	// The pool reports the last state only after it has let the callers go.
	testwait.Until(t, 5*time.Second, "the states connecting and connected", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return slices.Equal(c.states, []State{Connecting, Connected})
	})

	if len(bytes.Trim(given, "\x00")) > 0 {
		t.Error("the answer stays in memory")
	}

	// The answer reaches nothing but ssh itself.
	if err := os.Remove(filepath.Join(c.log, secretFile)); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{c.log, c.pool.dir} {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			data, err := os.ReadFile(path)
			if strings.Contains(string(data), "örd") || strings.Contains(string(data), `örd`) {
				t.Errorf("%s holds the password", path)
			}
			return err
		})
		if err != nil {
			t.Error(err)
		}
	}
}

func TestWrongPassword(t *testing.T) {
	c := newClient(t, func(context.Context, Question) ([]byte, error) { return []byte("wrong-answer"), nil })
	err := c.connect("password")
	c.is(err, ErrLogin)
	if strings.Contains(err.Error(), "wrong-answer") {
		t.Errorf("the message holds the password: %v", err)
	}
	got := c.questions()
	if len(got) != 3 || got[0].Again || !got[1].Again || !got[2].Again {
		t.Errorf("asked %+v", got)
	}
}

func TestDeclinedQuestionEndsTheLogin(t *testing.T) {
	for _, host := range []string{"password", "new"} {
		c := newClient(t, nil)
		c.is(c.connect(host), ErrDeclined)
		if got := c.questions(); len(got) != 1 {
			t.Errorf("%s: asked %+v", host, got)
		}
		if s, err := c.pool.State(host); s != Disconnected || !errors.Is(err, ErrDeclined) {
			t.Errorf("%s: state %v, %v", host, s, err)
		}
	}
}

// TestDeclinedCountsAfterTheEndOfSSH has both at once, the declined question and an ssh that ended over it.
func TestDeclinedCountsAfterTheEndOfSSH(t *testing.T) {
	ctx, decline := context.WithCancelCause(t.Context())
	decline(ErrDeclined)
	m := &master{process: &process{host: "new", ended: make(chan struct{})}}
	close(m.ended)
	// Which of two ready cases a select takes is random.
	for range 100 {
		if err := m.wait(ctx); !errors.Is(err, ErrDeclined) {
			t.Fatalf("got %v", err)
		}
	}
}

func TestKindsOfQuestion(t *testing.T) {
	yes := func(context.Context, Question) ([]byte, error) { return nil, nil }
	c := newClient(t, yes)
	if err := c.connect("new"); err != nil {
		t.Error(err)
	}
	if got := c.questions(); len(got) != 1 || got[0].Kind != Trust || !strings.Contains(got[0].Text, "SHA256:abc") {
		t.Errorf("asked %+v", got)
	}
	c = newClient(t, nil)
	if err := c.connect("updated"); err != nil {
		t.Error(err)
	}
	if got := c.questions(); len(got) != 1 || got[0].Kind != Confirm {
		t.Errorf("asked %+v", got)
	}
}

func TestNoticeGoesWithItsReason(t *testing.T) {
	gone := make(chan struct{})
	var c *client
	c = newClient(t, func(ctx context.Context, q Question) ([]byte, error) {
		if q.Kind != Notice {
			t.Errorf("asked %+v", q)
		}
		c.touch("touched")
		<-ctx.Done()
		close(gone)
		return nil, ctx.Err()
	})
	if err := c.connect("touch"); err != nil {
		t.Error(err)
	}
	<-gone
}

// TestNoticeNobodyAskedFor has a touch that only a call in the background needs.
func TestNoticeNobodyAskedFor(t *testing.T) {
	if !ownWay {
		t.Skip("a shared connection asks once")
	}
	c := newClient(t, func(context.Context, Question) ([]byte, error) { return nil, nil })
	c.is(c.pool.Connect(fsys.Quiet(t.Context()), "touch"), fsys.ErrUnasked)
	if got := c.questions(); len(got) != 0 {
		t.Errorf("asked %+v", got)
	}
}

func TestFailures(t *testing.T) {
	c := newClient(t, nil)
	err := c.connect("changed")
	c.is(err, ErrKeyChanged)
	var e *Error
	if errors.As(err, &e) && e.Detail != "SHA256:new.\nOffending ED25519 key in /home/me/.ssh/known_hosts:7" {
		t.Errorf("detail %q", e.Detail)
	}
	c.is(c.connect("banner"), ErrLogin)
	err = c.connect("nowhere")
	c.is(err, ErrConnect)
	if !strings.Contains(err.Error(), "Could not resolve") {
		t.Errorf("error %v", err)
	}
	for _, host := range []string{"", "-oProxyCommand=x", "a b", "a/b"} {
		if err := c.connect(host); !errors.Is(err, fsys.ErrInvalid) {
			t.Errorf("host %q: %v", host, err)
		}
	}
	t.Setenv("PATH", t.TempDir())
	c.is(c.connect("web1"), ErrNoProgram)
}

func TestLostConnectionComesBack(t *testing.T) {
	c := newClient(t, nil)
	if err := c.connect("web1"); err != nil {
		t.Fatal(err)
	}
	c.touch("cut")
	c.waitState("web1", Disconnected)
	_, err := c.pool.State("web1")
	c.is(err, fsys.ErrDisconnected)
	if !strings.Contains(err.Error(), "not responding") {
		t.Errorf("error %v", err)
	}
	if err := os.Remove(filepath.Join(c.log, "cut")); err != nil {
		t.Fatal(err)
	}
	if err := c.connect("web1"); err != nil {
		t.Error(err)
	}
}

// TestLastOneWaitingEndsTheLogin also shows that someone who comes right after that gets a login of his own.
func TestLastOneWaitingEndsTheLogin(t *testing.T) {
	c := newClient(t, nil)
	left := errors.New("tab closed")
	ctx, cancel := context.WithCancelCause(t.Context())
	first, second := make(chan error, 1), make(chan error, 1)
	go func() { first <- c.pool.Connect(ctx, "slow") }()
	c.waitState("slow", Connecting)
	go func() { second <- c.connect("slow") }()
	testwait.Until(t, patience, "the second one to wait", func() bool {
		c.pool.mu.Lock()
		defer c.pool.mu.Unlock()
		return c.pool.hosts["slow"].login.waiting == 2
	})
	cancel(left)
	if err := <-first; !errors.Is(err, left) {
		t.Errorf("error %v", err)
	}
	if s, _ := c.pool.State("slow"); s != Connecting {
		t.Error("the login ended while someone waits for it")
	}
	c.touch("go")
	if err := <-second; err != nil {
		t.Error(err)
	}

	c = newClient(t, nil)
	ctx, cancel = context.WithCancelCause(t.Context())
	go func() { first <- c.pool.Connect(ctx, "slow") }()
	c.waitState("slow", Connecting)
	cancel(left)
	<-first
	go func() { second <- c.connect("slow") }()
	c.touch("go")
	if err := <-second; err != nil {
		t.Error(err)
	}
}

func TestCloseEndsEverything(t *testing.T) {
	c := newClient(t, nil)
	if err := c.connect("web1"); err != nil {
		t.Fatal(err)
	}
	pid := pidOf(c.pool, "web1")
	waiting := make(chan error, 1)
	go func() { waiting <- c.connect("slow") }()
	c.waitState("slow", Connecting)
	c.pool.Close()
	c.is(<-waiting, ErrClosed)
	c.is(c.connect("web1"), ErrClosed)
	c.groupEnds(pid)
	if _, err := os.Stat(c.pool.dir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the folder of the sockets stays: %v", err)
	}
}

func (c *client) groupEnds(pid int) {
	c.Helper()
	testwait.Until(c, patience, "the end of ssh", func() bool { return errors.Is(syscall.Kill(-pid, 0), syscall.ESRCH) })
}

func TestConnectionEndsWithAKilledProgram(t *testing.T) {
	c := newClient(t, nil)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), keepEnv+"=web1", ownEnv+"="+map[bool]string{true: "1"}[ownWay], "TMPDIR="+t.TempDir())
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	var result string
	_, err = fmt.Fscan(out, new(string), &pid, &result)
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if err != nil || result != "<nil>" {
		t.Fatalf("result %q, %v", result, err)
	}
	c.groupEnds(pid)
}

// TestQuestionsTakeOnlyTheirLogin asks over the channel with a wrong secret.
func TestQuestionsTakeOnlyTheirLogin(t *testing.T) {
	c := newClient(t, func(context.Context, Question) ([]byte, error) { return []byte("secret"), nil })
	base, err := c.pool.nextPath()
	if err != nil {
		t.Fatal(err)
	}
	q, err := newQuestions(base, "web1", c.pool.ask, func(error) {})
	if err != nil {
		t.Fatal(err)
	}
	defer q.close()
	ask := func(key string) (int, string) {
		t.Setenv(channelEnv, base)
		t.Setenv(secretEnv, key)
		var out strings.Builder
		code := Help([]string{"Password: "}, &out)
		return code, out.String()
	}
	for _, key := range []string{"", strings.Repeat("00", 32)} {
		if code, out := ask(key); code == 0 || out != "" {
			t.Errorf("key %q: code %d, output %q", key, code, out)
		}
	}
	_, key, _ := strings.Cut(q.env[1], "=")
	if code, out := ask(key); code != 0 || out != "secret\n" {
		t.Errorf("code %d, output %q", code, out)
	}
	if got := c.questions(); len(got) != 1 {
		t.Errorf("asked %+v", got)
	}
}

func TestArguments(t *testing.T) {
	c := newClient(t, nil)
	if err := c.connect("careless"); err == nil {
		t.Error("the fake knows no host careless")
	}
	calls, err := filepath.Glob(filepath.Join(c.log, "call*"))
	if err != nil {
		t.Fatal(err)
	}
	var all string
	for _, name := range calls {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		all += string(data)
	}
	if !strings.Contains(all, `"StrictHostKeyChecking=accept-new"`) {
		t.Errorf("a changed key could connect:\n%s", all)
	}
	for host, want := range map[string]string{
		"web1": "-- web1", "me@web1:2222": "-p 2222 -- me@web1", "fe80::1": "-- fe80::1", "web1:": "-- web1:",
	} {
		if got := strings.Join(destination(host), " "); got != want {
			t.Errorf("%s becomes %q, want %q", host, got, want)
		}
	}
}

func TestSettings(t *testing.T) {
	c := newClient(t, nil)
	got, err := c.pool.Settings(t.Context(), "web1")
	if err != nil || got.User != "me" || got.HostName != "web1.example" || got.Port != "22" || got.Jump != "" {
		t.Errorf("got %+v, %v", got, err)
	}
	if got := parseSettings("proxyjump bastion\nserveraliveinterval 30\n"); got.Jump != "bastion" || !got.alive {
		t.Errorf("got %+v", got)
	}
}

func TestHosts(t *testing.T) {
	home := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(home, ".ssh", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	config := filepath.Join(home, ".ssh", "config")
	if names, err := hostsIn(config, home); len(names) != 0 || err != nil {
		t.Errorf("without a configuration: %q, %v", names, err)
	}
	write("config", "# Host comment\nHost web1 web2 *.example !web3 db?\n  HostName 10.0.0.1\nHOST=\"db1\" # Host no\n"+
		"host = web1 cache\nInclude conf.d/* missing ~/.ssh/extra\nMatch host x\nHost -oProxyCommand=x last\n")
	write("conf.d/a", "Host inner\nInclude config\n")
	write("extra", "\tHost\textra\n")
	names, err := hostsIn(config, home)
	if want := []string{"web1", "web2", "db1", "cache", "inner", "last", "extra"}; !slices.Equal(names, want) || err != nil {
		t.Errorf("names %q, %v, want %q", names, err, want)
	}
	if err := syscall.Mkfifo(filepath.Join(home, ".ssh", "conf.d", "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	if names, err := hostsIn(config, home); len(names) != 7 || err == nil {
		t.Errorf("with a pipe: %q, %v", names, err)
	}
}
