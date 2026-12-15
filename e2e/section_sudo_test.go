package e2e

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const (
	// secretFile belongs to root and lies where no other user gets.
	secretFile = "/root/e2e-secret"
	// insideEnv makes the test binary check the way on the device itself. The value is the user.
	insideEnv = "QFILES_E2E_INSIDE"
	insideBin = "/e2e/inside"
)

// sectionSudo works with the rights of root on every host, from here and on the host itself.
func sectionSudo(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, e := range c.env {
		name, value, _ := strings.Cut(e, "=")
		t.Setenv(name, value)
	}
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			pool, err := ssh.NewPool()
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()
			way := func(_ *testing.T, user string) (fsys.FS, sudo.Starter) {
				host := pool.Host(user + "@" + h.name)
				return sftp.New(host), host
			}
			checkSudoWays(t, way, s.hosts.password, h.asRoot)
			t.Run("lost connection", func(t *testing.T) { h.loseConnection(t, way, s.hosts.password) })
			t.Run("qfiles", func(t *testing.T) { h.sudoInQfiles(t, c, s) })
			t.Run("inside", func(t *testing.T) { h.checkInside(t, s.hosts.password) })
		})
	}
}

// userWay is the way of a user to the files, and the one for the script that starts sudo.
type userWay func(t *testing.T, user string) (fsys.FS, sudo.Starter)

// person answers the questions of sudo.
type person struct {
	mu      sync.Mutex
	answers []string
	asked   []sudo.Question
}

func (p *person) ask(_ context.Context, q sudo.Question) ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = append(p.asked, q)
	if len(p.answers) == 0 {
		return nil, errors.New("no")
	}
	answer := p.answers[0]
	p.answers = p.answers[1:]
	return []byte(answer), nil
}

// rights returns the way of a user with a person who gives answers, and then no more.
func rights(t *testing.T, way userWay, user string, length time.Duration, answers ...string) (*sudo.Keeper, fsys.FS, *person) {
	t.Helper()
	k, p := sudo.New(func() time.Duration { return length }), &person{answers: answers}
	k.Attach(p.ask, func() {})
	t.Cleanup(k.Close)
	plain, start := way(t, user)
	return k, k.FS("", plain, start), p
}

func checkSudoWays(t *testing.T, way userWay, password string, asRoot runner) {
	asRoot(t, "sh", "-c", `umask 077; echo old >"$1"`, "sh", secretFile)
	t.Run("password", func(t *testing.T) { checkSudoPassword(t, way, password, asRoot) })
	t.Run("three wrong passwords", func(t *testing.T) {
		checkRefused(t, way, userPassword, sudo.ErrWrong, "wrong 1", "wrong 2", "wrong 3")
	})
	t.Run("no sudo", func(t *testing.T) { checkRefused(t, way, userPlain, sudo.ErrNotAllowed, password) })
	t.Run("NOPASSWD", func(t *testing.T) {
		_, f, p := rights(t, way, userNoPasswd, time.Hour, "")
		replaceSecret(t, f)
		if len(p.asked) != 1 || p.asked[0].Password {
			t.Errorf("asked %+v", p.asked)
		}
	})
	t.Run("time", func(t *testing.T) {
		k, f, _ := rights(t, way, userPassword, 3*time.Second, password)
		if _, err := f.Stat(t.Context(), secretFile); err != nil {
			t.Fatal(err)
		}
		waitNoService(t, asRoot)
		if _, err := f.Stat(t.Context(), secretFile); !errors.Is(err, fsys.ErrPermission) || k.Open() {
			t.Errorf("after the time: %v", err)
		}
	})
	t.Run("contract", func(t *testing.T) {
		_, f, p := rights(t, way, userPassword, sudo.UntilClose, password)
		checkContract(t, noCommands{f}, "/root", true, asRoot)
		if len(p.asked) != 1 {
			t.Errorf("asked %+v", p.asked)
		}
	})
	waitNoService(t, asRoot)
}

func checkSudoPassword(t *testing.T, way userWay, password string, asRoot runner) {
	k, f, p := rights(t, way, userPassword, sudo.UntilClose, "wrong", password)
	info := replaceSecret(t, f)
	if info.UID != 0 || info.Mode != 0o600 {
		t.Errorf("the file is now %+v", info)
	}
	if got := asRoot(t, "sh", "-c", `stat -c '%U:%G %a' "$1"; cat "$1"`, "sh", secretFile); got != "root:root 600\nnew content\n" {
		t.Errorf("the host has %q", got)
	}
	if len(p.asked) != 2 || !p.asked[0].Password || p.asked[0].Again || !p.asked[1].Again {
		t.Errorf("asked %+v", p.asked)
	}
	if ps := asRoot(t, "sh", "-c", "cat /proc/[0-9]*/cmdline /proc/[0-9]*/environ 2>/dev/null | tr '\\0' '\\n'"); strings.Contains(ps, password) {
		t.Error("the list of processes shows the password")
	}
	if n := services(t, asRoot); n != 1 {
		t.Errorf("%d services of root run, want 1", n)
	}
	k.End("")
	waitNoService(t, asRoot)
}

func checkRefused(t *testing.T, way userWay, user string, kind error, answers ...string) {
	_, f, p := rights(t, way, user, time.Hour, answers...)
	_, err := f.Stat(t.Context(), secretFile)
	if !errors.Is(err, kind) || !errors.Is(err, fsys.ErrPermission) || len(p.asked) != len(answers) {
		t.Fatalf("error %v after %+v", err, p.asked)
	}
	if strings.Contains(err.Error(), answers[0]) {
		t.Errorf("the message holds a password: %v", err)
	}
}

// noCommands leaves out commands, since those never get the rights of root and so cannot run in the folders here.
type noCommands struct{ fsys.FS }

func (n noCommands) Can(c fsys.Capability) bool { return c != fsys.CanRun && n.FS.Can(c) }
func (n noCommands) Run(ctx context.Context, _ fsys.Command) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, &fsys.Error{Op: fsys.OpRun, Err: err}
	}
	return 0, &fsys.Error{Op: fsys.OpRun, Kind: fsys.ErrUnsupported}
}

// replaceSecret reads the secret file and gives it new content.
func replaceSecret(t *testing.T, f fsys.FS) fsys.Info {
	t.Helper()
	ctx := t.Context()
	h, err := f.Open(ctx, secretFile)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	info, err := h.Stat(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(ctx, h), 0, info.Size)); err != nil {
		t.Fatal(err)
	}
	info, err = f.Replace(ctx, secretFile, strings.NewReader("new content\n"), info.Version())
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// services counts the SFTP services that run as root.
func services(t *testing.T, asRoot runner) int {
	t.Helper()
	out := asRoot(t, "sh", "-c", `for p in /proc/[0-9]*; do
if grep -q '^Name:.sftp-server' "$p/status" 2>/dev/null && grep -q '^Uid:.0' "$p/status" 2>/dev/null; then echo one; fi
done; true`)
	return strings.Count(out, "one")
}

func waitNoService(t *testing.T, asRoot runner) {
	t.Helper()
	testwait.Until(t, stepTimeout, "the service of root to end", func() bool { return services(t, asRoot) == 0 })
}

func (h *host) loseConnection(t *testing.T, way userWay, password string) {
	k, f, _ := rights(t, way, userPassword, sudo.UntilClose, password)
	if _, err := f.Stat(t.Context(), secretFile); err != nil {
		t.Fatal(err)
	}
	h.asRoot(t, "sh", "-c", `for p in /proc/[0-9]*; do
if grep -q '^Name:.sshd' "$p/status" && grep -q "^Uid:.$(id -u "$1")" "$p/status"; then kill -9 "${p#/proc/}"; fi
done 2>/dev/null; true`, "sh", userPassword)
	waitNoService(t, h.asRoot)
	testwait.Until(t, stepTimeout, "the loss to show", func() bool { return !k.Open() })
}

// sudoInQfiles shows a folder of root in the interface and makes a file there.
func (h *host) sudoInQfiles(t *testing.T, c *client, s *scenario) {
	term := c.start(t, s.qfiles, h.name+":/root")
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	term.waitNext("e2e-secret")
	term.send("nby-qfiles\r")
	testwait.Until(t, stepTimeout, "the new file", func() bool {
		return strings.Contains(h.asRoot(t, "ls", "-l", "/root"), "by-qfiles")
	})
	if services(t, h.asRoot) != 1 {
		t.Errorf("%d services of root run, want 1", services(t, h.asRoot))
	}
	term.send("q")
	term.exit(0)
	waitNoService(t, h.asRoot)
	if strings.Contains(term.term.Output(), s.hosts.password) {
		t.Error("the screen shows the password")
	}
	h.asRoot(t, "rm", "/root/by-qfiles")
}

// checkInside runs TestInside on the host, where the way to the files is the local one.
func (h *host) checkInside(t *testing.T, password string) {
	mustRun(t, "", "docker", "cp", os.Getenv("QFILES_E2E_INSIDE_BIN"), h.container+":"+insideBin)
	out, err := runWithin(t, 4*time.Minute, nil, password+"\n", "docker", "exec", "--interactive", "--user", userPassword,
		"--env", insideEnv+"="+userPassword, "--env", "HOME=/home/"+userPassword, "--env", testwait.ScaleEnv+"="+os.Getenv(testwait.ScaleEnv),
		"--workdir", "/home/"+userPassword, h.container, insideBin, "-test.run", "^TestInside$", "-test.v")
	if err != nil || !strings.Contains(out, "--- PASS: TestInside") {
		t.Errorf("%v\n%s", err, out)
	}
}

// TestInside checks the local way with sudo. It runs only in a container of the scenario.
func TestInside(t *testing.T) {
	user := os.Getenv(insideEnv)
	if _, err := os.Stat("/e2e/start.sh"); err != nil || user == "" {
		t.Skip("runs in a host of the scenario")
	}
	line, err := io.ReadAll(os.Stdin)
	if err != nil {
		t.Fatal(err)
	}
	password := strings.TrimSpace(string(line))
	asRoot := func(t *testing.T, args ...string) string {
		t.Helper()
		out, err := runCommand(t, nil, password+"\n", "sudo", append([]string{"-k", "-S", "-p", "", "--"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	// Only the user with a password runs here; the others are checked from outside.
	way := func(t *testing.T, who string) (fsys.FS, sudo.Starter) {
		if who != user {
			t.Skip("another user")
		}
		return local.New(), sudo.Device{}
	}
	checkSudoWays(t, way, password, asRoot)
}
