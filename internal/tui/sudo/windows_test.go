package sudo_test

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/admin"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	sudotab "github.com/castrowithcee/qatlas-files/internal/tui/sudo"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

type elevatedKey struct{}

// windows is this device with Windows. Everything below /C:/Tools needs the rights of an administrator, which a process
// in memory has.
type windows struct {
	*testing.T
	files  *memfs.FS
	length time.Duration
	// lacks is why there is no window, and answers what comes of one that is open.
	lacks   error
	answers chan error
}

func (w *windows) Start(context.Context, string, io.Writer) (io.ReadWriteCloser, error) {
	return nil, errors.New("there is no sudo")
}

func (w *windows) Available() error { return w.lacks }

func (w *windows) Open(ctx context.Context, limit time.Duration) (sudo.Service, error) {
	select {
	case err := <-w.answers:
		if err != nil {
			return nil, err
		}
	case <-ctx.Done():
		return nil, context.Cause(ctx)
	}
	here, there := net.Pipe()
	go func() { _ = wire.Serve(context.WithValue(context.Background(), elevatedKey{}, true), there, w.files) }()
	return wire.New(ctx, here, limit)
}

const tool = "/C:/Tools/tool.txt"

func onWindows(t *testing.T) *windows {
	w := &windows{T: t, files: memfs.New(), length: 5 * time.Minute, answers: make(chan error, 1)}
	w.files.Windows = true
	for _, dir := range []string{"/C:", "/C:/Tools", "/C:/work"} {
		w.ok(w.files.Mkdir(t.Context(), dir, 0o755))
	}
	w.ok(w.files.Create(t.Context(), tool, 0o644, strings.NewReader("text")))
	w.files.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if ctx.Value(elevatedKey{}) == nil && (name == "/C:/Tools" && op == fsys.OpList || strings.HasPrefix(name, "/C:/Tools/")) {
			return fsys.ErrPermission
		}
		return nil
	}
	return w
}

func (w *windows) ok(err error) {
	w.Helper()
	if err != nil {
		w.Fatal(err)
	}
}

func (w *windows) start(language string, width int, at string, opts tui.Options) *tuitest.Screen {
	w.Helper()
	files, queue := tuitest.Store(w.T, w.TempDir()), &jobs.Queue{}
	w.ok(files.Appearance.Update(func(a *store.Appearance) error { a.Language = language; return nil }))
	w.ok(files.FolderView.Update(func(v *store.FolderView) error { v.Preview = false; return nil }))
	keeper := sudo.New(func() time.Duration { return w.length })
	w.Cleanup(keeper.Close)
	w.Cleanup(func() { queue.Close(time.Second) })
	device := keeper.FS("", w.files, w)
	connect := func(context.Context, string) (fsys.FS, error) { return device, nil }
	opts.Store, opts.Start = files, tui.Target{Path: at}
	opts.Areas = []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}, Jobs: queue}), sudotab.Area(keeper)}
	return tuitest.NewAsync(w.T, tuitest.Plain, width, 24, opts)
}

func TestGoldenWindowQuestion(t *testing.T) {
	testwait.NotOnWindows(t, "the path in the question looks different there")
	for name, c := range map[string]struct {
		language, title string
		width           int
		length          time.Duration
	}{
		"windows-80-en": {"english", "Administrator rights", 80, 5 * time.Minute},
		"windows-40-de": {"deutsch", "Administratorrechte", 40, sudo.UntilClose},
	} {
		f := &fake{}
		s := start(t, f, c.language, c.width)
		got := f.put(t, sudo.Question{Path: "/C:/Program Files/Tool/settings.ini", Window: true, Length: c.length})
		s.WaitFor(c.title)
		s.Golden(name)
		s.Press("y")
		if r := <-got; r != (reply{}) {
			t.Errorf("got %+v", r)
		}
	}
}

func TestGoldenAdministratorRights(t *testing.T) {
	w := onWindows(t)
	s := w.start("english", 100, "/C:/Tools", tui.Options{})
	s.WaitFor("Go on with administrator rights on this device?")
	s.Has(fsys.Native("", "/C:/Tools"), "a window of its own", "for 5 min")
	s.Lacks("sudo", "password")
	s.Press("y")
	s.WaitFor("answer the window of Windows")
	s.Golden("window-100-en")
	// The interface goes on while the window is open.
	s.Press(":")
	s.Type("administrator")
	s.Has("do end administrator rights ", "do end administrator rights on all hosts")
	s.Press("esc", "z")
	s.Has("Administrator rights are not open on this host.")
	s.Press("Z")
	s.Has("Administrator rights are not open on any host.")

	w.answers <- nil
	s.WaitFor("tool.txt")
	s.WaitFor("administrator rights: 5 min")
	s.Lacks("answer the window", "sudo")
	s.Press("z")
	s.WaitFor("The administrator rights have ended.")
	s.Lacks("administrator rights: ")

	s.Press("R")
	s.WaitFor("Go on with administrator rights")
	s.Press("y")
	s.WaitFor("answer the window")
	w.answers <- nil
	s.WaitFor("administrator rights: 5 min")
	s.Press("Z")
	s.WaitFor("The administrator rights have ended.")
}

func TestAdministratorRightsInGerman(t *testing.T) {
	w := onWindows(t)
	w.length = sudo.OneOperation
	s := w.start("deutsch", 80, "/C:/Tools", tui.Options{})
	s.WaitFor("Mit Administratorrechten weitermachen?")
	s.Press("y")
	s.WaitFor("Antworte im Fenster von Windows")
	w.answers <- nil
	s.WaitFor("tool.txt")
	s.Press("z")
	s.Has("Auf diesem Host sind keine Administratorrechte offen.")
	s.Lacks("sudo")
}

// TestNoAdministratorRights wants a reason for each failure, and no question where one is known before.
func TestNoAdministratorRights(t *testing.T) {
	const denied = "You have no permission for this"
	for name, c := range map[string]struct {
		lacks, answer error
		// no is the answer to the question of qfiles itself.
		no       bool
		say      string
		elevated bool
	}{
		"no to qfiles":     {no: true, say: denied + "."},
		"no to Windows":    {answer: sudo.ErrDeclined, say: denied + "."},
		"no program":       {answer: &sudo.Error{Kind: admin.ErrNoProgram}, say: "cannot open the program file of qfiles"},
		"no answer":        {answer: &sudo.Error{Kind: admin.ErrTimeout}, say: "got no answer in time"},
		"something else":   {answer: &sudo.Error{Kind: admin.ErrFailed, Detail: "the disk is broken"}, say: "could not get administrator rights: the disk is broken"},
		"no administrator": {answer: &sudo.Error{Kind: admin.ErrNotAdmin}, say: "Windows gave no administrator rights"},
		"no window":        {lacks: &sudo.Error{Kind: admin.ErrNoWindow}, say: "a session over SSH, for example, has no place"},
		"elevated":         {lacks: sudo.ErrRoot, elevated: true, say: denied + "."},
	} {
		t.Run(name, func(t *testing.T) {
			w := onWindows(t)
			w.lacks = c.lacks
			s := w.start("english", 200, "/C:/Tools", tui.Options{Admin: c.elevated})
			if c.lacks == nil {
				s.WaitFor("Go on with administrator rights")
				s.Press(map[bool]string{true: "esc", false: "y"}[c.no])
			}
			if !c.no {
				w.answers <- c.answer // Nobody takes it where no window opens.
			}
			s.WaitFor(c.say)
			s.Lacks("Go on with", "sudo", "answer the window")
			if c.elevated {
				s.Has("You are administrator")
			}
		})
	}
}

// TestDeletingWithAdministratorRights deletes nothing for good before the person has agreed to that.
func TestDeletingWithAdministratorRights(t *testing.T) {
	testwait.NotOnWindows(t, "the test would reach the Recycle Bin of this device")
	w := onWindows(t)
	closed := w.files.Before
	w.files.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList || op == fsys.OpLstat || op == fsys.OpStat {
			return nil
		}
		return closed(ctx, op, name)
	}
	s := w.start("english", 100, tool, tui.Options{})
	s.WaitFor("> [ ]   tool.txt")
	s.Press("d")
	s.WaitFor("tool.txt cannot go to the trash.")
	s.Has("Deleting for good cannot be undone.")
	if _, err := w.files.Lstat(t.Context(), tool); err != nil {
		t.Fatalf("it is gone before a yes: %v", err)
	}
	s.Press("y")
	s.WaitFor("Go on with administrator rights")
	s.Press("y")
	s.WaitFor("answer the window")
	w.answers <- nil
	s.WaitFor("This folder is empty.")
	if _, err := w.files.Lstat(t.Context(), tool); !errors.Is(err, fsys.ErrNotExist) {
		t.Errorf("got %v", err)
	}
}
