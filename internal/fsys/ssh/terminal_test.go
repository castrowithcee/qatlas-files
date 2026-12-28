package ssh

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/ptytest"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const (
	// programEnv makes the test binary run a program of the host "web" at its terminal. With passwordEnv it answers the
	// questions of the interface.
	programEnv  = "QFILES_TEST_PROGRAM"
	passwordEnv = "QFILES_TEST_PASSWORD"
)

func runAtTerminal(program string) {
	p, err := NewPool()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer p.Close()
	p.ownLogins, p.config = os.Getenv(ownEnv) != "", os.Getenv(configEnv)
	p.Attach(func(context.Context, Question) ([]byte, error) { return []byte(os.Getenv(passwordEnv)), nil }, func(string) {})
	t, err := p.Host("web").Program(context.Background(), program)
	if err == nil {
		t.SetStdin(os.Stdin)
		t.SetStdout(os.Stdout)
		t.SetStderr(os.Stderr)
		err = t.Run()
	}
	fmt.Printf("ended with %v\n", err)
}

// atTerminal runs the shell of a host in dir without a real terminal.
func (c *client) atTerminal(host, dir string) {
	c.Helper()
	_, at := shellFiles(dir)
	shell, err := c.pool.Host(host).Shell(c.Context(), at)
	if err != nil {
		c.Fatal(err)
	}
	var out, said strings.Builder
	shell.SetStdin(strings.NewReader("echo \"in $PWD\"\nexit 7\n"))
	shell.SetStdout(&out)
	shell.SetStderr(&said)
	if err := shell.Run(); err != nil || !strings.Contains(out.String(), "/"+path.Base(at)+"\n") {
		c.Errorf("the shell in %q says %q and %q, %v", at, out.String(), said.String(), err)
	}
}

func TestRealShell(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	v := c.visit(c.use(""), nil)
	dir := filepath.Join(t.TempDir(), "it's a $HOME")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	v.atTerminal("web", dir)

	// The way there fails, which the shell cannot do this way.
	if !ownWay {
		return
	}
	shell, err := v.pool.Host("web").Shell(t.Context(), "/")
	if err != nil {
		t.Fatal(err)
	}
	_ = c.listen.Close()
	v.is(shell.Run(), ErrConnect)
}

// program puts a script on the host and starts the test binary for it at a terminal.
func (c *counterpart) program(script, config string) *ptytest.Terminal {
	c.Helper()
	dir := c.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "program"), []byte("#!/bin/sh\n"+script+"\n"), 0o700); err != nil {
		c.Fatal(err)
	}
	_, at := shellFiles(dir)
	self, err := os.Executable()
	if err != nil {
		c.Fatal(err)
	}
	env := append(os.Environ(), programEnv+"="+at+"/program", ownEnv+"="+map[bool]string{true: "1"}[ownWay],
		configEnv+"="+config, passwordEnv+"="+c.password)
	term, err := ptytest.Start(ptytest.Command{Path: self, Env: env, Size: ptytest.Size{Columns: 200, Rows: 30}})
	if err != nil {
		c.Fatal(err)
	}
	c.Cleanup(func() { _ = term.Close() })
	return term
}

// TestRealPasswordAtTheTerminal types the password for the ssh that has the terminal.
func TestRealPasswordAtTheTerminal(t *testing.T) {
	if !ownWay {
		t.Skip("a shared connection asks once")
	}
	c := newCounterpart(t)
	c.know()
	term := c.program("echo at the terminal", c.use("Host *\nPreferredAuthentications password\n"))
	limit := testwait.Scaled(patience)
	if err := term.WaitForText(limit, "password:"); err != nil {
		t.Fatalf("%v\n%q", err, term.Output())
	}
	if strings.Contains(term.Output(), "at the terminal") {
		t.Fatalf("no question:\n%q", term.Output())
	}
	if _, err := term.Write([]byte(c.password + "\r")); err != nil {
		t.Fatal(err)
	}
	code, err := term.Wait(limit)
	if out := term.Output(); err != nil || code != 0 || !strings.Contains(out, "at the terminal") || !strings.Contains(out, "ended with <nil>") ||
		strings.Contains(out, c.password) {
		t.Errorf("code %d, %v\n%q", code, err, out)
	}
	if got := c.counted(); got != 2 {
		t.Errorf("%d logins, want 2", got)
	}
}

// TestRealEndAtTheTerminal kills the program while a program of the host has its terminal.
func TestRealEndAtTheTerminal(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	term := c.program("echo at the terminal; cat", c.use(""))
	if err := term.WaitForText(testwait.Scaled(patience), "at the terminal"); err != nil {
		t.Fatalf("%v\n%q", err, term.Output())
	}
	if err := term.Kill(); err != nil {
		t.Fatal(err)
	}
	testwait.Until(t, patience, "the end of every ssh", func() bool { return c.open() == 0 })
}
