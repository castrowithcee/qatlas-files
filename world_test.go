package main

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	kittest "github.com/castrowithcee/qatlas-kit/tuitest"

	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall/hostinstalltest"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// The folders of the invented hosts: work is a repository, and plain is none.
const (
	work   = memfs.HomeDir + "/work"
	plain  = memfs.HomeDir + "/plain"
	closed = "/data/closed"
)

// passphrase opens the vault and the SSH key.
const passphrase = "invented"

// roomy is the width from which a page names every key.
const roomy = 300

// world is everything behind the interface. The files and programs of every host are invented and in memory. Only what
// qfiles keeps for itself is on the disk, in a folder of the test.
type world struct {
	dir  string
	opts tui.Options
	parts
	device   *memfs.FS
	programs *programs
	network  *network
	sudo     becomesRoot
	// refused is a file nobody can write.
	refused string
	// outside, where not nil, changes something beside the interface, see stage.open.
	outside func()
}

func (w *world) must(err error) {
	if err != nil {
		panic(err)
	}
}

func (w *world) write(files *memfs.FS, name, text string) {
	w.must(files.Create(context.Background(), name, 0o644, strings.NewReader(text)))
}

func (w *world) folder(files *memfs.FS, names ...string) {
	for _, name := range names {
		w.must(files.Mkdir(context.Background(), name, 0o755))
	}
}

// host returns an invented host.
func (w *world) host() *memfs.FS {
	ctx, files := context.Background(), memfs.New()
	files.Command = func(ctx context.Context, c fsys.Command) (int, error) {
		if code, known := hostinstalltest.Run(ctx, files, c); known {
			return code, nil
		}
		return w.programs.run(ctx, c)
	}
	files.Before = func(_ context.Context, op fsys.Op, name string) error {
		if name == w.refused && name != "" && (op == fsys.OpReplace || op == fsys.OpCreate) {
			return fsys.ErrNoSpace
		}
		return nil
	}
	w.folder(files, work, work+"/.git", work+"/docs", plain, plain+"/docs", "/data", closed, "/etc")
	long := ""
	for i := range 80 {
		long += "line " + strings.Repeat("x", i) + " of the notes\n"
	}
	w.write(files, work+"/.git/HEAD", "ref: refs/heads/main\n")
	w.write(files, work+"/.hidden", "hidden\n")
	w.write(files, work+"/docs/guide.txt", "guide\n")
	w.write(files, work+"/notes.txt", long)
	w.write(files, work+"/new.txt", "new\n")
	w.write(files, work+"/ready.txt", "ready\n")
	w.write(files, plain+"/notes.txt", "other notes\n")
	w.write(files, plain+"/one.txt", "one\n")
	w.write(files, "/etc/motd", "welcome\n")
	w.write(files, "/etc/passwd", "root:x:0:0::/root:/bin/sh\nuser:x:1000:1000::/home/user:/bin/sh\n")
	w.write(files, "/etc/group", "root:x:0:\nuser:x:1000:\nstaff:x:50:user\n")
	w.must(files.Symlink(ctx, "notes.txt", work+"/link"))
	w.must(files.Chmod(ctx, closed, 0|fs.ModeDir))
	return files
}

// build makes the world and the interface in it. It runs in the bubble of a stage.
func (w *world) build(env kittest.Env, plain bool, prepare func(*world), later func(func())) tui.Model {
	w.programs = &programs{}
	w.device = w.host()
	w.network = &network{names: []string{"web", "gone"}, files: map[string]*memfs.FS{"web": w.host()}, states: map[string]ssh.State{}, errs: map[string]error{}}
	files, err := store.Open(filepath.Join(w.dir, "qfiles"))
	w.must(err)
	w.files = files
	w.secrets, err = vault.New(vault.Options{Dir: filepath.Join(files.Local(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	w.must(err)
	w.unsaved, w.copies, w.background = recovery.New(filepath.Join(files.Local(), "unsaved"), w.secrets), &external.Copies{}, &jobs.Queue{}
	w.web, w.releases = gitHost{}, hostinstalltest.Releases()
	w.rights = sudo.New(func() time.Duration { return sudo.UntilClose })
	later(func() {
		w.background.Close(time.Minute)
		w.rights.Close()
		w.copies.Close()
		w.unsaved.Close()
		w.secrets.Lock()
		if w.visits != nil {
			w.must(w.visits.Close())
		}
	})
	language := map[bool]string{true: "deutsch", false: "english"}[env.Language == "de"]
	w.must(files.Appearance.Update(func(a *store.Appearance) error {
		a.Language, a.Theme = language, "nord"
		if plain {
			a.Icons = "none"
		}
		if env.Width >= roomy {
			a.Footer = 2 // the longest footer is wider than any terminal
		}
		return nil
	}))
	w.must(files.FolderView.Update(func(v *store.FolderView) error { v.Preview = false; return nil })) // reading the marked entry takes time
	// Its message would stand on the first picture alone.
	w.must(files.Config.Update(func(c *store.Config) error { c.SuggestProjects = false; return nil }))
	w.opts = tui.Options{Store: files, Start: tui.Target{Path: work + "/notes.txt"}, Leave: func(string) {}}
	if prepare != nil {
		prepare(w)
	}
	w.parts.device, w.hosts, w.root = w.device, w.network, w.sudo
	if w.device.Windows {
		w.root = refuses{w.sudo}
	}
	w.opts.Areas = areas(w.parts)
	colors := env.ColorProfile()
	if plain {
		colors = kit.ProfileNone
	}
	m, err := tui.New(w.opts, tui.Terminal{Profile: colors, Charset: kit.CharsetUnicode, Environ: env.Environ})
	w.must(err)
	m.Clock(time.Now)
	m.Ticker(func(time.Duration, tea.Msg) tea.Cmd { return nil }) // a toast is dismissed by the stage
	return m
}

// emptyWorld keeps everything real away from the programs and folders qfiles looks for in the environment.
func emptyWorld(t *testing.T) {
	none := t.TempDir()
	for _, name := range []string{"HOME", "USERPROFILE", "PATH", "TMPDIR", "XDG_RUNTIME_DIR", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, none)
	}
	for _, name := range []string{"SSH_AUTH_SOCK", "DISPLAY", "WAYLAND_DISPLAY", "TMUX", "VISUAL", "EDITOR"} {
		t.Setenv(name, "")
	}
	t.Setenv("SHELL", filepath.Join(none, "noshell"))
}
