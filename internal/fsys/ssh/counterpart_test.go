package ssh

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// needEnv lets a test fail that otherwise leaves out what this device has no program for.
const needEnv = "TEST_NEED_SSH"

func missing(t *testing.T, what string) {
	t.Helper()
	if os.Getenv(needEnv) != "" {
		t.Fatal("this device has no " + what)
	}
	t.Skip("this device has no " + what)
}

// counterpart is an SSH server in this process for the real ssh of this device. It takes one key and one password made
// for the test, so it needs neither an account nor a service. Its commands run in the standard shell.
type counterpart struct {
	*testing.T
	listen net.Listener
	// dir holds all files of both sides, home is the home directory of the user.
	dir, home string
	shell     string
	password  string
	// files is what SFTP serves, nil for the files of this device over the service of its OpenSSH.
	files *memfs.FS

	serving sync.WaitGroup
	mu      sync.Mutex
	config  *ssh.ServerConfig
	conns   map[net.Conn]bool
	running map[*exec.Cmd]bool
	logins  int
	tries   int
	said    strings.Builder
}

func newCounterpart(t *testing.T) *counterpart {
	t.Helper()
	c := &counterpart{T: t, dir: t.TempDir(), shell: "/bin/sh", password: rand.Text(), conns: map[net.Conn]bool{}, running: map[*exec.Cmd]bool{}}
	if _, err := locate("ssh"); err != nil {
		missing(t, "ssh: "+err.Error())
	}
	if runtime.GOOS == "windows" {
		if c.shell = gitShell(); c.shell == "" {
			missing(t, "Git for Windows, whose shell runs the commands")
		}
	}
	if sftpServer() == "" {
		c.files = memfs.New()
	}
	c.home = filepath.Join(c.dir, "home")
	if err := os.Mkdir(c.home, 0o700); err != nil {
		t.Fatal(err)
	}
	user := c.makeKey("key")
	c.config = &ssh.ServerConfig{
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			if string(key.Marshal()) == string(user.PublicKey().Marshal()) {
				return nil, nil
			}
			return nil, fmt.Errorf("unknown key %s", ssh.FingerprintSHA256(key))
		},
		PasswordCallback: func(_ ssh.ConnMetadata, given []byte) (*ssh.Permissions, error) {
			if string(given) == c.password {
				return nil, nil
			}
			return nil, fmt.Errorf("wrong password of %d bytes", len(given))
		},
		AuthLogCallback: func(_ ssh.ConnMetadata, method string, err error) { c.note("auth %s: %v", method, err) },
	}
	c.config.AddHostKey(c.makeKey("host"))
	var err error
	if c.listen, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	c.serving.Go(c.accept)
	t.Cleanup(c.close)
	return c
}

// gitShell finds the standard shell that comes with Git for Windows.
func gitShell() string {
	git, err := exec.LookPath("git")
	if err != nil {
		return ""
	}
	for dir := filepath.Dir(git); filepath.Dir(dir) != dir; dir = filepath.Dir(dir) {
		if sh := filepath.Join(dir, "usr", "bin", "sh.exe"); exists(sh) {
			return sh
		}
	}
	return ""
}

// where is the home directory as the shell names it. That of Git has several names for some directories.
func (c *counterpart) where() string {
	c.Helper()
	cmd := exec.Command(c.shell, "-c", "pwd -P")
	cmd.Dir = c.home
	out, err := cmd.Output()
	if err != nil {
		c.Fatal(err)
	}
	return strings.TrimSuffix(string(out), "\n")
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// sftpServer is the SFTP service of this device, empty where it has none or one for files of Windows.
func sftpServer() string {
	for _, path := range []string{"/usr/lib/openssh/sftp-server", "/usr/libexec/openssh/sftp-server", "/usr/libexec/sftp-server", "/usr/lib/ssh/sftp-server"} {
		if runtime.GOOS != "windows" && exists(path) {
			return path
		}
	}
	return ""
}

// makeKey makes a key and writes its private half to a file that only this user can read.
func (c *counterpart) makeKey(name string) ssh.Signer {
	c.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		c.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		c.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKey(private, "")
	if err != nil {
		c.Fatal(err)
	}
	c.write(name, string(pem.EncodeToMemory(block)))
	return signer
}

func (c *counterpart) write(name, text string) string {
	c.Helper()
	path := filepath.Join(c.dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		c.Fatal(err)
	}
	onlyOurs(c.T, path)
	return path
}

// use writes a configuration where every host is this server. first goes before that, so it wins.
func (c *counterpart) use(first string) string {
	c.Helper()
	file := func(name string) string { return quoteOption(filepath.ToSlash(filepath.Join(c.dir, name))) }
	return c.write("config", first+fmt.Sprintf("\nHost *\nHostName 127.0.0.1\nPort %d\nUser tester\nIdentityFile %s\n"+
		"IdentityAgent none\nUserKnownHostsFile %s\nGlobalKnownHostsFile %s\n", c.listen.Addr().(*net.TCPAddr).Port,
		file("key"), file("known"), file("none")))
}

// know tells ssh the key of the host in advance.
func (c *counterpart) know() {
	c.Helper()
	c.write("known", fmt.Sprintf("[127.0.0.1]:%d %s", c.listen.Addr().(*net.TCPAddr).Port, c.hostKey()))
}

// hostKey is the public key of the host as a line.
func (c *counterpart) hostKey() string {
	c.Helper()
	signer, err := ssh.ParsePrivateKey([]byte(c.read("host")))
	if err != nil {
		c.Fatal(err)
	}
	return string(ssh.MarshalAuthorizedKey(signer.PublicKey()))
}

// serveFiles lets every later session for files have these.
func (c *counterpart) serveFiles(files *memfs.FS) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.files = files
}

func (c *counterpart) read(name string) string {
	c.Helper()
	data, err := os.ReadFile(filepath.Join(c.dir, name))
	if err != nil {
		c.Fatal(err)
	}
	return string(data)
}

func (c *counterpart) note(format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fmt.Fprintf(&c.said, time.Now().Format("05.000 ")+format+"\n", args...)
}

func (c *counterpart) accept() {
	for {
		conn, err := c.listen.Accept()
		if err != nil {
			return
		}
		c.mu.Lock()
		c.conns[conn] = true
		c.tries++
		c.mu.Unlock()
		c.serving.Go(func() {
			c.serve(conn)
			_ = conn.Close()
			c.mu.Lock()
			defer c.mu.Unlock()
			delete(c.conns, conn)
		})
	}
}

// open is how many connections there are, and counted how many logins have succeeded.
func (c *counterpart) open() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.conns)
}

// connections is how many connections there have been, also without a login.
func (c *counterpart) connections() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tries
}

func (c *counterpart) counted() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.logins
}

func (c *counterpart) commands() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.running)
}

// cut ends every connection.
func (c *counterpart) cut() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for conn := range c.conns {
		_ = conn.Close()
	}
}

func (c *counterpart) close() {
	_ = c.listen.Close()
	c.cut()
	if !ownWay {
		// A host goes on with a command whose connection is gone.
		c.mu.Lock()
		for cmd := range c.running {
			endAll(cmd)
		}
		c.mu.Unlock()
	}
	c.serving.Wait()
	if c.Failed() {
		c.Logf("the server said:\n%s", c.said.String())
	}
}

func (c *counterpart) serve(conn net.Conn) {
	in, channels, requests, err := ssh.NewServerConn(conn, c.config)
	if err != nil {
		c.note("no login: %v", err)
		return
	}
	defer in.Close()
	c.mu.Lock()
	c.logins++
	c.mu.Unlock()
	go ssh.DiscardRequests(requests)
	var running sync.WaitGroup
	defer running.Wait()
	for offered := range channels {
		switch offered.ChannelType() {
		case "session":
			if ch, requests, err := offered.Accept(); err == nil {
				running.Go(func() { c.session(ch, requests) })
			}
		case "direct-tcpip":
			running.Go(func() { c.forward(offered) })
		default:
			_ = offered.Reject(ssh.UnknownChannelType, "not here")
		}
	}
}

// forward is what a jump host does.
func (c *counterpart) forward(offered ssh.NewChannel) {
	var to struct {
		Host     string
		Port     uint32
		From     string
		FromPort uint32
	}
	if ssh.Unmarshal(offered.ExtraData(), &to) != nil {
		return
	}
	conn, err := net.Dial("tcp", c.listen.Addr().String())
	c.note("forward to %s:%d, %v", to.Host, to.Port, err)
	if err != nil {
		_ = offered.Reject(ssh.ConnectionFailed, err.Error())
		return
	}
	defer conn.Close()
	ch, requests, err := offered.Accept()
	if err != nil {
		return
	}
	go ssh.DiscardRequests(requests)
	go func() { _, _ = io.Copy(conn, ch); _ = conn.Close() }()
	_, _ = io.Copy(ch, conn)
	_ = ch.Close()
}

func (c *counterpart) session(ch ssh.Channel, requests <-chan *ssh.Request) {
	defer ch.Close()
	for r := range requests {
		name := ""
		if r.Type == "exec" || r.Type == "subsystem" {
			name = string(r.Payload[4:])
			c.note("%s of %d bytes", r.Type, len(name))
		}
		// Its commands get no terminal, which ssh cannot tell.
		_ = r.Reply(name != "" || r.Type == "pty-req", nil)
		if name == "" {
			continue
		}
		go ssh.DiscardRequests(requests)
		code := 0
		c.mu.Lock()
		files := c.files
		c.mu.Unlock()
		if r.Type == "exec" {
			code = c.run(ch, exec.Command(c.shell, "-c", `eval "$COUNTERPART"`), "COUNTERPART="+name)
		} else if files == nil {
			code = c.run(ch, exec.Command(sftpServer()), "")
		} else {
			served := &memory{files}
			err := sftp.NewRequestServer(&hiding{ReadWriteCloser: ch}, sftp.Handlers{FileGet: served, FilePut: served, FileCmd: served, FileList: served},
				sftp.WithStartDirectory(memfs.HomeDir)).Serve()
			c.note("files ended: %v", err)
		}
		c.note("%s ended with %d", r.Type, code)
		_, _ = ch.SendRequest("exit-status", false, binary.BigEndian.AppendUint32(nil, uint32(code)))
		return
	}
}

// run runs cmd as a session of its own with the streams of ch, as sshd does. Its input ends with the connection.
func (c *counterpart) run(ch ssh.Channel, cmd *exec.Cmd, env string) int {
	cmd.SysProcAttr, cmd.Dir = ownSession(), c.home
	cmd.Env = append(os.Environ(), "HOME="+c.home, "SHELL=/bin/sh", env)
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "PATH="+filepath.Dir(c.shell)+";"+os.Getenv("PATH"),
			// A login shell of Git stays in its directory only with this.
			"CHERE_INVOKING=1")
	}
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = ch, ch.Stderr(), 5*time.Second
	in, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		c.note("%v", err)
		return 255
	}
	c.mu.Lock()
	c.running[cmd] = true
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		delete(c.running, cmd)
	}()
	go func() { _, _ = io.Copy(in, ch); _ = in.Close() }()
	if err := cmd.Wait(); err != nil {
		c.note("%v", err)
	}
	if code := cmd.ProcessState.ExitCode(); code >= 0 {
		return code
	}
	return 255
}

// visit returns a pool that uses config against c. answer is as for newClient.
func (c *counterpart) visit(config string, answer func(context.Context, Question) ([]byte, error)) *client {
	c.Helper()
	v := &client{T: c.T, log: c.dir}
	pool, err := NewPool()
	if err != nil {
		c.Fatal(err)
	}
	pool.config = config
	v.attach(pool, answer)
	c.Cleanup(func() {
		pool.Close()
		if c.Failed() {
			c.explain(config)
		}
	})
	return v
}

// explain logs in once more for a test that failed and shows all that ssh says about it.
func (c *counterpart) explain(config string) {
	program, err := locate("ssh")
	if err != nil {
		c.Log(err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), testwait.Scaled(5*time.Second))
	defer cancel()
	version, _ := exec.CommandContext(ctx, program, "-V").CombinedOutput()
	cmd := exec.CommandContext(ctx, program, "-v", "-F", config, "-T", "-o", "BatchMode=yes", "-o", "ControlPath=none", "web", "exit")
	cmd.SysProcAttr, cmd.WaitDelay = ownSession(), time.Second
	said, err := cmd.CombinedOutput()
	c.Logf("%s: %s\nanother login: %v\n%s", program, version, err, said)
}
