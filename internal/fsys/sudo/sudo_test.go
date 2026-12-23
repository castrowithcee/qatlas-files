//go:build unix

package sudo

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const patient = 10 * time.Second

// fakeSudo stands in for sudo. It gives no rights and logs into the folder it gets in place of LOG, where files say how
// it behaves.
const fakeSudo = `#!/bin/sh
log='LOG'
echo "$*" >>"$log/calls"
if [ "$1" = -n ]; then [ -e "$log/nopasswd" ]; exit; fi
echo $$ >>"$log/started"
prompt=$4; shift 7
if [ -e "$log/strange" ]; then
	printf 'Verification code: ' >&2
	read -r got; echo "got $got" >"$log/sent"; exit 1
fi
if [ ! -e "$log/nopasswd" ] || [ -e "$log/liar" ]; then
	echo 'We trust you have received the usual lecture.' >&2
	tries=0
	if [ -e "$log/busy" ]; then printf %s "$prompt" >&2; while : >"$log/late"; do :; done; fi
	while printf %s "$prompt" >&2; read -r got; do
		echo "$got" >>"$log/sent"
		if [ "$got" = "$(cat "$log/password")" ]; then break; fi
		tries=$((tries+1))
		if [ $tries = 3 ]; then echo 'sudo: 3 incorrect password attempts' >&2; exit 1; fi
		echo 'Sorry, try again.' >&2
	done
fi
if [ -e "$log/denied" ]; then echo 'me is not in the sudoers file.' >&2; exit 1; fi
echo $$ >"$log/pid"
exec "$@"
`

// device is this device with the fake sudo and a person who answers.
type device struct {
	*testing.T
	log    string
	keeper *Keeper
	files  fsys.FS
	length time.Duration

	mu     sync.Mutex
	asked  []Question
	answer func(Question) ([]byte, error)
}

func newDevice(t *testing.T, length time.Duration, behaves ...string) *device {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root needs no sudo")
	}
	d := &device{T: t, log: t.TempDir(), length: length, answer: func(Question) ([]byte, error) { return []byte("right"), nil }}
	// No real sudo is in the PATH, whatever goes wrong.
	bin := t.TempDir()
	for _, dir := range []string{"/usr/bin", "/bin"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), "su") {
				_ = os.Symlink(filepath.Join(dir, e.Name()), filepath.Join(bin, e.Name()))
			}
		}
	}
	t.Setenv("PATH", bin)
	for _, name := range behaves {
		d.write(name, "")
	}
	d.write("password", "right\n")
	if err := os.WriteFile(filepath.Join(bin, "sudo"), []byte(strings.ReplaceAll(fakeSudo, "LOG", d.log)), 0o700); err != nil {
		t.Fatal(err)
	}
	d.keeper = New(func() time.Duration { return d.length })
	d.keeper.Attach(func(_ context.Context, q Question) ([]byte, error) {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.asked = append(d.asked, q)
		return d.answer(q)
	}, func() {})
	d.files = d.keeper.FS("", locked{local.New()}, Device{})
	t.Cleanup(func() {
		d.keeper.Close()
		// Close does not wait, and what still runs writes into the folder that goes next.
		for _, pid := range strings.Fields(d.read("started")) {
			d.gone(d.number(pid))
		}
	})
	return d
}

func (d *device) write(name, text string) {
	d.Helper()
	if err := os.WriteFile(filepath.Join(d.log, name), []byte(text), 0o600); err != nil {
		d.Fatal(err)
	}
}

func (d *device) read(name string) string {
	data, _ := os.ReadFile(filepath.Join(d.log, name))
	return string(data)
}

func (d *device) questions() []Question {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]Question(nil), d.asked...)
}

func (d *device) wantQuestions(n int) {
	d.Helper()
	if got := d.questions(); len(got) != n {
		d.Errorf("asked %d times, want %d: %+v", len(got), n, got)
	}
}

// look is one call that needs more rights.
func (d *device) look(ctx context.Context) error { _, err := d.files.Stat(ctx, d.log); return err }

func (d *device) ok(err error) {
	d.Helper()
	if err != nil {
		d.Fatal(err)
	}
}

// refused checks that err still is a missing right, and why sudo did not help.
func (d *device) refused(err, why error) {
	d.Helper()
	if !errors.Is(err, fsys.ErrPermission) || why != nil && !errors.Is(err, why) {
		d.Errorf("error %v, want a missing right with %v", err, why)
	}
}

// pid is the running service.
func (d *device) pid() int { d.Helper(); return d.number(strings.TrimSpace(d.read("pid"))) }

func (d *device) number(text string) int {
	d.Helper()
	pid, err := strconv.Atoi(text)
	if err != nil {
		d.Fatal(err)
	}
	return pid
}

func (d *device) gone(pid int) {
	d.Helper()
	testwait.Until(d, patient, "the end of the service", func() bool { return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) })
}

// locked is a device whose user has no rights at all.
type locked struct{ *local.FS }

func deny(ctx context.Context, op fsys.Op, names ...string) error {
	for _, name := range names {
		if err := fsys.CheckPath(op, name); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return &fsys.Error{Op: op, Path: names[0], Err: err}
	}
	return &fsys.Error{Op: op, Path: names[0], Kind: fsys.ErrPermission}
}

func (locked) List(ctx context.Context, p string) (fsys.Listing, error) {
	return nil, deny(ctx, fsys.OpList, p)
}
func (locked) Stat(ctx context.Context, p string) (fsys.Info, error) {
	return fsys.Info{}, deny(ctx, fsys.OpStat, p)
}
func (locked) Lstat(ctx context.Context, p string) (fsys.Info, error) {
	return fsys.Info{}, deny(ctx, fsys.OpLstat, p)
}
func (locked) ReadLink(ctx context.Context, p string) (string, error) {
	return "", deny(ctx, fsys.OpReadLink, p)
}
func (locked) Open(ctx context.Context, p string) (fsys.File, error) {
	return nil, deny(ctx, fsys.OpOpen, p)
}
func (locked) Space(ctx context.Context, p string) (fsys.Space, error) {
	return fsys.Space{}, deny(ctx, fsys.OpSpace, p)
}
func (locked) Create(ctx context.Context, p string, _ fs.FileMode, _ io.Reader) error {
	return deny(ctx, fsys.OpCreate, p)
}
func (locked) Replace(ctx context.Context, p string, _ fsys.Content, _ fsys.Version) (fsys.Info, error) {
	return fsys.Info{}, deny(ctx, fsys.OpReplace, p)
}
func (locked) Rename(ctx context.Context, from, to string) error {
	return deny(ctx, fsys.OpRename, from, to)
}
func (locked) RenameOver(ctx context.Context, from, to string) error {
	return deny(ctx, fsys.OpRename, from, to)
}
func (locked) Remove(ctx context.Context, p string) error { return deny(ctx, fsys.OpRemove, p) }
func (locked) Mkdir(ctx context.Context, p string, _ fs.FileMode) error {
	return deny(ctx, fsys.OpMkdir, p)
}
func (locked) Symlink(ctx context.Context, _, p string) error { return deny(ctx, fsys.OpSymlink, p) }
func (locked) Chmod(ctx context.Context, p string, _ fs.FileMode) error {
	return deny(ctx, fsys.OpChmod, p)
}
func (locked) Chown(ctx context.Context, p string, _, _ int) error { return deny(ctx, fsys.OpChown, p) }
func (locked) SetModTime(ctx context.Context, p string, _ time.Time) error {
	return deny(ctx, fsys.OpSetModTime, p)
}

func TestContract(t *testing.T) {
	d := newDevice(t, UntilClose)
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		return fsystest.Target{FS: d.files, Dir: t.TempDir(), Link: os.Link, UTF8Only: onlyUTF8(t),
			Inode: func(path string) (uint64, error) {
				info, err := os.Stat(path)
				if err != nil {
					return 0, err
				}
				return info.Sys().(*syscall.Stat_t).Ino, nil
			},
			Fill: func(dir string, n int) error {
				for i := range n {
					if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(i)), nil, 0o600); err != nil {
						return err
					}
				}
				return nil
			}}
	})
	d.wantQuestions(1)
}

func onlyUTF8(t *testing.T) bool {
	return os.WriteFile(filepath.Join(t.TempDir(), "\xff"), nil, 0o600) != nil
}

func TestPassword(t *testing.T) {
	d := newDevice(t, time.Hour)
	tries := []string{"wrong", "right"}
	var given [][]byte
	d.answer = func(q Question) ([]byte, error) {
		text := []byte(tries[0])
		tries, given = tries[1:], append(given, text)
		return text, nil
	}
	d.ok(d.look(t.Context()))
	want := Question{Path: d.log, Password: true, Length: time.Hour}
	again := want
	again.Again = true
	if got := d.questions(); len(got) != 2 || got[0] != want || got[1] != again {
		t.Errorf("asked %+v", got)
	}
	if s := d.keeper.State(""); !s.Open || s.Left <= 59*time.Minute || s.Ending {
		t.Errorf("state %+v", s)
	}
	d.ok(d.look(t.Context()))
	d.wantQuestions(2)
	for _, text := range given {
		if len(bytes.Trim(text, "\x00")) > 0 {
			t.Error("the password stays in memory")
		}
	}
	if calls := d.read("calls"); strings.Contains(calls, "right") || strings.Contains(calls, "wrong") || !strings.Contains(calls, "-k -S") {
		t.Errorf("arguments of sudo:\n%s", calls)
	}
}

func TestThreeWrongPasswords(t *testing.T) {
	d := newDevice(t, time.Hour)
	d.answer = func(Question) ([]byte, error) { return []byte("wrong-answer"), nil }
	err := d.look(t.Context())
	d.refused(err, ErrWrong)
	if strings.Contains(err.Error(), "wrong-answer") {
		t.Errorf("the message holds the password: %v", err)
	}
	d.wantQuestions(3)
	if d.keeper.Open() {
		t.Error("sudo is open")
	}
}

func TestWithoutPassword(t *testing.T) {
	d := newDevice(t, time.Hour, "nopasswd")
	d.answer = func(Question) ([]byte, error) { return nil, errors.New("no") }
	d.refused(d.look(t.Context()), nil)
	if d.read("pid") != "" {
		t.Error("the rights were used before the person agreed")
	}
	d.answer = func(Question) ([]byte, error) { return nil, nil }
	d.ok(d.look(t.Context()))
	if got := d.questions(); len(got) != 2 || got[0].Password || got[1].Password {
		t.Errorf("asked %+v", got)
	}
	d.ok(d.look(t.Context()))
	d.wantQuestions(2)
}

// TestListOfSudoIsWrong is for rules where the list needs no password but the service does.
func TestListOfSudoIsWrong(t *testing.T) {
	d := newDevice(t, time.Hour, "nopasswd", "liar")
	d.ok(d.look(t.Context()))
	if got := d.questions(); len(got) != 2 || got[0].Password || !got[1].Password {
		t.Errorf("asked %+v", got)
	}
}

func TestPasswordGoesOnlyToThePrompt(t *testing.T) {
	d := newDevice(t, time.Hour, "strange")
	l := launch{starter: Device{}, patience: 300 * time.Millisecond, ask: func(context.Context, bool, bool) ([]byte, error) {
		t.Error("asked without a prompt")
		return []byte("right"), nil
	}}
	_, err := l.run(t.Context())
	var e *Error
	if !errors.As(err, &e) || e.Kind != ErrFailed || e.Detail != "Verification code:" {
		t.Errorf("error %v", err)
	}
	if got := d.read("sent"); strings.Contains(got, "right") {
		t.Errorf("sent %q", got)
	}
}

func TestRefusals(t *testing.T) {
	d := newDevice(t, time.Hour, "denied")
	d.refused(d.look(t.Context()), ErrNotAllowed)

	d = newDevice(t, time.Hour)
	d.ok(os.Remove(filepath.Join(os.Getenv("PATH"), "sudo")))
	d.refused(d.look(t.Context()), ErrNoSudo)
	d.wantQuestions(0)

	d = newDevice(t, time.Hour)
	id := filepath.Join(os.Getenv("PATH"), "id")
	d.ok(os.Remove(id))
	d.ok(os.WriteFile(id, []byte("#!/bin/sh\necho 0\n"), 0o700))
	d.refused(d.look(t.Context()), nil)
	d.refused(d.look(t.Context()), nil)
	d.wantQuestions(0)
	if d.read("calls") != "" {
		t.Error("root used sudo")
	}
}

func TestTimeEnds(t *testing.T) {
	d := newDevice(t, time.Second)
	f, err := d.files.Open(t.Context(), filepath.Join(d.log, "password"))
	d.ok(err)
	pid := d.pid()
	testwait.Until(t, patient, "the time to end", func() bool { return !d.keeper.State("").Open })
	if !d.keeper.State("").Ending {
		t.Error("the service did not wait for the open file")
	}
	got := make([]byte, 5)
	if _, err := f.ReadAt(t.Context(), got, 0); err != nil || string(got) != "right" {
		t.Errorf("read %q, %v", got, err)
	}
	d.ok(f.Close())
	d.gone(pid)
	if d.keeper.Open() {
		t.Error("sudo is still open")
	}
	d.length = time.Hour
	d.ok(d.look(t.Context()))
	d.wantQuestions(2)
}

func TestEveryOperationAsks(t *testing.T) {
	d := newDevice(t, OneOperation)
	d.ok(d.look(t.Context()))
	pid := d.pid()
	d.gone(pid)
	d.ok(d.look(t.Context()))
	d.wantQuestions(2)

	one, end := fsys.AsOne(t.Context())
	d.ok(d.look(one))
	d.ok(d.look(one))
	inner, innerEnd := fsys.AsOne(one)
	d.ok(d.look(inner))
	innerEnd()
	d.ok(d.look(one))
	d.wantQuestions(3)
	if s := d.keeper.State(""); s.Open || !s.Ending {
		t.Errorf("state %+v", s)
	}
	pid = d.pid()
	end()
	d.gone(pid)

	// A no counts for the whole operation as well.
	d.answer = func(Question) ([]byte, error) { return nil, errors.New("no") }
	one, end = fsys.AsOne(t.Context())
	defer end()
	d.refused(d.look(one), nil)
	d.refused(d.look(one), nil)
	d.wantQuestions(4)
}

func TestOneQuestionForEveryoneWaiting(t *testing.T) {
	for _, length := range []time.Duration{time.Hour, OneOperation} {
		d := newDevice(t, length)
		ctx, end := t.Context(), func() {}
		if length == OneOperation {
			ctx, end = fsys.AsOne(ctx)
		}
		hold := make(chan struct{})
		d.answer = func(Question) ([]byte, error) { <-hold; return []byte("right"), nil }
		var all sync.WaitGroup
		for range 5 {
			all.Go(func() {
				if err := d.look(ctx); err != nil {
					t.Error(err)
				}
			})
		}
		left, leave := context.WithCancel(ctx)
		all.Go(func() {
			if err := d.look(left); !errors.Is(err, context.Canceled) {
				t.Errorf("error %v", err)
			}
		})
		testwait.Until(t, patient, "all to wait", func() bool {
			d.keeper.mu.Lock()
			defer d.keeper.mu.Unlock()
			a := d.keeper.doors[""].starting
			return a != nil && a.waiting == 6
		})
		leave()
		close(hold)
		all.Wait()
		d.wantQuestions(1)
		end()
		if length == OneOperation {
			d.gone(d.pid())
		}
	}
}

// waits tells when a call starts to wait for its end.
type waits struct {
	context.Context
	now func()
}

func (w waits) Done() <-chan struct{} { w.now(); return w.Context.Done() }

// TestOperationsAskInTurn has a second operation and a single call arrive while the question of the first one waits.
func TestOperationsAskInTurn(t *testing.T) {
	for _, first := range []string{"right", ""} {
		d := newDevice(t, OneOperation)
		asking, hold := make(chan struct{}), make(chan struct{})
		d.answer = func(q Question) ([]byte, error) {
			if q.Path != d.log {
				return []byte("right"), nil
			}
			close(asking)
			<-hold
			if first == "" {
				return nil, errors.New("no")
			}
			return []byte(first), nil
		}
		one, endOne := fsys.AsOne(t.Context())
		two, endTwo := fsys.AsOne(t.Context())
		var all sync.WaitGroup
		all.Go(func() {
			if err := d.look(one); (err == nil) != (first != "") {
				t.Errorf("first operation: %v", err)
			}
		})
		<-asking
		left, leave := context.WithCancel(t.Context())
		var waiting sync.WaitGroup
		later := func(group *sync.WaitGroup, ctx context.Context, name string, want error) {
			waiting.Add(1)
			group.Go(func() {
				_, err := d.files.Stat(waits{ctx, sync.OnceFunc(waiting.Done)}, filepath.Join(d.log, name))
				if !errors.Is(err, want) {
					t.Errorf("%s: %v, want %v", name, err, want)
				}
			})
		}
		later(&all, two, "password", nil)
		later(&all, t.Context(), "calls", nil)
		var gone sync.WaitGroup
		later(&gone, left, "started", context.Canceled)
		waiting.Wait()
		d.refused(d.look(fsys.Quiet(t.Context())), nil)
		leave()
		gone.Wait()
		close(hold)
		all.Wait()
		endOne()
		endTwo()
		paths := map[string]int{}
		for _, q := range d.questions() {
			paths[filepath.Base(q.Path)]++
		}
		if len(d.questions()) != 3 || paths["password"] != 1 || paths["calls"] != 1 {
			t.Errorf("asked for %v", paths)
		}
	}
}

func TestQuestionGoesWithTheLastOneWaiting(t *testing.T) {
	d := newDevice(t, time.Hour, "busy")
	asking, gone := make(chan struct{}), make(chan struct{})
	d.keeper.Attach(func(ctx context.Context, _ Question) ([]byte, error) {
		close(asking)
		<-ctx.Done()
		close(gone)
		// The busy program outlives the test for a moment, which the cleanup has to bear.
		time.Sleep(30 * time.Millisecond)
		return nil, ctx.Err()
	}, func() {})
	ctx, leave := context.WithCancel(t.Context())
	go func() { <-asking; leave() }()
	if err := d.look(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
	<-gone
}

func TestQuietAsksNothing(t *testing.T) {
	d := newDevice(t, time.Hour)
	quiet := fsys.Quiet(t.Context())
	d.refused(d.look(quiet), nil)
	d.wantQuestions(0)
	d.ok(d.look(t.Context()))
	d.ok(d.look(quiet))
	d.refused(d.look(fsys.OwnRights(t.Context())), nil)
	d.wantQuestions(1)
}

func TestEnd(t *testing.T) {
	d := newDevice(t, UntilClose)
	for i, end := range []func(){func() { d.keeper.End("") }, d.keeper.EndAll, d.keeper.Close} {
		d.ok(d.look(t.Context()))
		if s := d.keeper.State(""); !s.Open || s.Left != 0 {
			t.Errorf("state %+v", s)
		}
		pid := d.pid()
		end()
		d.gone(pid)
		d.wantQuestions(i + 1)
	}
	d.refused(d.look(t.Context()), nil)
	d.wantQuestions(3)
}

func TestServiceThatEndsComesBack(t *testing.T) {
	d := newDevice(t, time.Hour)
	d.ok(d.look(t.Context()))
	d.ok(syscall.Kill(d.pid(), syscall.SIGKILL))
	testwait.Until(t, patient, "the end to show", func() bool { return !d.keeper.Open() })
	d.ok(d.look(t.Context()))
	d.wantQuestions(2)
}

// half takes some content before it fails, as a rename at the end would.
type half struct{ locked }

func (h half) Create(ctx context.Context, p string, perm fs.FileMode, content io.Reader) error {
	_, _ = content.Read(make([]byte, 1))
	return h.locked.Create(ctx, p, perm, content)
}

func TestContentIsNeverTakenTwice(t *testing.T) {
	d := newDevice(t, time.Hour)
	files := d.keeper.FS("", half{locked{local.New()}}, Device{})
	d.refused(files.Create(t.Context(), filepath.Join(d.log, "new"), 0o600, strings.NewReader("content")), nil)
	d.wantQuestions(0)
}

// TestRightsTheCallerChooses asks nothing for calls that want the rights of the user, and at once for those of root.
func TestRightsTheCallerChooses(t *testing.T) {
	d := newDevice(t, UntilClose)
	ctx := t.Context()
	if _, err := d.files.Stat(fsys.OwnRights(ctx), d.log); !errors.Is(err, fsys.ErrPermission) {
		t.Errorf("got %v", err)
	}
	d.wantQuestions(0)
	if !d.files.Can(fsys.CanRoot) || local.New().Can(fsys.CanRoot) {
		t.Error("only sudo offers the rights of root")
	}
	// The user may read the root folder as well.
	if _, err := d.files.Stat(fsys.AsRoot(ctx), "/"); err != nil {
		t.Error(err)
	}
	d.wantQuestions(1)
	if d.questions()[0].Path != "/" {
		t.Errorf("got %+v", d.questions())
	}
	if _, err := d.files.Stat(fsys.OwnRights(fsys.AsRoot(ctx)), d.log); !errors.Is(err, fsys.ErrPermission) {
		t.Errorf("the inner choice does not count: %v", err)
	}
	if _, err := d.files.Stat(fsys.AsRoot(fsys.OwnRights(ctx)), d.log); err != nil {
		t.Error(err)
	}
}
