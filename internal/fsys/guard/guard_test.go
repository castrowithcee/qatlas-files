package guard_test

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/guard"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type person struct {
	mu     sync.Mutex
	asked  []guard.Question
	answer guard.Answer
}

func (p *person) ask(_ context.Context, q guard.Question) (guard.Answer, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = append(p.asked, q)
	return p.answer, nil
}

// machine has /etc/conf, /home/user/mine and links into /etc.
func machine(t *testing.T) (*memfs.FS, fsys.FS, *person) {
	t.Helper()
	f, p, ctx := memfs.New(), &person{}, t.Context()
	must(t, f.Mkdir(ctx, "/etc", 0o755))
	must(t, f.Mkdir(ctx, "/etc/sub", 0o755))
	must(t, f.Create(ctx, "/etc/conf", 0o644, strings.NewReader("old")))
	must(t, f.Create(ctx, memfs.HomeDir+"/mine", 0o644, strings.NewReader("old")))
	must(t, f.Symlink(ctx, "/etc", memfs.HomeDir+"/to-etc"))
	must(t, f.Symlink(ctx, "../../etc/conf", memfs.HomeDir+"/to-conf"))
	k := guard.New()
	k.Attach(p.ask)
	return f, k.FS("web1", f), p
}

// writes calls every method of fsys.Writer for the entry at name, which exists, or for fresh where it makes one.
func writes(t *testing.T, f fsys.FS, name, fresh string) map[string]func() error {
	ctx := t.Context()
	version := func() fsys.Version { info, _ := f.Stat(ctx, name); return info.Version() }
	return map[string]func() error{
		"Create":     func() error { return f.Create(ctx, fresh, 0o644, strings.NewReader("")) },
		"Replace":    func() error { _, err := f.Replace(ctx, name, strings.NewReader("new"), version()); return err },
		"Rename":     func() error { return f.Rename(ctx, name, memfs.HomeDir+"/moved") },
		"RenameOver": func() error { return f.RenameOver(ctx, memfs.HomeDir+"/mine", name) },
		"Remove":     func() error { return f.Remove(ctx, name) },
		"Mkdir":      func() error { return f.Mkdir(ctx, fresh, 0o755) },
		"Symlink":    func() error { return f.Symlink(ctx, "x", fresh) },
		"Chmod":      func() error { return f.Chmod(ctx, name, 0o600) },
		"Chown":      func() error { return f.Chown(ctx, name, -1, -1) },
		"SetModTime": func() error { return f.SetModTime(ctx, name, time.Unix(1, 0)) },
		"SetSecurity": func() error {
			was, err := f.Security(ctx, name)
			if err != nil {
				return err
			}
			now := was
			now.Attributes = fsys.HiddenEntry
			return f.SetSecurity(ctx, name, was, now)
		},
	}
}

// TestEveryChangeAsks fails as soon as fsys.Writer gets a method that nobody guards.
func TestEveryChangeAsks(t *testing.T) {
	writer := reflect.TypeFor[fsys.Writer]()
	for i := range writer.NumMethod() {
		method := writer.Method(i).Name
		t.Run(method, func(t *testing.T) {
			for _, dir := range []string{"/etc", memfs.HomeDir + "/to-etc"} {
				f, g, p := machine(t)
				f.Windows = method == "SetSecurity"
				call := writes(t, g, dir+"/conf", dir+"/fresh")[method]
				if call == nil {
					t.Fatal("this test does not know the method")
				}
				if err := call(); !errors.Is(err, fsys.ErrDeclined) {
					t.Errorf("%s: got %v", dir, err)
				}
				if len(p.asked) != 1 || p.asked[0].Root != "/etc" || !strings.HasPrefix(p.asked[0].Path, "/etc/") || p.asked[0].Host != "web1" {
					t.Errorf("%s: asked %+v", dir, p.asked)
				}
				found, err := fsys.Entries(t.Context(), f, "/etc")
				if info := found["conf"]; err != nil || len(found) != 2 || info.Size != 3 || info.Mode != fs.FileMode(0o644) || info.Hidden || info.ModTime.Unix() == 1 {
					t.Errorf("%s: changed without a yes: %+v, %v", dir, found, err)
				}
				p.answer = guard.Once
				must(t, call())
			}
		})
	}
}

// TestLinks tells a link from what it leads to.
func TestLinks(t *testing.T) {
	_, g, p := machine(t)
	ctx, link := t.Context(), memfs.HomeDir+"/to-conf"
	for _, err := range []error{g.Chmod(ctx, link, 0o600), g.SetModTime(ctx, link, time.Unix(1, 0))} {
		if !errors.Is(err, fsys.ErrDeclined) {
			t.Errorf("got %v", err)
		}
	}
	if len(p.asked) != 2 || p.asked[0].Path != "/etc/conf" {
		t.Errorf("asked %+v", p.asked)
	}
	must(t, g.Remove(ctx, link))
	must(t, g.Chmod(ctx, memfs.HomeDir+"/mine", 0o600))
	if len(p.asked) != 2 {
		t.Errorf("asked %+v", p.asked)
	}
}

func TestHowLongAYesCounts(t *testing.T) {
	_, g, p := machine(t)
	p.answer = guard.Once
	one, end := fsys.AsOne(t.Context())
	var calls sync.WaitGroup
	for _, name := range []string{"/etc/a", "/etc/b", "/etc/sub/c", "/etc/d"} {
		calls.Go(func() {
			if err := g.Create(one, name, 0o644, strings.NewReader("")); err != nil {
				t.Error(err)
			}
		})
	}
	calls.Wait()
	if len(p.asked) != 1 {
		t.Errorf("one operation asked %+v", p.asked)
	}
	end()
	p.answer = guard.No
	if err := g.Remove(t.Context(), "/etc/a"); !errors.Is(err, fsys.ErrDeclined) || len(p.asked) != 2 {
		t.Errorf("the next operation: %v, asked %+v", err, p.asked)
	}
	p.answer = guard.Always
	must(t, g.Remove(t.Context(), "/etc/a"))
	must(t, g.Remove(t.Context(), "/etc/b"))
	if len(p.asked) != 3 {
		t.Errorf("after an answer for good: %+v", p.asked)
	}
	p.answer = guard.No
	if err := g.Mkdir(t.Context(), "/new", 0o755); !errors.Is(err, fsys.ErrDeclined) || p.asked[3].Root != "/" {
		t.Errorf("another system folder: %v, %+v", err, p.asked)
	}
}

func TestAllowAsksBefore(t *testing.T) {
	f, g, p := machine(t)
	if err := fsys.Allow(t.Context(), f, "/etc/conf"); err != nil {
		t.Errorf("a way without questions: %v", err)
	}
	one, end := fsys.AsOne(t.Context())
	defer end()
	if err := fsys.Allow(one, g, memfs.HomeDir+"/mine", "/etc/conf"); !errors.Is(err, fsys.ErrDeclined) {
		t.Errorf("got %v", err)
	}
	if err := g.Remove(fsys.Quiet(t.Context()), "/etc/conf"); !errors.Is(err, fsys.ErrDeclined) || len(p.asked) != 1 {
		t.Errorf("a quiet call: %v, asked %+v", err, p.asked)
	}
	if err := g.Remove(one, "/etc/conf"); !errors.Is(err, fsys.ErrDeclined) || len(p.asked) != 1 {
		t.Errorf("got %v, asked %+v", err, p.asked)
	}
}

func TestRoot(t *testing.T) {
	for name, want := range map[string]string{
		"/etc": "/etc", "/etc/ssh/sshd_config": "/etc", "/etcetera/x": "", "/usr/local/bin/x": "/usr", "/boot/vmlinuz": "/boot", "/private/etc/hosts": "/private/etc",
		"/ETC/x": "/etc", "/home": "/", "/srv/x": "", "/home/user/etc/x": "", "/dev/shm/x": "", "/dev/sda": "/dev", "/.Trash-0": "", "/.Trash-0/files/x": "",
		"/System/Volumes/Data/Users/x": "", "/System/Library": "/System", "/private/var/folders/x/y": "", "/var/log/x": "", "/var/lib": "/var/lib/dpkg", "/var": "/var/lib/dpkg", "/private": "/private/etc",
		"/C:/Windows/System32/x": "/C:/Windows", "/D:/windows": "/D:/Windows", "/C:/Program Files (x86)/x": "/C:/Program Files (x86)", "/C:/PROGRA~1/x": "/C:/PROGRA~1",
		"/C:/Users/me/Windows/x": "", "/C:/work": "", "/C:/Windows.old/x": "", "/C:": "", "/C:/bootmgr": "/C:/bootmgr", `/\\server\c$/Windows/x`: `/\\server\c$/Windows`,
	} {
		if got := guard.Root(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestContract(t *testing.T) {
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		f := memfs.New()
		f.Lacks = map[fsys.Capability]bool{fsys.CanRun: true}
		g := guard.New().FS("", f)
		must(t, f.Mkdir(t.Context(), memfs.HomeDir+"/dir", 0o755))
		return fsystest.Target{FS: g, Dir: memfs.HomeDir + "/dir", Link: f.Link, Inode: f.Inode, SetFree: f.SetFree}
	})
}
