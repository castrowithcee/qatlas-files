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
