package hosts_test

import (
	"context"
	"errors"
	"io"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall/hostinstalltest"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/hosts"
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
	// fail is how a login ends.
	fail error

	mu       sync.Mutex
	states   map[string]ssh.State
	errs     map[string]error
	connects []string
	answers  chan string

	// disks are the files of the hosts, an empty one where there is none.
	disks map[string]*memfs.FS
	// queue runs the installations, and started are the programs that got the terminal.
	queue   jobs.Queue
	started []string
	// releases are those of hostinstalltest unless the test sets others.
	releases hostinstall.Source
}

func (f *fake) options() hosts.Options {
	return hosts.Options{Connections: f, Connect: f.connect, Releases: f.releases, Announce: true, Jobs: &f.queue,
		Program: func(_ context.Context, host, path string) (tea.ExecCommand, error) {
			f.started = append(f.started, host+":"+path)
			return noProgram{}, nil
		},
		Exec: func(c tea.ExecCommand, done tea.ExecCallback) tea.Cmd {
			return func() tea.Msg { return done(c.Run()) }
		}}
}

// noProgram stands for a program at the terminal.
type noProgram struct{}

func (noProgram) Run() error          { return nil }
func (noProgram) SetStdin(io.Reader)  {}
func (noProgram) SetStdout(io.Writer) {}
func (noProgram) SetStderr(io.Writer) {}

// disk is the host behind its name.
func (f *fake) disk(host string) *memfs.FS {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.disks[host] == nil {
		files := memfs.New()
		files.Command = func(ctx context.Context, c fsys.Command) (int, error) {
			code, _ := hostinstalltest.Run(ctx, files, c)
			return code, nil
		}
		f.disks[host] = files
	}
	return f.disks[host]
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

// connect is what the folders of the test reach a host with.
func (f *fake) connect(ctx context.Context, host string) (fsys.FS, error) {
	if host == "" {
		return memfs.New(), nil
	}
	if state, _ := f.State(host); state == ssh.Connected {
		return f.disk(host), nil
	}
	f.mu.Lock()
	f.connects = append(f.connects, host)
	f.mu.Unlock()
	f.set(host, ssh.Connecting, nil)
	if f.question.Text != "" {
		q := f.question
		q.Host = host
		text, err := f.ask(ctx, q)
		if err != nil {
			text = []byte("error: " + err.Error())
		}
		f.answers <- string(text)
	}
	if f.fail != nil {
		f.set(host, ssh.Disconnected, f.fail)
		return nil, f.fail
	}
	f.set(host, ssh.Connected, nil)
	return f.disk(host), nil
}

func (f *fake) connected() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.connects)
}

func start(t *testing.T, f *fake, target tui.Target, width, height int) *tuitest.Screen {
	t.Helper()
	f.states, f.errs, f.answers = map[string]ssh.State{}, map[string]error{}, make(chan string, 4)
	if f.disks == nil {
		f.disks = map[string]*memfs.FS{}
	}
	if f.releases.Version == "" {
		f.releases = hostinstalltest.Releases()
	}
	t.Cleanup(func() { f.queue.Close(time.Second) })
	files := tuitest.Store(t, t.TempDir())
	return tuitest.NewAsync(t, tuitest.Plain, width, height, tui.Options{Store: files, Start: target,
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: f.connect, View: files.FolderView}), hosts.Area(f.options())}})
}

var (
	here = tui.Target{Path: "/"}
	web1 = tui.Target{Host: "web1", Path: "/srv"}
	list = tui.Target{Kind: hosts.Kind}
)

const fingerprint = "The authenticity of host 'web1 (192.0.2.7)' can't be established.\n" +
	"ED25519 key fingerprint is: SHA256:Vbn4bQ5n9hZ6v1wBqJ3r7uKcXo2TtYf8sLmPdRaEgHi\n" +
	"This key is not known by any other names.\nAre you sure you want to continue connecting (yes/no/[fingerprint])?"

func TestListOpensHosts(t *testing.T) {
	f := &fake{names: []string{"web1", "db1"}}
	s := start(t, f, here, 80, 24)
	s.Command("hosts")
	s.WaitFor("deploy@web1-internal:22 via bastion")
	s.Has("web1", "db1", "not connected")
	s.Press("down")
	s.WaitFor("deploy@db1-internal:22")
	s.Press("enter")
	s.WaitFor("db1 / ")
	s.Lacks("● not connected")
	s.Command("hosts")
	s.WaitFor("deploy@web1-internal:22")
	s.Press("n")
	s.Type("me@new:2222")
	s.Press("enter")
	s.WaitFor("me@new:2222 / ")
	s.Command("hosts")
	s.Press("n")
	s.Type("-oProxyCommand=x")
	s.Press("enter")
	s.Has("is no host")
}

func TestListSaysWhatIsMissing(t *testing.T) {
	s := start(t, &fake{available: ssh.ErrNoProgram}, list, 80, 24)
	s.WaitFor("This device has no ssh")
	if runtime.GOOS == "windows" {
		s.Has("OpenSSH Client")
	}
	s.Has("Your SSH configuration names no host")
	s = start(t, &fake{available: ssh.ErrOldProgram}, list, 80, 24)
	s.WaitFor("The ssh of this device is too old")
	if runtime.GOOS == "windows" {
		s.Has("OpenSSH Client")
	}
	s = start(t, &fake{names: []string{"web1"}, err: errors.New("conf.d/a: permission denied")}, list, 80, 24)
	s.WaitFor("conf.d/a: permission denied")
	s.Has("web1")
}

func TestTabExplainsAFailure(t *testing.T) {
	f := &fake{fail: &ssh.Error{Host: "web1", Kind: ssh.ErrConnect, Detail: "Timeout\x1b]0;x\a, server not responding."}}
	s := start(t, f, web1, 100, 24)
	s.WaitFor("qfiles cannot connect to")
	s.Has("not connected", "not responding", "R tries again", "▱ srv · web1")
	if strings.Contains(s.View(), "\x1b]0") {
		t.Errorf("the words of the host are not escaped:\n%q", s.View())
	}
	f.fail = nil
	s.Press("R")
	s.WaitFor("It does not exist.")
	s.Lacks("not connected")
	if f.connected() != 2 {
		t.Errorf("%d logins, want 2", f.connected())
	}
	f.set("web1", ssh.Disconnected, nil)
	s.WaitFor("● not connected")
	s.Click("● not connected")
	s.WaitFor("Hosts]")
}

func TestTabExplainsALoginNobodyAskedFor(t *testing.T) {
	f := &fake{fail: &ssh.Error{Host: "web1", Kind: fsys.ErrUnasked}}
	s := start(t, f, web1, 100, 24)
	s.WaitFor("web1 wants another login")
}

func TestTabExplainsAMissingProgram(t *testing.T) {
	s := start(t, &fake{fail: &ssh.Error{Host: "web1", Kind: ssh.ErrNoProgram}}, web1, 100, 24)
	s.WaitFor("This device has no ssh.")
	s.Lacks("%!")
	s.Command("language")
	s.Press("R")
	s.WaitFor("Auf diesem Gerät fehlt")
	s.Lacks("%!")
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

// TestPasswordAgain explains once why a connected host asks.
func TestPasswordAgain(t *testing.T) {
	f := &fake{}
	s := start(t, f, web1, 100, 30)
	for _, c := range []struct{ more, explains bool }{{false, false}, {true, true}, {true, false}} {
		got := make(chan error, 1)
		go func() {
			_, err := f.ask(t.Context(), ssh.Question{Host: "web1", Text: "me@web1's password:", More: c.more})
			got <- err
		}()
		s.WaitFor("me@web1's password:")
		if c.explains {
			s.Has("logs in again", "With a key in the vault")
		} else {
			s.Lacks("logs in again")
		}
		s.Press("enter")
		if err := <-got; err != nil {
			t.Error(err)
		}
		for strings.Contains(s.Text(), "password:") {
			s.Receive()
		}
	}
}

func TestQuestionOfAClosedTab(t *testing.T) {
	f := &fake{question: ssh.Question{Text: "me@web1's password:"}}
	s := start(t, f, web1, 100, 24)
	s.WaitFor("me@web1's password:")
	s.Press("esc")
	if got := <-f.answers; got != "error: declined" {
		t.Errorf("got %q", got)
	}

	// While a tab takes text, the question waits outside, and it goes with those who need it.
	f.names = []string{"web1"}
	s = start(t, f, list, 100, 24)
	s.WaitFor("deploy@web1")
	s.Press("/")
	ctx, cancel := context.WithCancel(t.Context())
	go func() { _, _ = f.connect(ctx, "web1") }()
	s.WaitFor("question: F8")
	s.Type("we")
	s.Press("enter", "enter")
	select {
	case got := <-f.answers:
		t.Fatalf("a stray key answered: %q", got)
	default:
	}
	s.Has("me@web1's password:")
	cancel()
	<-f.answers
	for strings.Contains(s.Text(), "password:") {
		s.Receive()
	}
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
		{name: "list-80-en", target: list, width: 80, height: 24, until: "connected      not installed"},
		{name: "list-80-de", target: list, width: 80, height: 24, german: true, until: "verbunden   nicht installiert"},
		{name: "trust-80-en", target: web1, width: 80, height: 24, question: trust, until: "SHA256"},
		{name: "trust-80-de", target: web1, width: 80, height: 24, german: true, question: trust, until: "SHA256"},
		{name: "password-80-en", target: web1, width: 80, height: 24, question: secret, until: "password:"},
		{name: "password-40-de", target: web1, width: 40, height: 20, german: true, question: secret, until: "password:"},
		{name: "changed-80-en", target: web1, width: 80, height: 24, failed: changed, until: "SHA256"},
		{name: "changed-80-de", target: web1, width: 80, height: 24, german: true, failed: changed, until: "SHA256"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fake{names: []string{"web1", "db1", "bastion"}, question: c.question, fail: c.failed}
			s := start(t, f, here, c.width, c.height)
			s.WaitFor("home/")
			if c.german {
				s.Command("language")
				s.WaitFor("ausgewählt")
			}
			f.set("db1", ssh.Connected, nil)
			s.Command("hosts")
			s.WaitFor("deploy@web1")
			if c.target != list {
				s.Press("enter")
			}
			s.WaitFor(c.until)
			s.Golden(c.name)
		})
	}
}

func TestALostConnectionIsKeptInTheMessages(t *testing.T) {
	f := &fake{names: []string{"web1"}}
	s := start(t, f, list, 110, 30)
	s.WaitFor("deploy@web1-internal")
	f.set("web1", ssh.Connected, nil)
	s.Drain()
	f.set("web1", ssh.Disconnected, fsys.ErrDisconnected)
	s.Drain()
	s.Has("The connection to web1 is lost.", "1 message")
	s.Wait(kit.ToastDuration)
	s.Press(`"`)
	s.Has("The connection to web1 is lost.")
}
