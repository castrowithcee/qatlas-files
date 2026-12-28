package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/pkg/sftp"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
)

// programs are the programs of an invented host. No real one runs. What it does not know is not installed.
type programs struct {
	// refuses names the git command that fails, and says what its hooks say.
	refuses, says string
}

func (p *programs) run(ctx context.Context, c fsys.Command) (int, error) {
	if c.Args[0] == "sh" {
		return p.shell(ctx, c)
	}
	at := slices.Index(c.Args, "git")
	if at < 0 {
		return 127, fsys.ErrNotExist
	}
	args := c.Args[at+1:]
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if args[0] == "-c" {
			args = args[1:]
		}
		args = args[1:]
	}
	return p.git(c, args)
}

func (p *programs) shell(ctx context.Context, c fsys.Command) (int, error) {
	script := c.Args[2]
	switch {
	case strings.Contains(script, "id -u"):
		fmt.Fprintf(c.Stdout, "%d\n%d\n", memfs.UID, memfs.GID)
	case strings.Contains(script, "wait"):
		fmt.Fprintln(c.Stdout, "working on something that takes more words than a narrow terminal has room for")
		<-ctx.Done()
		return 0, context.Cause(ctx)
	default:
		for i := range 40 {
			fmt.Fprintf(c.Stdout, "line %d of the output, which is wider than a narrow terminal\n", i+1)
		}
	}
	return 0, nil
}

// The invented repository. A NUL ends each record, as with the option -z.
const (
	commit1 = "1111111111111111111111111111111111111111"
	commit2 = "2222222222222222222222222222222222222222"
	hashes  = "100644 100644 100644 " + commit1 + " " + commit2
	// raw starts a record of git diff-tree, which names two modes and two hashes before the kind.
	raw = ":100644 100644 " + commit1 + " " + commit2 + " "

	gitStatus = "# branch.oid " + commit2 + "\x00# branch.head main\x00# branch.upstream origin/main\x00# branch.ab +1 -1\x00" +
		"1 M. N... " + hashes + " ready.txt\x001 .M N... " + hashes + " notes.txt\x00? new.txt\x00"
	gitLog = commit2 + "\x00" + commit1 + "\x00Bea\x001000000000\x00HEAD -> main, origin/main\x00Second commit\x00It has a body.\n\x00" +
		commit1 + "\x00\x00Bea\x00900000000\x00\x00First commit\x00\x00"
	gitDiff = "diff --git a/notes.txt b/notes.txt\nindex 1111111..2222222 100644\n--- a/notes.txt\n+++ b/notes.txt\n" +
		"@@ -1,3 +1,3 @@\n first\n-second\n+changed\n third\n@@ -20,3 +20,4 @@\n a\n b\n+added\n c\n"
	gitRefs = "refs/heads/main\x00*\x00refs/remotes/origin/main\x00\x00main\x001000000000\x00Second commit\n" +
		"refs/heads/feature\x00 \x00\x00\x00feature\x00900000000\x00First commit\n" +
		"refs/remotes/origin/other\x00 \x00\x00\x00other\x00900000000\x00First commit\n"
)

// gitBlame is the porcelain blame of the 80 lines of the invented notes: the first ten are from the second commit, which has one before it.
func gitBlame() string {
	var out strings.Builder
	for i := range 80 {
		id, details := commit1, ""
		if i < 10 {
			id = commit2
		}
		if i == 0 || i == 10 {
			details = "author Bea\nauthor-time 1000000000\nsummary A commit\nfilename notes.txt\n"
			if i == 0 {
				details += "previous " + commit1 + " notes.txt\n"
			} else {
				details += "boundary\n"
			}
		}
		fmt.Fprintf(&out, "%s %d %d 1\n%s\tline %s of the notes\n", id, i+1, i+1, details, strings.Repeat("x", i))
	}
	return out.String()
}

// gitSays are the answers of git by the beginning of the command, the first that fits.
var gitSays = []struct{ command, says string }{
	{"rev-parse --is-inside-work-tree", "true\n\n"},
	{"rev-parse", commit2 + "\n"},
	{"merge-base", commit1 + "\n"},
	{"ls-tree -z --name-only", "notes.txt\x00"},
	{"ls-tree", "100644 blob " + commit1 + "\tnotes.txt\x00"},
	{"cat-file", "an older line\n"},
	{"blame", gitBlame()},
	{"symbolic-ref", "main\n"},
	{"status", gitStatus},
	{"log", gitLog},
	{"diff-tree -r --root --no-commit-id --find-renames -z --raw", raw + "M\x00notes.txt\x00" + raw + "M\x00ready.txt\x00"},
	{"diff-tree -r --root --no-commit-id --find-renames -z --numstat", "1\t1\tnotes.txt\x001\t1\tready.txt\x00"},
	{"diff", gitDiff},
	{"config", "core.hookspath\n/dev/null\x00"},
	{"remote", "origin\n"},
	{"for-each-ref --count=1 --contains", "refs/remotes/origin/main\n"},
	{"for-each-ref --format=%(HEAD)", "*\x00origin\x00refs/heads/main\x00\n"},
	{"for-each-ref", gitRefs},
	{"rev-list", "commit " + commit2 + "\nSecond commit\n"},
	{"check-attr", "notes.txt\x00filter\x00unspecified\x00"},
	{"commit", "[main 3333333] Third commit\n"},
}

func (p *programs) git(c fsys.Command, args []string) (int, error) {
	line := strings.Join(args, " ")
	if args[0] == p.refuses {
		fmt.Fprintln(c.Stderr, "fatal: the invented repository refuses this")
		return 1, nil
	}
	if strings.Contains(line, "MERGE_HEAD") {
		return 1, nil // no merge is under way
	}
	if args[0] == "commit" && p.says != "" {
		fmt.Fprintln(c.Stderr, p.says)
	}
	for _, one := range gitSays {
		if strings.HasPrefix(line, one.command) {
			if c.Stdout != nil {
				_, _ = io.WriteString(c.Stdout, one.says)
			}
			break
		}
	}
	return 0, nil
}

// network holds the invented remote hosts. No ssh runs: "web" answers after the questions, and no other host does.
type network struct {
	names     []string
	files     map[string]*memfs.FS
	questions []ssh.Question

	ask     ssh.Asker
	changed func(string)
	mu      sync.Mutex
	states  map[string]ssh.State
	errs    map[string]error
}

func (n *network) Attach(ask ssh.Asker, changed func(string)) { n.ask, n.changed = ask, changed }
func (n *network) AttachKeys(ssh.Keys)                        {}
func (n *network) Hosts() ([]string, error)                   { return n.names, nil }
func (n *network) Available() error                           { return nil }

func (n *network) Settings(_ context.Context, host string) (ssh.Settings, error) {
	return ssh.Settings{User: "user", HostName: host + ".example.org", Port: "22"}, nil
}

func (n *network) State(host string) (ssh.State, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.states[host], n.errs[host]
}

func (n *network) Connect(ctx context.Context, host string) error {
	if state, _ := n.State(host); state == ssh.Connected {
		return nil
	}
	n.set(host, ssh.Connecting, nil)
	err := n.logIn(ctx, host)
	if err != nil {
		n.set(host, ssh.Disconnected, err)
		return err
	}
	n.set(host, ssh.Connected, nil)
	return nil
}

func (n *network) logIn(ctx context.Context, host string) error {
	if n.files[host] == nil {
		return &ssh.Error{Host: host, Kind: ssh.ErrConnect, Detail: "nobody answers"}
	}
	for _, q := range n.questions {
		q.Host = host
		if _, err := n.ask(ctx, q); err != nil {
			return &ssh.Error{Host: host, Kind: ssh.ErrDeclined}
		}
	}
	return nil
}

func (n *network) set(host string, state ssh.State, err error) {
	n.mu.Lock()
	n.states[host], n.errs[host] = state, err
	n.mu.Unlock()
	n.changed(host)
}

func (n *network) Session(string) any { return nil }

func (n *network) Reach(host string) (fsys.FS, sudo.Starter) { return n.files[host], becomesRoot{} }

func (n *network) Shell(context.Context, string, string) (tea.ExecCommand, error) {
	return noShell{}, nil
}

func (n *network) Program(context.Context, string, string) (tea.ExecCommand, error) {
	return noShell{}, nil
}

// noShell stands for a shell, which gets no terminal here.
type noShell struct{}

func (noShell) Run() error          { return nil }
func (noShell) SetStdin(io.Reader)  {}
func (noShell) SetStdout(io.Writer) {}
func (noShell) SetStderr(io.Writer) {}

// becomesRoot plays sudo and the service behind it, which holds no file. Nothing starts.
type becomesRoot struct{ password bool }

func (b becomesRoot) Start(_ context.Context, script string, said io.Writer) (io.ReadWriteCloser, error) {
	// The script holds the mark in two quoted parts.
	_, rest, _ := strings.Cut(script, "\nm=")
	mark, _, _ := strings.Cut(rest, "\n")
	mark = strings.ReplaceAll(mark, "'", "")
	near, far := net.Pipe()
	go func() {
		defer far.Close()
		if b.password {
			fmt.Fprint(said, mark+" password")
		} else if _, err := fmt.Fprintln(far, mark+" ask"); err != nil {
			return
		}
		for one := make([]byte, 1); !bytes.Equal(one, []byte("\n")); {
			if _, err := far.Read(one); err != nil {
				return
			}
		}
		if _, err := fmt.Fprintln(far, mark+" ready"); err != nil {
			return
		}
		server := sftp.NewRequestServer(far, sftp.InMemHandler())
		_ = server.Serve()
		_ = server.Close()
	}()
	return near, nil
}

// refuses is this device with Windows and a person who refuses in its window.
type refuses struct{ becomesRoot }

func (refuses) Available() error { return nil }
func (refuses) Open(context.Context, time.Duration) (sudo.Service, error) {
	return nil, sudo.ErrDeclined
}
