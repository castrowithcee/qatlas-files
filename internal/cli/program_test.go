package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/transition"

	"github.com/castrowithcee/qatlas-files/internal/releasefake"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/transitions"
)

// The environment of a copy of the test binary that stands for qfiles.
const (
	// programEnv makes it act as qfiles and names the file that logs its arguments.
	programEnv = "QFILES_TEST_AS_PROGRAM"
	// apiEnv and keyEnv are the release API and the trusted key. With them the version is the one stamped names.
	apiEnv = "QFILES_TEST_API"
	keyEnv = "QFILES_TEST_KEY"
	// failsEnv is the version whose transitions fail.
	failsEnv = "QFILES_TEST_FAILS"
	// staysEnv keeps it running until its input ends.
	staysEnv = "QFILES_TEST_STAYS"
)

func actAsProgram(log string) int {
	if os.Getenv(staysEnv) != "" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		return 0
	}
	args := Args(os.Args[0], os.Args[1:])
	if f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		_, _ = f.WriteString(strings.Join(args, " ") + "\n")
		_ = f.Close()
	}
	if api := os.Getenv(apiEnv); api != "" {
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(os.Getenv(keyEnv)))
		exe, exeErr := os.Executable()
		if err == nil && exeErr == nil {
			version, err = stampOf(exe)
		}
		if err = errors.Join(err, exeErr); err != nil {
			fmt.Fprintln(os.Stderr, "test program:", err)
			return 1
		}
		selfUpdateHost.api = func() string { return api }
		selfUpdateHost.keys = func() []ssh.PublicKey { return []ssh.PublicKey{key} }
		if version == os.Getenv(failsEnv) {
			transitions.Register = failing
		}
	}
	return Run(args, os.Stdout, os.Stderr, nil, nil)
}

// failing are transitions that fail and are taken back.
var failing = []transition.Transition{{
	ID:    "v0.1.0-fails",
	Done:  func(context.Context, transition.Host) (bool, error) { return false, nil },
	Apply: func(context.Context, transition.Host) error { return errors.New("boom") },
}}

const stamp = "\nqfiles test release "

// stamped is the program of a version. The system does not read what follows a program in its file.
func stamped(program []byte, version string) []byte {
	return append(slices.Clone(program), stamp+version...)
}

// stampOf is the version of the program in a file.
func stampOf(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	end := make([]byte, 64)
	if _, err := f.Seek(-int64(len(end)), io.SeekEnd); err != nil {
		return "", err
	}
	if _, err := io.ReadFull(f, end); err != nil {
		return "", err
	}
	_, version, ok := bytes.Cut(end, []byte(stamp))
	if !ok {
		return "", fmt.Errorf("%s is no test program", file)
	}
	return string(version), nil
}

// fileOf is the file of a program of this name on this system.
func fileOf(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// installation is a released qfiles in a folder of its own that runs as a process of its own.
type installation struct {
	t        *testing.T
	bin, log string
	env      []string
}

// install puts version there and serves tags, signed by signer. The program trusts trusted.
func install(t *testing.T, version string, signer, trusted ssh.Signer, tags ...string) *installation {
	t.Helper()
	if runtime.GOOS == "darwin" {
		t.Skip("macOS may refuse a program with something behind its signature")
	}
	p := newInstallation(t, serveStamped(t, signer, tags...), trusted, "")
	if err := os.Mkdir(p.bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p.file("qfiles"), stamped(testBinary(t), version), 0o755); err != nil {
		t.Fatal(err)
	}
	p.must("update", "links")
	p.is(version)
	return p
}

// newInstallation is the place prefix/bin in a folder of its own, where nothing is yet.
func newInstallation(t *testing.T, srv *releasefake.Server, trusted ssh.Signer, prefix string) *installation {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p := &installation{t: t, bin: filepath.Join(root, prefix, "bin"), log: filepath.Join(root, "log")}
	p.env = append(os.Environ(), programEnv+"="+p.log, apiEnv+"="+srv.API(), keyEnv+"="+string(ssh.MarshalAuthorizedKey(trusted.PublicKey())),
		store.DirEnv+"="+filepath.Join(root, "data"), "PATH="+p.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return p
}

// serveStamped serves the test binary as the release of each tag, signed by signer.
func serveStamped(t *testing.T, signer ssh.Signer, tags ...string) *releasefake.Server {
	t.Helper()
	self := testBinary(t)
	var releases []releasefake.Release
	for _, tag := range tags {
		releases = append(releases, releasefake.Release{Tag: tag, Program: stamped(self, tag)})
	}
	return releasefake.New(t, signer, releases...)
}

func testBinary(t *testing.T) []byte {
	t.Helper()
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	return self
}

func (p *installation) file(name string) string { return filepath.Join(p.bin, fileOf(name)) }

// run starts a program of the folder and returns its exit code and what it says.
func (p *installation) run(name string, args ...string) (int, string) {
	p.t.Helper()
	return p.end(exec.Command(p.file(name), args...))
}

// end runs a command to its end, in the environment of the installation where it has none.
func (p *installation) end(cmd *exec.Cmd) (int, string) {
	p.t.Helper()
	if cmd.Env == nil {
		cmd.Env = p.env
	}
	out, err := cmd.CombinedOutput()
	if exit := (*exec.ExitError)(nil); err != nil && !errors.As(err, &exit) {
		p.t.Fatal(err)
	}
	return cmd.ProcessState.ExitCode(), string(out)
}

// stay starts a program of the folder that runs until end.
func (p *installation) stay(name string) (end func()) {
	p.t.Helper()
	cmd := exec.Command(p.file(name))
	cmd.Env = append(slices.Clone(p.env), staysEnv+"=1")
	input, err := cmd.StdinPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		p.t.Fatal(err)
	}
	end = sync.OnceFunc(func() {
		_ = input.Close()
		if err := cmd.Wait(); err != nil {
			p.t.Errorf("the running %s: %v", name, err)
		}
	})
	p.t.Cleanup(end)
	return end
}

// must runs qfiles, which has to succeed.
func (p *installation) must(args ...string) {
	p.t.Helper()
	if code, said := p.run("qfiles", args...); code != 0 {
		p.t.Fatalf("%q: code %d, %s", args, code, said)
	}
}

// is wants version under every name.
func (p *installation) is(version string) {
	p.t.Helper()
	for _, name := range []string{"qfiles", "qsn", "qsnip"} {
		if got, err := stampOf(p.file(name)); err != nil || got != version {
			p.t.Fatalf("%s is %q, %v, want %s", name, got, err, version)
		}
	}
	if code, said := p.run("qfiles", "version"); code != 0 || said != "qfiles "+version+"\n" {
		p.t.Fatalf("version: code %d, %q, want %s", code, said, version)
	}
	if code, said := p.run("qsn"); code != 2 || !strings.Contains(said, "qfiles snip needs a terminal") {
		p.t.Fatalf("qsn: code %d, %q", code, said)
	}
}

// tidy wants nothing but the three names once the program has started again. Windows may hold a program for a moment
// after its end.
func (p *installation) tidy() {
	p.t.Helper()
	testwait.Until(p.t, 10*time.Second, "the older programs to go", func() bool {
		p.must("update", "links")
		left, err := os.ReadDir(p.bin)
		if err != nil {
			p.t.Fatal(err)
		}
		return len(left) == 3
	})
}
