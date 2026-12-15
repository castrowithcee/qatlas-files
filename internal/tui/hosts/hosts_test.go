package hosts_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/hosts"
	"github.com/castrowithcee/qatlas-files/internal/tui/place"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// fake is a set of connections whose states the test sets. A login asks question where that has a text.
type fake struct {
	names     []string
	err       error
	available error
	question  ssh.Question

	ask     ssh.Asker
	changed func(string)

	mu       sync.Mutex
	states   map[string]ssh.State
	errs     map[string]error
	connects []string
	answers  chan string
}

func (f *fake) Attach(ask ssh.Asker, changed func(string)) { f.ask, f.changed = ask, changed }
func (f *fake) Hosts() ([]string, error)                   { return f.names, f.err }
func (f *fake) Available() error                           { return f.available }
func (f *fake) Settings(_ context.Context, host string) (ssh.Settings, error) {
	return ssh.Settings{User: "deploy", HostName: host + "-internal", Port: "22", Jump: "bastion"}, nil
}

func (f *fake) State(host string) (ssh.State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.states[host], f.errs[host]
}

func (f *fake) set(host string, s ssh.State, err error) {
	f.mu.Lock()
	f.states[host], f.errs[host] = s, err
	f.mu.Unlock()
	f.changed(host)
}

func (f *fake) Connect(ctx context.Context, host string) error {
	f.mu.Lock()
	f.connects = append(f.connects, host)
	f.mu.Unlock()
	f.set(host, ssh.Connecting, nil)
	if f.question.Text == "" {
		return nil
	}
	q := f.question
	q.Host = host
	text, err := f.ask(ctx, q)
	if err != nil {
		text = "error: " + err.Error()
	}
	f.answers <- text
	return err
}

func (f *fake) connected() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.connects)
}

func start(t *testing.T, f *fake, target tui.Target, width, height int) *tuitest.Screen {
	t.Helper()
	f.states, f.errs, f.answers = map[string]ssh.State{}, map[string]error{}, make(chan string, 4)
	return tuitest.New(t, tuitest.Plain, width, height, tui.Options{Start: target,
		Areas: []func(*tui.Shell) tui.Area{place.Area, hosts.Area(f)}})
}

var (
	here = tui.Target{Path: "/srv"}
	web1 = tui.Target{Host: "web1", Path: "/srv"}
	list = tui.Target{Kind: hosts.Kind}
)

const fingerprint = "The authenticity of host 'web1 (192.0.2.7)' can't be established.\n" +
	"ED25519 key fingerprint is: SHA256:Vbn4bQ5n9hZ6v1wBqJ3r7uKcXo2TtYf8sLmPdRaEgHi\n" +
	"This key is not known by any other names.\nAre you sure you want to continue connecting (yes/no/[fingerprint])?"

func TestListOpensHosts(t *testing.T) {
	f := &fake{names: []string{"web1", "db1"}}
	s := start(t, f, here, 80, 24)
	s.Press("H")
	s.Has("web1", "db1", "deploy@web1-internal:22 via bastion")
	f.set("db1", ssh.Connected, nil)
	s.Receive()
	s.Has("connected")
	s.Press("down")
	s.Has("deploy@db1-internal:22")
	s.Press("enter")
	s.Has("db1: place")
	s.Press("H", "n")
	s.Type("me@new:2222")
	s.Press("enter")
	s.Has("me@new:2222: place")
	s.Press("H", "n")
	s.Type("-oProxyCommand=x")
	s.Press("enter")
	s.Has("is no host")
}

func TestListSaysWhatIsMissing(t *testing.T) {
	s := start(t, &fake{available: ssh.ErrNoProgram}, list, 80, 24)
	s.Has("This device has no ssh", "Your SSH configuration names no host")
	s = start(t, &fake{names: []string{"web1"}, err: errors.New("conf.d/a: permission denied")}, list, 80, 24)
	s.Has("conf.d/a: permission denied", "web1")
}

func TestTabShowsTheConnection(t *testing.T) {
	f := &fake{}
	s := start(t, f, web1, 100, 24)
	s.WaitFor("● connecting")
	s.Has("Connecting to web1")
	f.set("web1", ssh.Connected, nil)
	s.WaitFor("qfiles does not show the content")
	s.Press("O")
	s.Has("The connection is already there")
	f.set("web1", ssh.Disconnected, &ssh.Error{Host: "web1", Kind: fsys.ErrDisconnected, Detail: "Timeout\x1b]0;x\a, server not responding."})
	s.WaitFor("The connection to web1 is lost.")
	s.Has("not connected", "server not responding", "O connects again", "◆ srv · web1")
	if strings.Contains(s.View(), "\x1b]0") {
		t.Errorf("the words of the host are not escaped:\n%q", s.View())
	}
	before := f.connected()
	s.Press("O")
	testwait.Until(t, 5*time.Second, "the new login", func() bool { return f.connected() == before+1 })
	s.Press("L")
	f.set("web1", ssh.Disconnected, &ssh.Error{Host: "web1", Kind: ssh.ErrKeyChanged, Detail: "SHA256:new"})
	s.WaitFor("SHA256:new")
	s.Has("anderen Schlüssel")
}

func TestPassword(t *testing.T) {
	f := &fake{question: ssh.Question{Text: "Welcome\nme@web1's password:", Again: true}}
	s := start(t, f, web1, 100, 24)
	s.WaitFor("me@web1's password:")
	s.Has("Welcome", "For the connection to web1", "The last answer was wrong", "does not keep it")
	s.Type("hunter2")
	s.Lacks("hunter2")
	s.Press("enter")
	if got := <-f.answers; got != "hunter2" {
		t.Errorf("got %q", got)
	}
}

func TestClosedTabTakesItsQuestionAlong(t *testing.T) {
	f := &fake{question: ssh.Question{Text: "me@web1's password:"}}
	s := start(t, f, web1, 100, 24)
	s.WaitFor("me@web1's password:")
	s.Press("esc")
	if got := <-f.answers; got != "error: declined" {
		t.Errorf("got %q", got)
	}

	// While a tab takes text, the question waits outside and goes with its tab.
	s = start(t, f, list, 100, 24)
	s.Press("/")
	go func() { _ = f.Connect(t.Context(), "web1") }()
	s.WaitFor("question: F8")
	s.Type("y")
	s.Press("enter", "enter")
	select {
	case got := <-f.answers:
		t.Fatalf("a stray key answered: %q", got)
	default:
	}
	s.Press("f8")
	s.Has("me@web1's password:")
}

func TestGoldenScreens(t *testing.T) {
	trust := ssh.Question{Kind: ssh.Trust, Text: fingerprint}
	secret := ssh.Question{Text: "deploy@web1's password:"}
	changed := &ssh.Error{Host: "web1", Kind: ssh.ErrKeyChanged, Detail: "SHA256:Vbn4bQ5n9hZ6v1wBqJ3r7uKcXo2TtYf8sLmPdRaEgHi\nOffending ED25519 key in /home/me/.ssh/known_hosts:7"}
	for _, c := range []struct {
		name          string
		target        tui.Target
		width, height int
		german        bool
		question      ssh.Question
		failed        error
		until         string
	}{
		{name: "list-80-en", target: list, width: 80, height: 24},
		{name: "list-80-de", target: list, width: 80, height: 24, german: true},
		{name: "trust-80-en", target: web1, width: 80, height: 24, question: trust, until: "SHA256"},
		{name: "trust-80-de", target: web1, width: 80, height: 24, german: true, question: trust, until: "SHA256"},
		{name: "password-80-en", target: web1, width: 80, height: 24, question: secret, until: "password:"},
		{name: "password-40-de", target: web1, width: 40, height: 20, german: true, question: secret, until: "password:"},
		{name: "changed-80-en", target: web1, width: 80, height: 24, failed: changed, until: "SHA256"},
		{name: "changed-80-de", target: web1, width: 80, height: 24, german: true, failed: changed, until: "SHA256"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fake{names: []string{"web1", "db1", "bastion"}}
			s := start(t, f, here, c.width, c.height)
			if c.german {
				s.Press("L", "esc")
			}
			f.set("db1", ssh.Connected, nil)
			s.Receive()
			f.question = c.question
			if c.target == list {
				s.Press("H")
			} else {
				s.Press("H", "enter")
			}
			if c.failed != nil {
				testwait.Until(t, 5*time.Second, "the login", func() bool { return f.connected() == 1 })
				f.set("web1", ssh.Disconnected, c.failed)
			}
			if c.until != "" {
				s.WaitFor(c.until)
			}
			s.Golden(c.name)
		})
	}
}
