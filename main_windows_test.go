package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys/admin/first"
)

// beforeClean are the packages outside of the standard library that may start while the process with more rights still has
// the environment that the user chose, and beforeServing those that may start at all. Both lists hold no package that
// starts a program, opens a file or loads a library of its own accord. Look at that before you add one: everything in it
// runs with administrator rights, for each program of the user that wants it to.
var (
	beforeClean   = []string{"github.com/charmbracelet/x/ansi/parser", "github.com/klauspost/compress/internal/cpuinfo"}
	beforeServing = append([]string{
		"filippo.io/age", "filippo.io/hpke", "github.com/alecthomas/chroma/v2", "github.com/bits-and-blooms/bitset",
		"github.com/castrowithcee/qatlas-files/internal/fsys", "github.com/castrowithcee/qatlas-files/internal/search",
		"github.com/castrowithcee/qatlas-files/internal/store", "github.com/castrowithcee/qatlas-files/internal/usage",
		"github.com/castrowithcee/qatlas-kit/helptopics", "github.com/castrowithcee/qatlas-kit/localipc", "github.com/castrowithcee/qatlas-kit/manpage",
		"github.com/castrowithcee/qatlas-kit/output", "github.com/castrowithcee/qatlas-kit/sudosftp", "github.com/charmbracelet/x/ansi", "github.com/dlclark/regexp2/v2", "github.com/dustin/go-humanize",
		"github.com/klauspost/compress", "github.com/mattn/go-isatty", "github.com/mattn/go-runewidth", "github.com/pkg/sftp/internal/encoding", "github.com/spf13/pflag",
		"github.com/xo/terminfo", "go.yaml.in/yaml/v3", "golang.org/x/crypto", "golang.org/x/image", "golang.org/x/sys", "modernc.org/libc", "modernc.org/mathutil",
	}, beforeClean...)
)

// build makes the program name.exe from what is in dir.
func build(t *testing.T, dir, name string) string {
	t.Helper()
	to := filepath.Join(t.TempDir(), name+".exe")
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", to, ".")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return to
}

// start runs program with nothing but env and what Windows needs, and returns all it said. The process with more rights
// refuses to work for the test, which has not asked for it.
func start(t *testing.T, program string, args []string, env ...string) string {
	t.Helper()
	cmd := exec.Command(program, args...)
	cmd.Env = append(env, "SystemRoot="+os.Getenv("SystemRoot"))
	out, err := cmd.CombinedOutput()
	var ended *exec.ExitError
	if err != nil && !errors.As(err, &ended) {
		t.Fatalf("%q does not start: %v", args, err)
	}
	return string(out)
}

// TestProcessWithMoreRights checks the real program from its start to the point where it refuses its arguments. This needs
// no more rights, since what it does until then does not depend on them.
func TestProcessWithMoreRights(t *testing.T) {
	program := build(t, ".", "qfiles")
	t.Run("starts no program", func(t *testing.T) { startsNoProgram(t, program) })
	t.Run("order of the packages", func(t *testing.T) { orderOfPackages(t, program) })
	t.Run("manifest", func(t *testing.T) { embeddedManifest(t, program) })
}

// startsNoProgram has an environment that makes a library look for tmux as soon as qfiles starts.
func startsNoProgram(t *testing.T, program string) {
	source := t.TempDir()
	for name, text := range map[string]string{"go.mod": "module tmux\n", "main.go": `package main

import "os"

func main() {
	self, _ := os.Executable()
	_ = os.WriteFile(self+".ran", nil, 0o600)
}
`} {
		if err := os.WriteFile(filepath.Join(source, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tmux := build(t, source, "tmux")
	ran := func() bool {
		matches, err := filepath.Glob(filepath.Join(filepath.Dir(tmux), "*.ran"))
		return err != nil || len(matches) > 0
	}
	env := []string{"TMUX=1", "TERM=xterm", "TTY_FORCE=1", "Path=" + filepath.Dir(tmux), "PATHEXT=.EXE"}
	if out := start(t, program, []string{first.Mark}, env...); ran() {
		t.Fatalf("the process with more rights started a program of the user and said %q", out)
	}
	if out := start(t, program, []string{"version"}, env...); !ran() {
		t.Errorf("the bait does not work any more, so this test proves nothing: find another variable that starts a program. qfiles said %q", out)
	}
}

// orderOfPackages has Go list the packages as it starts them, until the process with more rights ends in package admin.
func orderOfPackages(t *testing.T, program string) {
	out := start(t, program, []string{first.Mark}, "GODEBUG=inittrace=1")
	var started []string
	for line := range strings.Lines(out) {
		if fields := strings.Fields(line); len(fields) > 2 && fields[0] == "init" {
			started = append(started, fields[1])
		}
	}
	t.Logf("started: %s", strings.Join(started, " "))
	const clean = "github.com/castrowithcee/qatlas-files/internal/fsys/admin/first"
	at := slices.Index(started, clean)
	if at < 0 {
		t.Fatalf("package first does not start; the program said:\n%s", out)
	}
	for i, name := range started {
		allowed := beforeServing
		if i < at {
			allowed = beforeClean
		}
		domain, _, _ := strings.Cut(name, "/")
		ours := func(prefix string) bool { return name == prefix || strings.HasPrefix(name, prefix+"/") }
		if strings.Contains(domain, ".") && name != clean && !slices.ContainsFunc(allowed, ours) {
			t.Errorf("%s starts in the process with more rights, as number %d of %d and package first as %d: see beforeServing", name, i, len(started), at)
		}
	}
	if !strings.Contains(out, "this is for qfiles alone") {
		t.Errorf("the program did not end in package admin and said:\n%s", out)
	}
}

// embeddedManifest reads the manifest as Windows does, and starts the program beside a file that would be one without it.
func embeddedManifest(t *testing.T, program string) {
	want, err := os.ReadFile(manifestSource)
	if err != nil {
		t.Fatal(err)
	}
	const (
		asData  = 0x2 // LOAD_LIBRARY_AS_DATAFILE
		ofThis  = 1   // CREATEPROCESS_MANIFEST_RESOURCE_ID
		isOfApp = 24  // RT_MANIFEST
	)
	module, err := windows.LoadLibraryEx(program, 0, asData)
	if err != nil {
		t.Fatal(err)
	}
	found, err := windows.FindResource(module, windows.ResourceID(ofThis), windows.ResourceID(isOfApp))
	if err != nil {
		t.Fatalf("the program has no manifest: %v", err)
	}
	got, err := windows.LoadResourceData(module, found)
	if err != nil || string(got) != string(want) {
		t.Errorf("the manifest is %q, %v", got, err)
	}
	if err := windows.FreeLibrary(module); err != nil {
		t.Error(err)
	}
	// Windows refuses to start a program with a manifest that it cannot read.
	if err := os.WriteFile(program+".manifest", []byte("<broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := start(t, program, []string{"version"}); !strings.Contains(out, "qfiles") {
		t.Errorf("beside another manifest it says %q", out)
	}
}
