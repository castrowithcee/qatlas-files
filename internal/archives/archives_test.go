package archives

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// place is a folder on this device, which stands for another host where a test says so.
type place struct {
	*testing.T
	fsys.FS
	dir     string
	journal *fileops.Journal
	// calls are the programs that ran.
	calls []string
	// lacks are programs the place does not have.
	lacks []string
	// before, where not nil, runs before every command.
	before func(fsys.Command)
}

func newPlace(t *testing.T) *place {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	return &place{T: t, FS: local.New(), dir: dir, journal: &fileops.Journal{}}
}

func (p *place) Run(ctx context.Context, cmd fsys.Command) (int, error) {
	if p.before != nil {
		p.before(cmd)
	}
	p.calls = append(p.calls, strings.Join(cmd.Args, " "))
	if cmd.Args[2] == askTools {
		cmd.Args = slices.DeleteFunc(slices.Clone(cmd.Args), func(arg string) bool { return slices.Contains(p.lacks, arg) })
	}
	return p.FS.Run(ctx, cmd)
}

// write makes files below the place, and folders for names that end with "/".
func (p *place) write(files map[string]string) {
	p.Helper()
	for _, name := range slices.Sorted(maps.Keys(files)) {
		at := filepath.Join(p.dir, name)
		must(p, os.MkdirAll(filepath.Dir(at), 0o755))
		if strings.HasSuffix(name, "/") {
			must(p, os.MkdirAll(at, 0o755))
		} else {
			must(p, os.WriteFile(at, []byte(files[name]), 0o640))
		}
	}
}

// pack packs names into out, on this device where host is empty.
func (p *place) pack(ctx context.Context, host, out string, f Format, names ...string) (*jobs.Progress, error) {
	spec := PackSpec{Host: host, Dir: p.dir, Name: out, Format: f, Programs: &Programs{}, Journal: p.journal,
		Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }}
	for _, name := range names {
		spec.Paths = append(spec.Paths, filepath.Join(p.dir, name))
	}
	progress := &jobs.Progress{}
	return progress, NewPack(spec).Run(ctx, progress)
}

// holds describes what an archive holds.
func holds(t *testing.T, files fsys.FS, at string) map[string]string {
	t.Helper()
	out, in := map[string]string{}, archive.New(files)
	var walk func(dir string)
	walk = func(dir string) {
		entries, err := fsys.Entries(t.Context(), in, at+dir)
		must(t, err)
		for name, info := range entries {
			name = dir + "/" + name
			about := fmt.Sprintf("%v %d ", info.Mode, info.ModTime.Unix())
			switch {
			case info.Mode.IsDir():
				walk(name)
			case info.Link != "":
				about = "-> " + info.Link
			default:
				f, err := in.Open(t.Context(), at+name)
				must(t, err)
				data, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(t.Context(), f), 0, info.Size))
				must(t, err)
				must(t, f.Close())
				about += string(data)
			}
			out[name] = about
		}
	}
	walk("")
	return out
}

// only fails where the folder holds something beside names, such as a temporary file.
func (p *place) only(names ...string) {
	p.Helper()
	entries, err := os.ReadDir(p.dir)
	must(p, err)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	slices.Sort(names)
	if !slices.Equal(got, names) {
		p.Errorf("the folder holds %q, want %q", got, names)
	}
}

// used reports whether a program packed.
func (p *place) used() bool {
	return slices.ContainsFunc(p.calls, func(call string) bool { return strings.HasPrefix(call, "env ") })
}

func need(t *testing.T, f Format) {
	t.Helper()
	for _, name := range map[Format][]string{Zip: {"zip"}, TarGz: {"tar", "gzip"}, TarZst: {"tar", "zstd"}}[f] {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(err)
		}
	}
}

// TestBothWays packs the same tree with the programs and with qfiles.
func TestBothWays(t *testing.T) {
	for _, f := range Formats {
		t.Run(string(f), func(t *testing.T) {
			need(t, f)
			p := newPlace(t)
			p.write(map[string]string{"in/-x": "option", "in/ a b ": "spaces", "in/sub/deep/é.txt": "deep", "in/empty/": "", "in/nothing": "", `in/back\n*?[a]'"`: "odd",
				"in/large": strings.Repeat("0123456789", 300_000), "one": "1", "other": "stays out", "-y": "another option"})
			must(t, os.Symlink("../one", filepath.Join(p.dir, "in/link")))
			must(t, os.Symlink("/nowhere", filepath.Join(p.dir, "in/broken")))
			must(t, os.Chmod(filepath.Join(p.dir, "in/nothing"), 0o755))
			chosen := []string{"in", "one", "-y", "in/sub"}
			own, host := "own."+string(f), "host."+string(f)

			done, err := p.pack(t.Context(), "", own, f, chosen...)
			must(t, err)
			if len(p.calls) > 0 || done.Failed() {
				t.Errorf("on this device ran %q", p.calls)
			}
			_, err = p.pack(t.Context(), "web", host, f, chosen...)
			must(t, err)
			if !p.used() {
				t.Error("the host did not pack itself")
			}
			want := holds(t, p.FS, filepath.Join(p.dir, own))
			if got := holds(t, p.FS, filepath.Join(p.dir, host)); !maps.Equal(got, want) {
				t.Errorf("the host packed\n%q, qfiles\n%q", got, want)
			}
			if len(want) != 14 || !strings.HasSuffix(want["/-y"], "another option") || want["/in/link"] != "-> ../one" || !strings.HasPrefix(want["/in/nothing"], "-rwxr-xr-x") {
				t.Errorf("the archive holds %d entries: %.500q", len(want), fmt.Sprint(want))
			}
			p.only("in", "one", "other", "-y", own, host)
			if rec, ok := p.journal.Last(); !ok || rec.Kind != fileops.Create || len(rec.Entries) != 1 || rec.Entries[0].State.Name != host {
				t.Errorf("the journal has %+v", rec)
			}
		})
	}
}

// TestWithoutPrograms lets qfiles pack where the host lacks what it needs.
func TestWithoutPrograms(t *testing.T) {
	for f, lack := range map[Format]string{Zip: "zip", TarGz: "gzip", TarZst: "zstd"} {
		p := newPlace(t)
		p.lacks = []string{lack}
		p.write(map[string]string{"a": "1"})
		_, err := p.pack(t.Context(), "web", "out", f, "a")
		must(t, err)
		if p.used() || len(holds(t, p.FS, filepath.Join(p.dir, "out"))) != 1 {
			t.Errorf("%s: %q", f, p.calls)
		}
	}
}

// TestLineBreak has a name that zip cannot read from its list.
func TestLineBreak(t *testing.T) {
	for _, f := range Formats {
		need(t, f)
		p := newPlace(t)
		p.write(map[string]string{"in/a\nb": "1"})
		_, err := p.pack(t.Context(), "web", "out", f, "in")
		must(t, err)
		if got := holds(t, p.FS, filepath.Join(p.dir, "out")); !strings.HasSuffix(got["/in/a\nb"], "1") {
			t.Errorf("%s: %q", f, got)
		}
	}
}

// TestWholeFolder chooses everything in the folder the archive goes to, and the folder itself.
func TestWholeFolder(t *testing.T) {
	for _, host := range []string{"", "web"} {
		for _, f := range Formats {
			need(t, f)
			p := newPlace(t)
			p.write(map[string]string{"in/a": "1", "in/b": "2"})
			root := p.dir
			p.dir = filepath.Join(root, "in")
			_, err := p.pack(t.Context(), host, "all", f, "a", "b")
			must(t, err)
			if got := holds(t, p.FS, filepath.Join(p.dir, "all")); len(got) != 2 || got["/a"] == "" {
				t.Errorf("%s: %q", f, got)
			}
			must(t, os.Remove(filepath.Join(p.dir, "all")))
			_, err = p.pack(t.Context(), host, "all", f, ".")
			must(t, err)
			if got := holds(t, p.FS, filepath.Join(p.dir, "all")); len(got) != 3 || got["/in/a"] == "" {
				t.Errorf("%s: %q", f, got)
			}
		}
	}
}

func TestSpecialFilesStayOut(t *testing.T) {
	for _, host := range []string{"", "web"} {
		need(t, TarGz)
		p := newPlace(t)
		p.write(map[string]string{"in/a": "1"})
		must(t, syscall.Mkfifo(filepath.Join(p.dir, "in/pipe"), 0o600))
		spec := PackSpec{Host: host, Dir: p.dir, Name: "out", Paths: []string{p.dir + "/in"}, Format: TarGz, Programs: &Programs{}, Journal: p.journal,
			Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }}
		work, queue := NewPack(spec), &jobs.Queue{}
		ended := make(chan jobs.Status, 1)
		id := queue.Add(jobs.Spec{Title: func() string { return "" }, Run: work.Run, Ended: func(s jobs.Status) { ended <- s }})
		s := <-ended
		if s.State != jobs.Failed || s.Err != nil || len(s.Failures) != 1 || !errors.Is(s.Failures[0].Err, fileops.ErrSpecial) || work.Made() != p.dir+"/out" {
			t.Errorf("%q: %+v", host, s)
		}
		if got := holds(t, p.FS, p.dir+"/out"); len(got) != 2 {
			t.Errorf("%q: %q", host, got)
		}
		queue.Retry(id)
		if s = <-ended; s.State != jobs.Done {
			t.Errorf("%q: again: %+v", host, s)
		}
		_, err := p.pack(t.Context(), host, "none", TarGz, "in/pipe")
		if !errors.Is(err, ErrNothing) {
			t.Errorf("%q: error %v", host, err)
		}
		p.only("in", "out")
	}
}

func TestUnreadable(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("permissions do not stop root")
	}
	for _, host := range []string{"", "web"} {
		for _, f := range Formats {
			need(t, f)
			p := newPlace(t)
			p.write(map[string]string{"in/a": "1", "in/b": "2", "in/c": "3", "in/d": "4"})
			for _, name := range []string{"in/b", "in/d"} {
				must(t, os.Chmod(filepath.Join(p.dir, name), 0))
			}
			queue, ended := &jobs.Queue{}, make(chan jobs.Status, 1)
			work := NewPack(PackSpec{Host: host, Dir: p.dir, Name: "out", Paths: []string{p.dir + "/in"}, Format: f, Programs: &Programs{}, Journal: p.journal,
				Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }})
			queue.Add(jobs.Spec{Title: func() string { return "" }, Run: work.Run, Ended: func(s jobs.Status) { ended <- s }})
			s := <-ended
			if !errors.Is(s.Err, ErrIncomplete) || len(s.Failures) != 2 || s.Failures[0].Path != p.dir+"/in/b" || s.Failures[1].Path != p.dir+"/in/d" {
				t.Errorf("%q %s: %+v", host, f, s)
			}
			p.only("in")
			if _, ok := p.journal.Last(); ok {
				t.Error("there is something to undo")
			}
		}
	}
}

func TestNameTaken(t *testing.T) {
	for _, host := range []string{"", "web"} {
		need(t, TarGz)
		p := newPlace(t)
		p.write(map[string]string{"a": "1", "out": "theirs"})
		_, err := p.pack(t.Context(), host, "out", TarGz, "a")
		if !errors.Is(err, fsys.ErrExist) || len(p.calls) > 0 {
			t.Errorf("%q: error %v after %q", host, err, p.calls)
		}
		// Another program takes the name while the host packs.
		p.before = func(fsys.Command) { p.write(map[string]string{"late": "theirs"}) }
		if _, err := p.pack(t.Context(), "web", "late", TarGz, "a"); !errors.Is(err, fsys.ErrExist) {
			t.Errorf("error %v", err)
		}
		p.only("a", "out", "late")
		if data, _ := os.ReadFile(p.dir + "/late"); string(data) != "theirs" {
			t.Errorf("the name holds %q", data)
		}
	}
}

func TestStopped(t *testing.T) {
	for _, f := range Formats {
		need(t, f)
		p := newPlace(t)
		p.write(map[string]string{"a": strings.Repeat("0123456789", 3_000_000), "b": "2"})
		ctx, stop := context.WithCancel(t.Context())
		p.before = func(cmd fsys.Command) {
			if cmd.Args[0] == "env" {
				stop()
			}
		}
		if _, err := p.pack(ctx, "web", "out", f, "a", "b"); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error %v", f, err)
		}
		p.only("a", "b")

		files := memfs.New()
		must(t, files.Create(t.Context(), "/home/user/a", 0o644, strings.NewReader(strings.Repeat("x", 5<<20))))
		ctx, stop = context.WithCancel(t.Context())
		files.Before = func(_ context.Context, op fsys.Op, _ string) error {
			if op == fsys.OpRead {
				stop()
			}
			return nil
		}
		work := NewPack(PackSpec{Dir: "/home/user", Name: "out", Paths: []string{"/home/user/a"}, Format: f, Journal: p.journal,
			Connect: func(context.Context, string) (fsys.FS, error) { return files, nil }})
		if err := work.Run(ctx, &jobs.Progress{}); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error %v", f, err)
		}
		if found, err := fsys.Entries(t.Context(), files, "/home/user"); err != nil || len(found) != 1 {
			t.Errorf("%s: the folder holds %v, %v", f, found, err)
		}
	}
}

// TestLeftovers has a program that leaves a file of its own when it fails.
func TestLeftovers(t *testing.T) {
	files := memfs.New()
	must(t, files.Create(t.Context(), "/home/user/a", 0o644, strings.NewReader("1")))
	files.Command = func(ctx context.Context, cmd fsys.Command) (int, error) {
		if cmd.Args[0] == "sh" {
			_, err := io.WriteString(cmd.Stdout, "zip\n")
			return 0, err
		}
		beside := filepath.Dir(cmd.Args[len(cmd.Args)-1]) + "/ziABCDEF"
		return 15, files.Create(ctx, beside, 0o600, strings.NewReader("half"))
	}
	work := NewPack(PackSpec{Host: "web", Dir: "/home/user", Name: "out", Paths: []string{"/home/user/a"}, Format: Zip, Programs: &Programs{},
		Journal: &fileops.Journal{}, Connect: func(context.Context, string) (fsys.FS, error) { return files, nil }})
	must(t, work.Run(t.Context(), &jobs.Progress{}))
	if found, err := fsys.Entries(t.Context(), files, "/home/user"); err != nil || len(found) != 2 || found["out"].Size == 0 {
		t.Errorf("the folder holds %v, %v", found, err)
	}
}

// TestFullAndLost end a packing without a second way that would fail just the same.
func TestFullAndLost(t *testing.T) {
	for name, want := range map[string]error{"tar: x: Wrote only 2 of 10 bytes: No space left on device": fsys.ErrNoSpace, "": fsys.ErrDisconnected} {
		files := memfs.New()
		must(t, files.Create(t.Context(), "/home/user/a", 0o644, strings.NewReader("1")))
		files.Command = func(_ context.Context, cmd fsys.Command) (int, error) {
			switch {
			case cmd.Args[0] == "sh":
				_, err := io.WriteString(cmd.Stdout, "tar\ngzip\ntar (GNU tar) 1.35\n")
				return 0, err
			case name == "":
				return 0, &fsys.Error{Op: fsys.OpRun, Kind: fsys.ErrDisconnected}
			}
			_, err := io.WriteString(cmd.Stderr, name)
			return 2, err
		}
		work := NewPack(PackSpec{Host: "web", Dir: "/home/user", Name: "out", Paths: []string{"/home/user/a"}, Format: TarGz, Programs: &Programs{},
			Journal: &fileops.Journal{}, Connect: func(context.Context, string) (fsys.FS, error) { return files, nil }})
		if err := work.Run(t.Context(), &jobs.Progress{}); !errors.Is(err, want) {
			t.Errorf("error %v, want %v", err, want)
		}
	}
}

// TestProgramsPerConnection asks a host once for each connection.
func TestProgramsPerConnection(t *testing.T) {
	files, asked, session := memfs.New(), 0, 1
	files.Command = func(_ context.Context, cmd fsys.Command) (int, error) {
		asked++
		_, err := io.WriteString(cmd.Stdout, "tar\nzip\nbsdtar 3.5.3 - libarchive 3.5.3\n")
		return 0, err
	}
	p := &Programs{Session: func(string) any { return session }}
	for i, want := range []int{1, 1, 2} {
		if i == 2 {
			session++
		}
		tools, err := p.of(t.Context(), "web", files)
		if err != nil || asked != want || !tools.bsd || tools.gnu || !tools.has("zip") || tools.has("zstd") {
			t.Errorf("asked %d times, want %d: %+v, %v", asked, want, tools, err)
		}
	}
}

// TestChangedWhileReading fails for a file that got shorter, and takes one that grew as it was.
func TestChangedWhileReading(t *testing.T) {
	for grow, want := range map[bool]error{true: nil, false: ErrIncomplete} {
		files, changed := memfs.New(), false
		at := "/home/user/a"
		must(t, files.Create(t.Context(), at, 0o644, strings.NewReader(strings.Repeat("x", 3<<20))))
		files.Before = func(ctx context.Context, op fsys.Op, _ string) error {
			if op != fsys.OpRead || changed {
				return nil
			}
			changed = true
			size := 1 << 20
			if grow {
				size = 4 << 20
			}
			info, err := files.Stat(ctx, at)
			if err == nil {
				_, err = files.Replace(ctx, at, strings.NewReader(strings.Repeat("x", size)), info.Version())
			}
			return err
		}
		work := NewPack(PackSpec{Dir: "/home/user", Name: "out", Paths: []string{at}, Format: Zip, Journal: &fileops.Journal{},
			Connect: func(context.Context, string) (fsys.FS, error) { return files, nil }})
		if err := work.Run(t.Context(), &jobs.Progress{}); !errors.Is(err, want) {
			t.Errorf("grow %v: error %v", grow, err)
		}
		if grow {
			if got := holds(t, files, "/home/user/out")["/a"]; len(got) < 3<<20 || len(got) > 3<<20+100 {
				t.Errorf("the archive holds %d bytes", len(got))
			}
		}
	}
}

func TestProgress(t *testing.T) {
	need(t, TarGz)
	for _, host := range []string{"", "web"} {
		p := newPlace(t)
		p.write(map[string]string{"in/a": "12345", "in/b/c": "123"})
		queue, ended := &jobs.Queue{}, make(chan jobs.Status, 1)
		work := NewPack(PackSpec{Host: host, Dir: p.dir, Name: "out", Paths: []string{p.dir + "/in"}, Format: TarGz, Programs: &Programs{}, Journal: p.journal,
			Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }})
		queue.Add(jobs.Spec{Title: func() string { return "" }, Run: work.Run, Ended: func(s jobs.Status) { ended <- s }})
		if s := <-ended; s.Files != 2 || s.TotalFiles != 2 || s.Bytes != 8 || s.TotalBytes != 8 || s.Share() != 1 {
			t.Errorf("%q: %+v", host, s)
		}
	}
}

// TestNames counts from the deepest folder that holds all entries.
func TestNames(t *testing.T) {
	for want, paths := range map[string][]string{"/a/b": {"/a/b/c", "/a/b/d"}, "/a": {"/a/b/c", "/a/d"}, "/": {"/a/b", "/c"}, "/x": {"/x/y", "/x/y/z"}} {
		if got := NewPack(PackSpec{Paths: paths}).base; got != want {
			t.Errorf("%q count from %s, want %s", paths, got, want)
		}
	}
}
