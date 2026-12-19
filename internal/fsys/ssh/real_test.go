package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	cryptossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// The tests here use the ssh of this device against a server in this process. None of them reads a key, a
// configuration or known hosts of the person.

// shared is a configuration that shares connections, which the ssh of Windows cannot.
const shared = "Host *\nControlMaster auto\nControlPath %s\nControlPersist yes\n"

// echo runs a command on the host and returns what it says.
func (c *client) echo(h *Host, text string) (string, error) {
	ctx, cancel := context.WithTimeout(c.Context(), testwait.Scaled(patience))
	defer cancel()
	var out strings.Builder
	_, err := h.Run(ctx, fsys.Command{Args: []string{"printf", "%s", text}, Stdout: &out})
	return out.String(), err
}

// works reaches files and commands of a host.
func (c *client) works(host string) {
	c.Helper()
	h := c.pool.Host(host)
	f := sftp.New(h)
	ctx, cancel := context.WithTimeout(c.Context(), testwait.Scaled(patience))
	defer cancel()
	if home, err := f.Home(ctx); err != nil || !strings.HasPrefix(home, "/") {
		c.Errorf("home %q, %v", home, err)
	}
	const text = "it's \"a\" \\ $HOME 100% ä"
	if got, err := c.echo(h, text); err != nil || got != text {
		c.Errorf("the host says %q, %v", got, err)
	}
}

func TestRealKey(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	v := c.visit(c.use(""), nil)
	v.works("web")
	want := 1
	if ownWay {
		want = 2
	}
	// One command after another goes over the same login.
	h := v.pool.Host("web")
	for i := range 5 {
		if got, err := v.echo(h, fmt.Sprint(i)); err != nil || got != fmt.Sprint(i) {
			t.Errorf("the host says %q, %v", got, err)
		}
	}
	if got := c.counted(); got != want {
		t.Errorf("%d logins, want %d", got, want)
	}
	if got := v.questions(); len(got) > 0 {
		t.Errorf("asked %+v", got)
	}
}

// TestRealScript gives a script input in two steps, as sudo does.
func TestRealScript(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	v := c.visit(c.use(""), nil)
	h := v.pool.Host("web")
	if _, err := v.echo(h, "first"); err != nil {
		t.Fatal(err)
	}
	said := &tail{}
	s, err := h.Start(t.Context(), `printf 'go on' >&2; read -r a; echo "ready $a"; cat`, said)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	testwait.Until(t, patience, "the prompt", func() bool { return strings.HasSuffix(said.String(), "go on") })
	for send, want := range map[string]string{"100%\n": "ready 100%\n"} {
		if _, err := io.WriteString(s, send+"more\n"); err != nil {
			t.Fatal(err)
		}
		got := make([]byte, len(want)+len("more\n"))
		if _, err := io.ReadFull(s, got); err != nil || string(got) != want+"more\n" {
			t.Errorf("the script says %q, %v", got, err)
		}
	}
}

func TestRealPassword(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	tries := 0
	v := c.visit(c.use("Host *\nPreferredAuthentications password\n"), func(context.Context, Question) ([]byte, error) {
		if tries++; tries == 1 {
			return []byte("wrong"), nil
		}
		return []byte(c.password), nil
	})
	v.works("web")
	got := v.questions()
	// Without a shared connection the session for commands asks again.
	want := 2
	if ownWay {
		want = 3
	}
	if len(got) != want || got[0].Again || !got[1].Again || got[0].Kind != Secret || got[want-1].Again != !ownWay ||
		got[0].More || got[1].More || got[want-1].More != ownWay ||
		!strings.Contains(got[0].Text, "password") {
		t.Errorf("asked %+v, want %d questions", got, want)
	}
}

func TestRealHostKey(t *testing.T) {
	c := newCounterpart(t)
	config := c.use("")
	refuses := c.visit(config, nil)
	refuses.is(refuses.connect("web"), ErrDeclined)
	if exists(filepath.Join(c.dir, "known")) {
		t.Errorf("a key nobody trusts is known: %q", c.read("known"))
	}
	if got := refuses.questions(); len(got) != 1 || got[0].Kind != Trust || !strings.Contains(got[0].Text, "SHA256:") {
		t.Errorf("asked %+v", got)
	}

	trusts := c.visit(config, func(_ context.Context, q Question) ([]byte, error) { return nil, nil })
	trusts.works("web")
	if got := trusts.questions(); len(got) != 1 {
		t.Errorf("asked %+v", got)
	}

	other := newCounterpart(t)
	c.write("known", strings.Replace(c.read("known"), strings.Fields(c.read("known"))[2], strings.Fields(other.hostKey())[1], 1))
	changed := c.visit(config, nil)
	err := changed.connect("web")
	changed.is(err, ErrKeyChanged)
	if !strings.Contains(fmt.Sprint(err), "SHA256:") {
		t.Errorf("error %v", err)
	}
	if got := changed.questions(); len(got) > 0 {
		t.Errorf("asked %+v", got)
	}
}

// TestRealQuestionGivenUp leaves while the question is open.
func TestRealQuestionGivenUp(t *testing.T) {
	c := newCounterpart(t)
	asked, gone := make(chan struct{}), make(chan struct{})
	v := c.visit(c.use(""), func(ctx context.Context, _ Question) ([]byte, error) {
		close(asked)
		<-ctx.Done()
		close(gone)
		return nil, ctx.Err()
	})
	left := errors.New("tab closed")
	ctx, cancel := context.WithCancelCause(t.Context())
	ended := make(chan error, 1)
	go func() { ended <- v.pool.Connect(ctx, "web") }()
	select {
	case <-asked:
	case err := <-ended:
		t.Fatalf("no question, %v", err)
	}
	cancel(left)
	if err := <-ended; !errors.Is(err, left) {
		t.Errorf("error %v", err)
	}
	<-gone
	testwait.Until(t, patience, "the end of ssh", func() bool { return c.open() == 0 })
}

func TestRealLoss(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	v := c.visit(c.use(""), nil)
	h := v.pool.Host("web")
	up := make(chan struct{})
	ended := make(chan error, 1)
	go func() {
		_, err := h.Run(t.Context(), fsys.Command{Args: []string{"sh", "-c", "echo up; sleep 600"}, Stdout: closes(up)})
		ended <- err
	}()
	select {
	case <-up:
	case err := <-ended:
		t.Fatalf("the command ended: %v", err)
	}
	c.cut()
	if err := <-ended; !errors.Is(err, fsys.ErrDisconnected) {
		t.Errorf("error %v", err)
	}
	if ownWay {
		testwait.Until(t, patience, "the end of the command on the host", func() bool { return c.commands() == 0 })
	}
	v.waitState("web", Disconnected)
	_, err := v.pool.State("web")
	v.is(err, fsys.ErrDisconnected)
	v.works("web")
}

// closes closes with the first output.
type closes chan struct{}

func (c closes) Write(p []byte) (int, error) { close(c); return len(p), nil }

// TestRealSharing has a configuration that shares connections, also the one to a jump host.
func TestRealSharing(t *testing.T) {
	if !ownWay {
		t.Skip("here ssh shares a connection")
	}
	c := newCounterpart(t)
	c.know()
	socket := filepath.Join(c.dir, "shared")
	v := c.visit(c.use("Host far\nProxyJump near\n"+fmt.Sprintf(shared, quoteOption(filepath.ToSlash(socket)))), nil)
	v.works("web")
	v.works("far")
	if exists(socket) {
		t.Error("ssh shares a connection")
	}
	// The jump host counts once for each session behind it.
	if got := c.counted(); got != 6 {
		t.Errorf("%d logins, want 6", got)
	}
	v.pool.Close()
	testwait.Until(t, patience, "the end of every ssh", func() bool { return c.open() == 0 })
}

// TestRealEndWithAKilledProgram also covers what ssh has started itself, here the one to a jump host.
func TestRealEndWithAKilledProgram(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	config := c.use("Host far\nProxyJump near\n")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), keepEnv+"=far", ownEnv+"="+map[bool]string{true: "1"}[ownWay], configEnv+"="+config)
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		cmd.Env = append(cmd.Env, name+"="+t.TempDir())
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	var result string
	_, err = fmt.Fscanf(out, "connected %d %s", &pid, &result)
	if c.open() != 2 || !running(pid) {
		t.Errorf("%d connections and ssh %d running %v", c.open(), pid, running(pid))
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if err != nil || result != "<nil>" {
		t.Fatalf("result %q, %v", result, err)
	}
	testwait.Until(t, patience, "the end of ssh", func() bool { return !running(pid) && c.open() == 0 })
}

// ring is an agent with one key.
type ring struct {
	agent.Agent
	prepared *atomic.Int32
}

func (r ring) For(context.Context, []string, string) Login { return r }
func (r ring) Public() []string                            { return nil }
func (r ring) Prepare()                                    { r.prepared.Add(1) }
func (r ring) Serve(conn net.Conn)                         { _ = agent.ServeAgent(r.Agent, conn) }

// ring puts the key of the user into an agent and takes the file away.
func (c *counterpart) ring() ring {
	c.Helper()
	key, err := cryptossh.ParseRawPrivateKey([]byte(c.read("key")))
	if err != nil {
		c.Fatal(err)
	}
	r := ring{agent.NewKeyring(), &atomic.Int32{}}
	if err := r.Add(agent.AddedKey{PrivateKey: key}); err != nil {
		c.Fatal(err)
	}
	if err := os.Remove(filepath.Join(c.dir, "key")); err != nil {
		c.Fatal(err)
	}
	return r
}

// TestRealVaultKey logs in with a key that only the Pool offers.
func TestRealVaultKey(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	// The ssh to a jump host finds the agent of the login in its environment.
	t.Setenv("SSH_AUTH_SOCK", "")
	v := c.visit(c.use("Host far\nProxyJump near\nHost *\nIdentityAgent SSH_AUTH_SOCK\n"), nil)
	r := c.ring()
	v.pool.AttachKeys(r)
	v.works("web")
	v.works("far")
	if r.prepared.Load() != 0 {
		t.Error("a login that can ask later has asked before")
	}
	v.atTerminal("far", t.TempDir())
	if ownWay != (r.prepared.Load() == 1) {
		t.Errorf("prepared %d times for a terminal", r.prepared.Load())
	}
}

// TestRealAgent logs in with a key of the ssh-agent that the environment names.
func TestRealAgent(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	r := c.ring()
	base := filepath.Join(c.dir, "own")
	if runtime.GOOS != "windows" {
		short, err := os.MkdirTemp("", "qf")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(short)
		base = filepath.Join(short, "own")
	}
	path := agentPath(base)
	l, err := listenAgent(path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() { defer conn.Close(); r.Serve(conn) }()
		}
	}()
	t.Setenv("SSH_AUTH_SOCK", path)
	v := c.visit(c.use("Host *\nIdentityAgent SSH_AUTH_SOCK\n"), nil)
	v.works("web")

	// The agent of the Pool reaches it the same way.
	conn, err := DialAgent(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if keys, err := agent.NewClient(conn).List(); err != nil || len(keys) != 1 {
		t.Errorf("the agent has %v, %v", keys, err)
	}
}

// TestRealContract checks the whole way to the files of this device and its commands.
func TestRealContract(t *testing.T) {
	if !ownWay {
		t.Skip("TestContract covers a shared connection")
	}
	c := newCounterpart(t)
	if c.files != nil {
		t.Skip("this device has no sftp-server with the files of another system")
	}
	c.know()
	v := c.visit(c.use(""), nil)
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		f := sftp.New(v.pool.Host("web"))
		t.Cleanup(f.Close)
		return fsystest.Target{FS: f, Dir: t.TempDir(), Root: os.Geteuid() == 0, UTF8Only: runtime.GOOS == "darwin", Link: os.Link}
	})
}

// TestRealContractInMemory does the same where this device cannot be the other host. The files are in memory, so the
// commands get those of this device.
func TestRealContractInMemory(t *testing.T) {
	if sftpServer() != "" {
		t.Skip("TestRealContract says more")
	}
	c := newCounterpart(t)
	c.know()
	v := c.visit(c.use(""), nil)
	h := v.pool.Host("web")
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		_, check, _ := strings.Cut(t.Name(), "/")
		switch check {
		case "run", "run_failing", "run_cancelled":
			files, dir := shellFiles(t.TempDir())
			return fsystest.Target{FS: mixed{files, h, c.where()}, Dir: dir}
		case "directories":
			t.Skip("the counterpart does not get the permissions of a new directory")
		case "permissions":
			t.Skip("the counterpart cannot leave out what its user may not see of an entry")
		}
		files := memfs.New()
		c.serveFiles(files)
		f := sftp.New(h)
		t.Cleanup(f.Close)
		return fsystest.Target{FS: f, Dir: memfs.HomeDir, Link: files.Link, Inode: files.Inode, SetFree: files.SetFree}
	})
}

// mixed has files of this device and the commands of a host.
type mixed struct {
	fsys.FS
	host *Host
	home string
}

func (m mixed) Can(c fsys.Capability) bool           { return c == fsys.CanRun || m.FS.Can(c) }
func (m mixed) Home(context.Context) (string, error) { return m.home, nil }
func (m mixed) Run(ctx context.Context, c fsys.Command) (int, error) {
	return m.host.Run(ctx, c)
}

func TestRealHostWithoutCommands(t *testing.T) {
	c := newCounterpart(t)
	c.know()
	name := "false"
	if runtime.GOOS == "windows" {
		name = filepath.Join(filepath.Dir(c.shell), "false.exe")
	}
	var err error
	if c.shell, err = exec.LookPath(name); err != nil {
		t.Fatal(err)
	}
	v := c.visit(c.use(""), nil)
	if _, err := v.echo(v.pool.Host("web"), "x"); !errors.Is(err, errNoCommands) {
		t.Errorf("error %v", err)
	}
}

// TestRealQuestionsOneByOne has more commands at once than sessions, each of which may ask.
func TestRealQuestionsOneByOne(t *testing.T) {
	if !ownWay {
		t.Skip("a shared connection asks once")
	}
	c := newCounterpart(t)
	c.know()
	var open, most, all atomic.Int32
	v := c.visit(c.use("Host *\nPreferredAuthentications password\n"), func(context.Context, Question) ([]byte, error) {
		all.Add(1)
		most.Store(max(most.Load(), open.Add(1)))
		defer open.Add(-1)
		return []byte(c.password), nil
	})
	h := v.pool.Host("web")
	var commands sync.WaitGroup
	for i := range 12 {
		commands.Go(func() {
			if got, err := v.echo(h, fmt.Sprint(i)); err != nil || got != fmt.Sprint(i) {
				t.Errorf("the host says %q, %v", got, err)
			}
		})
	}
	commands.Wait()
	if most.Load() != 1 || all.Load() > 1+maxOwnCommands {
		t.Errorf("%d questions, %d at once", all.Load(), most.Load())
	}
}
