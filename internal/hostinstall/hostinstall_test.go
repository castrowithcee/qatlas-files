package hostinstall

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/releasefake"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// program is a qfiles for a test: it knows its version, and notes how its transitions are called.
func program(version string) string {
	return "#!/bin/sh\ncase $1 in\nversion) echo 'qfiles " + version + "' ;;\nupdate) echo \"$@\" >>\"$HOME/steps\"\n" +
		"[ ! -e \"$HOME/broken\" ] || { echo 'the disk of the test is full' >&2; exit 79; } ;;\nesac\n"
}

// device is a host in a folder of the test. The real programs of this device work there, but for those in its folder
// tools, which come first.
type device struct {
	t    *testing.T
	home string
	fsys.FS
	signer ssh.Signer
}

func newDevice(t *testing.T) *device {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("SHELL", filepath.Join(home, "noshell"))
	t.Setenv("PATH", filepath.Join(home, "tools")+":/usr/bin:/bin")
	d := &device{t: t, home: home, FS: local.New(), signer: releasetest.NewSigner(t)}
	d.system("Linux", "x86_64")
	for _, manager := range []string{"dpkg-query", "rpm", "pacman", "apk"} {
		d.script("tools/"+manager, "exit 1")
	}
	return d
}

func (d *device) path(name string) string { return filepath.Join(d.home, name) }

func (d *device) write(name, text string) {
	d.t.Helper()
	if err := errors.Join(os.MkdirAll(filepath.Dir(d.path(name)), 0o755), os.WriteFile(d.path(name), []byte(text), 0o755)); err != nil {
		d.t.Fatal(err)
	}
}

func (d *device) script(name, text string) { d.write(name, "#!/bin/sh\n"+text+"\n") }

func (d *device) system(name, machine string) {
	d.script("tools/uname", "[ \"$1\" = -s ] && echo '"+name+"' || echo '"+machine+"'")
}

func (d *device) read(name string) string {
	d.t.Helper()
	text, err := os.ReadFile(d.path(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		d.t.Fatal(err)
	}
	return string(text)
}

func (d *device) find() Found {
	d.t.Helper()
	found, err := Find(d.t.Context(), d)
	if err != nil {
		d.t.Fatal(err)
	}
	return found
}

func (d *device) source(signer ssh.Signer) Source {
	return Source{Version: "v0.9.0", API: "http://127.0.0.1/repos/castrowithcee/qatlas-files", Keys: []ssh.PublicKey{d.signer.PublicKey()},
		Web: releasefake.Offline(d.t, signer, releasefake.Release{Tag: "v0.3.0-rc.1", Program: []byte(program("v0.3.0-rc.1")), Everywhere: true},
			releasefake.Release{Tag: "v0.2.0", Program: []byte(program("v0.2.0")), Everywhere: true},
			releasefake.Release{Tag: "v0.1.0", Program: []byte(program("v0.1.0")), Everywhere: true})}
}

func (d *device) install(files fsys.FS) error {
	d.t.Helper()
	return d.source(d.signer).Install(d.t.Context(), files, d.find(), "v0.2.0", &jobs.Progress{})
}

// tidy fails where an unfinished file is left.
func (d *device) tidy() {
	d.t.Helper()
	for _, dir := range []string{".local/bin", ".local/share/man/man1", "opt/bin"} {
		left, _ := filepath.Glob(d.path(dir) + "/.*")
		if len(left) > 0 {
			d.t.Errorf("left behind: %q", left)
		}
	}
}

const place = ".local/bin/qfiles"

func TestInstallUpdateRemove(t *testing.T) {
	for _, system := range []struct{ name, machine, want string }{
		{"Linux", "x86_64", "linux/amd64"}, {"Linux", "aarch64", "linux/arm64"}, {"Darwin", "x86_64", "darwin/amd64"}, {"Darwin", "arm64", "darwin/arm64"},
	} {
		t.Run(system.want, func(t *testing.T) {
			d := newDevice(t)
			d.system(system.name, system.machine)
			found := d.find()
			if found.System.String() != system.want || found.Installed() || found.Place() != d.path(place) {
				t.Fatalf("found %+v", found)
			}
			latest, err := d.source(d.signer).Latest(t.Context(), found.System)
			if err != nil || latest != "v0.2.0" {
				t.Fatalf("latest %q, %v", latest, err)
			}
			if err := d.install(d); err != nil {
				t.Fatal(err)
			}
			if found = d.find(); found.Version != "v0.2.0" || found.Program != d.path(place) || d.read("steps") != "update migrate\n" {
				t.Errorf("found %+v after the steps %q", found, d.read("steps"))
			}
			for _, short := range shortNames {
				if got, err := os.Readlink(d.path(".local/bin/" + short)); err != nil || got != "qfiles" {
					t.Errorf("%s leads to %q, %v", short, got, err)
				}
			}
			if page := d.read(".local/share/man/man1/qfiles.1"); page != ".TH QFILES 1 v0.2.0\n" {
				t.Errorf("manpage %q", page)
			}
			d.tidy()
		})
	}
}

func TestUpdateStaysWhereItIs(t *testing.T) {
	d := newDevice(t)
	d.write("opt/bin/qfiles", program("v0.1.0"))
	if err := errors.Join(os.Mkdir(d.path("bin"), 0o755), os.Symlink(d.path("opt/bin/qfiles"), d.path("bin/qfiles"))); err != nil {
		t.Fatal(err)
	}
	// Only the login shell knows the folder.
	d.script("tools/bash", `[ "$*" = "-l -c env" ] && echo "Welcome" && echo "PATH=$HOME/bin:$PATH"`)
	t.Setenv("SHELL", d.path("tools/bash"))
	if found := d.find(); found.Version != "v0.1.0" || found.Place() != d.path("opt/bin/qfiles") {
		t.Fatalf("found %+v", found)
	}
	if err := d.install(d); err != nil {
		t.Fatal(err)
	}
	if found := d.find(); found.Version != "v0.2.0" || found.Place() != d.path("opt/bin/qfiles") || d.read("steps") != "update migrate v0.1.0\n" {
		t.Errorf("found %+v after the steps %q", found, d.read("steps"))
	}
	if d.read(place) != "" || d.read("opt/share/man/man1/qfiles.1") == "" {
		t.Error("the files are not beside the installation")
	}
	d.tidy()
	if err := Remove(t.Context(), d, d.find()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bin/qfiles", "opt/bin/qfiles", "opt/share/man/man1/qfiles.1"} {
		if _, err := os.Lstat(d.path(name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRemoveKeepsData(t *testing.T) {
	d := newDevice(t)
	if err := d.install(d); err != nil {
		t.Fatal(err)
	}
	d.write(".qatlas/files/config.yaml", "version: 1\n")
	d.write("other", "")
	// The installation has made both names; the second one now leads elsewhere.
	if err := errors.Join(os.Remove(d.path(".local/bin/qsnip")), os.Symlink(d.path("other"), d.path(".local/bin/qsnip"))); err != nil {
		t.Fatal(err)
	}
	if err := Remove(t.Context(), d, d.find()); err != nil {
		t.Fatal(err)
	}
	if found := d.find(); found.Program != "" || d.read(".qatlas/files/config.yaml") == "" || d.read(".local/share/man/man1/qfiles.1") != "" {
		t.Errorf("found %+v", found)
	}
	if _, err := os.Lstat(d.path(".local/bin/qsn")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the short name is still there: %v", err)
	}
	if _, err := os.Lstat(d.path(".local/bin/qsnip")); err != nil {
		t.Errorf("the link to another program is gone: %v", err)
	}
	if err := Remove(t.Context(), d, d.find()); !errors.Is(err, ErrNone) {
		t.Errorf("removed twice: %v", err)
	}
}

func TestRefusedHosts(t *testing.T) {
	for _, c := range []struct {
		name  string
		setUp func(*device)
		want  error
	}{
		{"architecture", func(d *device) { d.system("Linux", "riscv64") }, ErrSystem},
		{"system", func(d *device) { d.system("FreeBSD", "x86_64") }, ErrSystem},
		{"other program", func(d *device) { d.script(place, "echo something else") }, ErrForeign},
		{"odd version", func(d *device) { d.script(place, `printf 'qfiles v1.0.0-\033[31m\n'`) }, ErrForeign},
		{"no program", func(d *device) { d.write(place, "text"); _ = os.Chmod(d.path(place), 0o600) }, ErrForeign},
		{"folder", func(d *device) { _ = os.MkdirAll(d.path(place), 0o755) }, ErrForeign},
		{"package", func(d *device) { d.write(place, program("v0.1.0")); d.script("tools/dpkg-query", "exit 0") }, ErrPackaged},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := newDevice(t)
			c.setUp(d)
			before := d.read("steps")
			if err := d.install(d); !errors.Is(err, c.want) {
				t.Errorf("got %v, want %v", err, c.want)
			}
			if c.want != ErrSystem {
				if err := Remove(t.Context(), d, d.find()); !errors.Is(err, c.want) {
					t.Errorf("removing gives %v, want %v", err, c.want)
				}
			}
			if d.read("steps") != before {
				t.Error("something ran on the host")
			}
		})
	}
	if _, err := (Source{Version: "dev"}).Latest(t.Context(), Platform{"linux", "amd64"}); !errors.Is(err, ErrDevelopment) {
		t.Errorf("a development build: %v", err)
	}
}

// untouched fails for every change of the host.
type untouched struct {
	fsys.FS
	t *testing.T
}

func (u untouched) Create(_ context.Context, name string, _ fs.FileMode, _ io.Reader) error {
	u.t.Errorf("%s reaches the host", name)
	return fsys.ErrPermission
}

func (u untouched) Mkdir(_ context.Context, name string, _ fs.FileMode) error {
	u.t.Errorf("%s reaches the host", name)
	return fsys.ErrPermission
}

func TestForeignSignatureReachesNoHost(t *testing.T) {
	d := newDevice(t)
	err := d.source(releasetest.NewSigner(t)).Install(t.Context(), untouched{d, t}, d.find(), "v0.2.0", &jobs.Progress{})
	if err == nil || !strings.Contains(err.Error(), "not trusted") {
		t.Errorf("got %v", err)
	}
}

// cutting ends the transfer of a file.
type cutting struct {
	fsys.FS
	stop func()
	err  error
}

func (c cutting) Create(ctx context.Context, name string, perm fs.FileMode, content io.Reader) error {
	if strings.HasSuffix(name, newSuffix) {
		c.stop()
		content = io.MultiReader(io.LimitReader(content, 10), failing{c.err})
	}
	return c.FS.Create(ctx, name, perm, content)
}

type failing struct{ err error }

func (f failing) Read([]byte) (int, error) { return 0, f.err }

func TestFailureKeepsThePreviousVersion(t *testing.T) {
	for _, installed := range []bool{true, false} {
		for _, c := range []struct {
			name string
			run  func(*device) error
		}{
			{"transfer", func(d *device) error { return d.install(cutting{d, func() {}, fsys.ErrDisconnected}) }},
			{"stopped", func(d *device) error {
				ctx, stop := context.WithCancel(d.t.Context())
				return d.source(d.signer).Install(ctx, cutting{d, stop, context.Canceled}, d.find(), "v0.2.0", &jobs.Progress{})
			}},
			{"transitions", func(d *device) error { d.write("broken", ""); return d.install(d) }},
			{"does not run", func(d *device) error {
				s := d.source(d.signer)
				s.Web = releasefake.Offline(d.t, d.signer, releasefake.Release{Tag: "v0.2.0", Program: []byte("#!/bin/sh\nexit 1\n"), Everywhere: true})
				return s.Install(d.t.Context(), d, d.find(), "v0.2.0", &jobs.Progress{})
			}},
		} {
			t.Run(c.name, func(t *testing.T) {
				d, want := newDevice(t), ""
				if installed {
					want = program("v0.1.0")
					d.write(place, want)
				}
				if err := c.run(d); err == nil {
					t.Error("no error")
				} else if c.name == "transitions" && !strings.Contains(err.Error(), "the disk of the test is full") {
					t.Errorf("the reason is missing: %v", err)
				}
				if got := d.read(place); got != want {
					t.Errorf("the host has %q", got)
				}
				d.tidy()
			})
		}
	}
}

// noCopy has no program to copy with, as in a folder of root.
type noCopy struct{ fsys.FS }

func (n noCopy) Run(ctx context.Context, c fsys.Command) (int, error) {
	if c.Args[0] == "cp" {
		return 1, nil
	}
	return n.FS.Run(ctx, c)
}

func TestKeepsACopyWithoutCommands(t *testing.T) {
	d := newDevice(t)
	d.write(place, program("v0.1.0"))
	d.write("broken", "")
	if err := d.install(noCopy{d}); err == nil || d.read(place) != program("v0.1.0") {
		t.Errorf("after %v the host has %q", err, d.read(place))
	}
	d.tidy()
}

func TestPathLine(t *testing.T) {
	d := newDevice(t)
	for shell, want := range map[string]string{"zsh": `export PATH="$HOME/.local/bin:$PATH"`, "fish": `fish_add_path "$HOME/.local/bin"`} {
		d.script("tools/"+shell, "exec env")
		t.Setenv("SHELL", d.path("tools/"+shell))
		if line, err := PathLine(t.Context(), d, d.home, d.path(place)); err != nil || line != want {
			t.Errorf("%s: %q, %v", shell, line, err)
		}
	}
	if line, err := PathLine(t.Context(), d, d.home, d.path("tools/qfiles")); err != nil || line != "" {
		t.Errorf("a folder of the PATH: %q, %v", line, err)
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		installed, latest string
		want              bool
	}{
		{"v0.1.0", "v0.2.0", true}, {"v0.9.0", "v0.10.0", true}, {"v0.2.0-rc.1", "v0.2.0", true}, {"dev", "v0.1.0", true},
		{"v0.2.0", "v0.2.0", false}, {"v0.3.0-rc.1", "v0.2.0", false}, {"v1.0.0", "v0.2.0", false},
	} {
		if got := Newer(c.installed, c.latest); got != c.want {
			t.Errorf("Newer(%s, %s) = %v", c.installed, c.latest, got)
		}
	}
}
