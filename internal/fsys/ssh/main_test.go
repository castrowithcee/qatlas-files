package ssh

import (
	"context"
	"fmt"
	"os"
	"testing"
)

const (
	// keepEnv makes the test binary connect to the host it names and stay until it is killed.
	keepEnv = "QFILES_TEST_KEEP"
	// ownEnv says in that case that every session logs in itself, and configEnv names the configuration of ssh.
	ownEnv    = "QFILES_TEST_OWN"
	configEnv = "QFILES_TEST_CONFIG"
)

// ownWay says that the pools of the tests let every session log in itself.
var ownWay = ownLogins

// standIn runs another program in place of the tests where this binary was started as one.
var standIn = func() (code int, is bool) { return 0, false }

// TestMain runs all tests once for each way that this system knows, so also the one of Windows elsewhere.
func TestMain(m *testing.M) {
	if code, is := standIn(); is {
		os.Exit(code)
	}
	if Helping() {
		os.Exit(Help(os.Args[1:], os.Stdout))
	}
	if program := os.Getenv(programEnv); program != "" {
		runAtTerminal(program)
		os.Exit(0)
	}
	if host := os.Getenv(keepEnv); host != "" {
		p, err := NewPool()
		if err == nil {
			p.ownLogins, p.config = os.Getenv(ownEnv) != "", os.Getenv(configEnv)
			err = p.Connect(context.Background(), host)
		}
		pid := 0
		if err == nil {
			pid = pidOf(p, host)
		}
		fmt.Printf("connected %d %v\n", pid, err)
		select {}
	}
	code := m.Run()
	if code == 0 && !ownWay {
		ownWay = true
		fmt.Println("Again with a login for every session.")
		code = m.Run()
	}
	os.Exit(code)
}

// pidOf is the process that holds the connection to a host.
func pidOf(p *Pool, host string) int {
	switch c := p.link(host).(type) {
	case *master:
		return c.cmd.Process.Pid
	case *direct:
		return c.files.cmd.Process.Pid
	}
	return 0
}
