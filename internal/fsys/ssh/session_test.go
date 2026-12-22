//go:build unix

package ssh

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// TestContract checks the whole way: files and commands over sessions of one connection.
func TestContract(t *testing.T) {
	if sftpServer() == "" {
		t.Skip("this device has no sftp-server")
	}
	t.Setenv("HOME", t.TempDir())
	c := newClient(t, nil)
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		f := sftp.New(c.pool.Host("web1"))
		t.Cleanup(f.Close)
		return fsystest.Target{FS: f, Dir: t.TempDir(), Root: os.Geteuid() == 0, UTF8Only: runtime.GOOS == "darwin", Link: os.Link}
	})
}

// TestCommandInEveryShell gives the line for the host to every shell of this device.
func TestCommandInEveryShell(t *testing.T) {
	args := []string{"printf", "%s|", "it's", `a\b\\c`, "$HOME `x` !1 %d", "line\nbreak", "ä\xff", "", "*", "~"}
	line, err := remoteCommand("MARK", fsys.Command{Args: args, Dir: "/"})
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Join(args[2:], "|") + "|"
	for _, shell := range []string{"sh", "bash", "dash", "zsh", "fish", "ksh", "tcsh", "csh"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		out, err := exec.Command(path, "-c", line).Output()
		_, got, _ := strings.Cut(string(out), "\n")
		if err != nil || got != want {
			t.Errorf("%s: %q, %v, want %q", shell, got, err, want)
		}
	}
}

func TestCommandsNeverLogIn(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	c := newClient(t, nil)
	h := c.pool.Host("web1")
	// Its input ends with the connection, so nothing is left behind.
	input, end := io.Pipe()
	defer end.Close()
	run := func(script string) (int, error) {
		return h.Run(t.Context(), fsys.Command{Args: []string{"sh", "-c", script}, Stdin: input})
	}
	if code, err := run("exit 255"); code != 255 || err != nil {
		t.Errorf("code %d, %v", code, err)
	}
	ended := make(chan error, 1)
	go func() { _, err := run("echo up >" + filepath.Join(c.log, "up") + "; cat"); ended <- err }()
	waitForFile(filepath.Join(c.log, "up"))
	c.touch("cut")
	if err := <-ended; !errors.Is(err, fsys.ErrDisconnected) {
		t.Errorf("error %v", err)
	}
	if err := os.Remove(filepath.Join(c.log, "cut")); err != nil {
		t.Fatal(err)
	}
	// The next command connects again.
	if code, err := run("exit 3"); code != 3 || err != nil {
		t.Errorf("code %d, %v", code, err)
	}

	declined := c.pool.Host("password")
	_, err := declined.Run(t.Context(), fsys.Command{Args: []string{"true"}})
	if !errors.Is(err, fsys.ErrDisconnected) || !errors.Is(err, ErrDeclined) {
		t.Errorf("error %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := declined.Serve(ctx); err == nil {
		t.Error("a service without a connection")
	}
}

// nextCalls are the ways to a session of its own.
var nextCalls = map[string]func(t *testing.T, h *Host) error{
	"command": func(t *testing.T, h *Host) error {
		ran := filepath.Join(t.TempDir(), "ran")
		code, err := h.Run(t.Context(), fsys.Command{Args: []string{"sh", "-c", "echo once >>" + ran + "; exit 3"}})
		if got, _ := os.ReadFile(ran); code != 3 || string(got) != "once\n" {
			t.Errorf("code %d, the command ran as %q", code, got)
		}
		return err
	},
	"files": func(t *testing.T, h *Host) error {
		if sftpServer() == "" {
			t.Skip("this device has no sftp-server")
		}
		files := sftp.New(h)
		t.Cleanup(files.Close)
		_, err := files.Stat(t.Context(), t.TempDir())
		return err
	},
	"script": func(t *testing.T, h *Host) error {
		s, err := h.Start(t.Context(), "echo ready", io.Discard)
		if err != nil {
			return err
		}
		defer s.Close()
		if said, err := io.ReadAll(s); !strings.HasSuffix(string(said), "ready\n") {
			t.Errorf("the script said %q, %v", said, err)
		}
		return nil
	},
}

// TestNextCallWhileSSHIsEnding has an ssh that has lost its connection and still runs.
func TestNextCallWhileSSHIsEnding(t *testing.T) {
	if ownWay {
		t.Skip("here no session depends on another ssh")
	}
	for name, call := range nextCalls {
		for _, socket := range []string{lingerFile, leftFile} {
			t.Run(name+"/"+socket, func(t *testing.T) {
				t.Setenv("HOME", t.TempDir())
				c := newClient(t, nil)
				h := c.pool.Host("web1")
				c.touch(lingerFile)
				c.touch(socket)
				old := c.loseDuringCommand(h)
				if err := call(t, h); err != nil {
					t.Errorf("the next call: %v", err)
				}
				if pidOf(c.pool, "web1") == old {
					t.Error("the lost connection stays in use")
				}
				c.groupEnds(old)
				if s, err := c.pool.State("web1"); s != Connected {
					t.Errorf("state %v, %v", s, err)
				}
			})
		}
	}
}

// loseDuringCommand ends the connection to h while a command runs, and returns the process that held it.
func (c *client) loseDuringCommand(h *Host) int {
	c.Helper()
	ended := make(chan error, 1)
	input, end := io.Pipe()
	defer end.Close()
	go func() {
		_, err := h.Run(c.Context(), fsys.Command{Args: []string{"sh", "-c", "echo up >" + filepath.Join(c.log, "up") + "; cat"}, Stdin: input})
		ended <- err
	}()
	waitForFile(filepath.Join(c.log, "up"))
	held := pidOf(c.pool, h.name)
	c.touch("cut")
	if err := <-ended; !errors.Is(err, fsys.ErrDisconnected) {
		c.Errorf("the command during the loss: %v", err)
	}
	if err := os.Remove(filepath.Join(c.log, "cut")); err != nil {
		c.Fatal(err)
	}
	return held
}

// TestCloseEndsAReplacedConnection closes the pool right after a connection has taken the place of a lost one.
func TestCloseEndsAReplacedConnection(t *testing.T) {
	if ownWay {
		t.Skip("here no session depends on another ssh")
	}
	c := newClient(t, nil)
	if err := c.connect("web1"); err != nil {
		t.Fatal(err)
	}
	old, lost := pidOf(c.pool, "web1"), c.pool.link("web1")
	c.touch(lingerFile)
	c.touch("cut")
	testwait.Until(t, patience, "the loss of the connection", func() bool { return !lost.alive() })
	if s, _ := c.pool.State("web1"); s != Connected {
		t.Fatalf("ssh has ended already, state %v", s)
	}
	if err := os.Remove(filepath.Join(c.log, "cut")); err != nil {
		t.Fatal(err)
	}
	if err := c.connect("web1"); err != nil {
		t.Fatal(err)
	}
	// A command that ended with the lost connection must not take the new one for its own.
	if c.pool.Host("web1").reachable(t.Context(), lost.(*master)) {
		t.Error("the lost connection counts as standing")
	}
	closed := make(chan struct{})
	go func() { c.pool.Close(); close(closed) }()
	testwait.Until(t, patience, "the end of the pool", func() bool {
		select {
		case <-closed:
			return true
		default:
			return false
		}
	})
	c.groupEnds(old)
}

// TestScriptTalks gives a script input in two steps.
func TestScriptTalks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	c := newClient(t, nil)
	said := &tail{}
	s, err := c.pool.Host("web1").Start(t.Context(), `read -r a; echo "it's $a" >&2; echo ready; cat`, said)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	out := bufio.NewReader(s)
	expect := func(send, want string) {
		t.Helper()
		if _, err := io.WriteString(s, send); err != nil {
			t.Fatal(err)
		}
		for {
			line, err := out.ReadString('\n')
			if err != nil {
				t.Fatalf("%v before %q", err, want)
			}
			if line == want {
				return
			}
		}
	}
	expect("100%\n", "ready\n")
	expect("more\n", "more\n")
	_ = s.Close()
	if said.String() != "it's 100%\n" {
		t.Errorf("the script said %q", said.String())
	}
}
