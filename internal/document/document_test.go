package document_test

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

const name = "/home/user/notes"

var when = time.Date(2026, 5, 17, 9, 30, 0, 0, time.UTC)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// put writes content past everything under test, at a time in whole seconds.
func put(t *testing.T, f *memfs.FS, content string) {
	t.Helper()
	if _, err := f.Lstat(t.Context(), name); err == nil {
		must(t, f.Remove(t.Context(), name))
	}
	must(t, f.Create(t.Context(), name, 0o644, strings.NewReader(content)))
	must(t, f.SetModTime(t.Context(), name, when))
}

func content(t *testing.T, f *memfs.FS, at string) string {
	t.Helper()
	before := f.Before
	f.Before = nil
	defer func() { f.Before = before }()
	h, err := f.Open(t.Context(), at)
	must(t, err)
	info, err := h.Stat(t.Context())
	must(t, err)
	data, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(t.Context(), h), 0, info.Size))
	must(t, err)
	return string(data)
}

func open(t *testing.T, f fsys.FS) *document.Document {
	t.Helper()
	d, err := document.Open(t.Context(), f, name)
	must(t, err)
	return d
}

func conflict(t *testing.T, err error) *document.Conflict {
	t.Helper()
	var c *document.Conflict
	if !errors.As(err, &c) {
		t.Fatalf("error %v, want a conflict", err)
	}
	return c
}

// TestEveryByteStays saves each content as it is, and once with a change that is taken back.
func TestEveryByteStays(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	for _, raw := range []string{"", "\n", "a", "a\n", "a\r\nb\r\n", "a\r\nb\nc\r", "a\n\n\n", bom, bom + "a\r\n", bom + bom + "x", "\ttab  \nümlaut €\x01"} {
		f := memfs.New()
		put(t, f, raw)
		d := open(t, f)
		if strings.TrimPrefix(raw, bom) != d.Text || d.BOM != strings.HasPrefix(raw, bom) {
			t.Errorf("%q opens as %q, %v", raw, d.Text, d.BOM)
		}
		d, err := d.Save(t.Context(), d.Text)
		must(t, err)
		if got := content(t, f, name); got != raw {
			t.Errorf("%q is now %q", raw, got)
		}
		was := d.Text
		d, err = d.Save(t.Context(), "changed "+was)
		must(t, err)
		if got, want := content(t, f, name), strings.Repeat(bom, len(raw[:len(raw)-len(was)])/len(bom))+"changed "+was; got != want {
			t.Errorf("%q changed is %q", raw, got)
		}
		_, err = d.Save(t.Context(), was)
		must(t, err)
		if got := content(t, f, name); got != raw {
			t.Errorf("%q came back as %q", raw, got)
		}
	}
}

func TestWhatIsNoTextIsRefused(t *testing.T) {
	for raw, want := range map[string]error{
		"a\x00b": document.ErrBinary, strings.Repeat("text ", 30000) + "\x00": document.ErrBinary, "\x80\x81\x82\x83": document.ErrBinary,
		"a long line with one letter gr\xfc\xdf of Latin-1": document.ErrEncoding, "\xff\xfea\x00": document.ErrEncoding,
		strings.Repeat("x", document.MaxBytes): nil, strings.Repeat("x", document.MaxBytes+1): document.ErrTooLarge,
		"\xef\xbb\xbf" + strings.Repeat("x", document.MaxBytes): nil,
	} {
		f := memfs.New()
		put(t, f, raw)
		if _, err := document.Open(t.Context(), f, name); !errors.Is(err, want) {
			t.Errorf("%.20q: %v, want %v", raw, err, want)
		}
	}
	if _, err := document.Open(t.Context(), memfs.New(), memfs.HomeDir); !errors.Is(err, document.ErrSpecial) {
		t.Errorf("a folder: %v", err)
	}
}

// pipeFS fails the test once something opens its only entry.
type pipeFS struct {
	fsys.FS
	t *testing.T
}

func (p pipeFS) Stat(context.Context, string) (fsys.Info, error) {
	return fsys.Info{Name: "pipe", Mode: fs.ModeNamedPipe | 0o644}, nil
}
func (p pipeFS) Open(context.Context, string) (fsys.File, error) {
	p.t.Error("the pipe was opened")
	return nil, fsys.ErrUnsupported
}

func TestDevicesStayClosed(t *testing.T) {
	f := memfs.New()
	if _, err := document.Open(t.Context(), pipeFS{f, t}, name); !errors.Is(err, document.ErrSpecial) {
		t.Error(err)
	}
	put(t, f, "old")
	d := open(t, f)
	d.Files = pipeFS{f, t}
	_, err := d.Save(t.Context(), "new")
	if c := conflict(t, err); !errors.Is(c, document.ErrSpecial) {
		t.Error(c)
	}
}

func TestChangedBeforeTheSave(t *testing.T) {
	f := memfs.New()
	put(t, f, "old\nrest\n")
	d := open(t, f)
	put(t, f, "new\nrest\n") // the same size in the same second
	_, err := d.Save(t.Context(), "mine\nrest\n")
	c := conflict(t, err)
	if content(t, f, name) != "new\nrest\n" {
		t.Error("the file was overwritten")
	}
	found, err := d.Found(c)
	if err != nil || found.Text != "new\nrest\n" {
		t.Errorf("found %+v, %v", found, err)
	}
	// A yes counts only for what was seen.
	put(t, f, "more\nrest\n")
	_, err = d.Over(c).Save(t.Context(), "mine\nrest\n")
	c = conflict(t, err)
	done, err := d.Over(c).Save(t.Context(), "mine\nrest\n")
	if err != nil || content(t, f, name) != "mine\nrest\n" || done.Text != "mine\nrest\n" {
		t.Errorf("%+v, %v", done, err)
	}
	_, err = done.Save(t.Context(), "again")
	must(t, err)
}

func TestOnlyAnotherTimeIsNoConflict(t *testing.T) {
	f := memfs.New()
	put(t, f, "old")
	d := open(t, f)
	must(t, f.SetModTime(t.Context(), name, when.Add(time.Hour)))
	_, err := d.Save(t.Context(), "mine")
	must(t, err)
}

// TestChangedWhileSaving changes the file between the look at it and the write.
func TestChangedWhileSaving(t *testing.T) {
	for _, other := range []string{"theirs", "old"} {
		f := memfs.New()
		put(t, f, "old")
		d := open(t, f)
		done := false
		f.Before = func(_ context.Context, op fsys.Op, _ string) error {
			if op == fsys.OpReplace && !done {
				done = true
				put(t, f, other)
				return f.SetModTime(t.Context(), name, when.Add(time.Hour))
			}
			return nil
		}
		_, err := d.Save(t.Context(), "mine")
		if other == "old" {
			must(t, err)
			continue
		}
		conflict(t, err)
		if got := content(t, f, name); got != other {
			t.Errorf("the file holds %q", got)
		}
	}
}

func TestLostConnection(t *testing.T) {
	big := strings.Repeat("new text ", 30_000)
	f := memfs.New()
	put(t, f, strings.Repeat("old ", 60_000))
	d := open(t, f)
	writes := 0
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpReplace {
			if writes++; writes > 3 {
				return fsys.ErrDisconnected
			}
		}
		return nil
	}
	_, err := d.Save(t.Context(), big)
	if !errors.Is(err, fsys.ErrDisconnected) || !errors.Is(err, fsys.ErrIncomplete) {
		t.Fatal(err)
	}
	f.Before = nil
	// Half a file is not what was read, so the person decides.
	_, err = d.Save(t.Context(), big)
	_, err = d.Over(conflict(t, err)).Save(t.Context(), big)
	must(t, err)
	if content(t, f, name) != big {
		t.Error("the file holds something else")
	}
}

// lateFS loses the connection when everything is written.
type lateFS struct{ fsys.FS }

func (l lateFS) Replace(ctx context.Context, name string, c fsys.Content, v fsys.Version) (fsys.Info, error) {
	if _, err := l.FS.Replace(ctx, name, c, v); err != nil {
		return fsys.Info{}, err
	}
	return fsys.Info{}, &fsys.Error{Op: fsys.OpReplace, Path: name, Kind: fsys.ErrDisconnected}
}

func TestWriteThatArrivedCounts(t *testing.T) {
	f := memfs.New()
	put(t, f, "old")
	d := open(t, lateFS{f})
	if _, err := d.Save(t.Context(), "mine"); !errors.Is(err, fsys.ErrDisconnected) {
		t.Fatal(err)
	}
	if _, err := d.Save(t.Context(), "mine"); err != nil {
		t.Error(err)
	}
}

func TestGone(t *testing.T) {
	f := memfs.New()
	put(t, f, "old")
	must(t, f.Chmod(t.Context(), name, 0o600))
	d := open(t, f)
	must(t, f.Remove(t.Context(), name))
	_, err := d.Save(t.Context(), "mine")
	c := conflict(t, err)
	if _, lerr := f.Lstat(t.Context(), name); !errors.Is(c, fsys.ErrNotExist) || !errors.Is(lerr, fsys.ErrNotExist) {
		t.Fatalf("%v, %v", err, lerr)
	}
	_, err = d.Over(c).Save(t.Context(), "mine")
	must(t, err)
	if info, err := f.Stat(t.Context(), name); err != nil || info.Mode != 0o600 {
		t.Errorf("%v, %v", info.Mode, err)
	}
}

func TestNewFile(t *testing.T) {
	f := memfs.New()
	d := open(t, f)
	if d.Exists || d.Text != "" {
		t.Fatalf("%+v", d)
	}
	put(t, f, "theirs")
	_, err := d.Save(t.Context(), "mine")
	conflict(t, err)
	must(t, f.Remove(t.Context(), name))
	// The name is taken after the look at it.
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpCreate {
			f.Before = nil
			put(t, f, "theirs")
		}
		return nil
	}
	_, err = d.Save(t.Context(), "mine")
	conflict(t, err)
	must(t, f.Remove(t.Context(), name))
	if d, err = d.Save(t.Context(), ""); err != nil || !d.Exists {
		t.Fatal(err)
	}
	_, err = d.Save(t.Context(), "mine")
	must(t, err)

	must(t, f.Remove(t.Context(), name))
	must(t, f.Symlink(t.Context(), "/nowhere", name))
	if _, err := document.Open(t.Context(), f, name); !errors.Is(err, fsys.ErrNotExist) {
		t.Errorf("a link that leads nowhere opens with %v", err)
	}
}

func TestLinksAndAnotherName(t *testing.T) {
	const real = "/home/user/real"
	f := memfs.New()
	must(t, f.Create(t.Context(), real, 0o600, strings.NewReader("old")))
	must(t, f.Symlink(t.Context(), "real", name))
	d := open(t, f)
	inode, _ := f.Inode(real)
	_, err := d.Save(t.Context(), "mine")
	must(t, err)
	link, err := f.ReadLink(t.Context(), name)
	if now, _ := f.Inode(real); err != nil || link != "real" || now != inode || content(t, f, real) != "mine" {
		t.Errorf("the link leads to %q, %v", link, err)
	}

	const other = "/home/user/other"
	copied, err := d.At(other).Save(t.Context(), "copy")
	must(t, err)
	if info, err := f.Stat(t.Context(), other); err != nil || info.Mode != 0o600 || copied.Path != other || content(t, f, other) != "copy" {
		t.Errorf("%+v, %v", info, err)
	}
	_, err = d.At(other).Save(t.Context(), "another copy")
	conflict(t, err)
}

func TestDenied(t *testing.T) {
	f := memfs.New()
	put(t, f, "old")
	must(t, f.Chmod(t.Context(), name, 0o400))
	if _, err := open(t, f).Save(t.Context(), "mine"); !errors.Is(err, fsys.ErrPermission) {
		t.Error(err)
	}
	must(t, f.Chmod(t.Context(), name, 0))
	if _, err := document.Open(t.Context(), f, name); !errors.Is(err, fsys.ErrPermission) {
		t.Error(err)
	}
}

// TestClosingLeavesNoHalfFile ends the context before the first byte and after it.
func TestClosingLeavesNoHalfFile(t *testing.T) {
	old, big := strings.Repeat("old ", 60_000), strings.Repeat("new text ", 30_000)
	for step, want := range map[int]string{1: old, 3: big} {
		f := memfs.New()
		put(t, f, old)
		d := open(t, f)
		ctx, stop := context.WithCancel(t.Context())
		steps := 0
		f.Before = func(_ context.Context, op fsys.Op, _ string) error {
			if op == fsys.OpReplace {
				if steps++; steps == step {
					stop()
				}
			}
			return nil
		}
		_, err := d.Save(ctx, big)
		if (err != nil) != (want == old) || content(t, f, name) != want {
			t.Errorf("step %d ends with %v", step, err)
		}
	}
}

// TestTextOfEarlierStart saves a text whose file was read by another program.
func TestTextOfEarlierStart(t *testing.T) {
	f := memfs.New()
	put(t, f, "old\n")
	origin := open(t, f).Origin()
	if d, err := open(t, f).From(origin).Save(t.Context(), "mine\n"); err != nil || d.Text != "mine\n" {
		t.Errorf("over the same file: %v", err)
	}

	// The file holds something else now. That stays so however often the text changes hands.
	d := open(t, f).From(origin)
	d = open(t, f).From(d.Origin())
	_, err := d.Save(t.Context(), "more\n")
	c := conflict(t, err)
	if got := content(t, f, name); got != "mine\n" {
		t.Errorf("the file holds %q", got)
	}
	if d, err = d.Over(c).Save(t.Context(), "more\n"); err != nil || d.Origin() != open(t, f).Origin() {
		t.Errorf("after the answer: %v", err)
	}

	// A file that is gone does not come back without a question, and one that nobody can read is never replaced.
	must(t, f.Remove(t.Context(), name))
	_, err = open(t, f).From(origin).Save(t.Context(), "x")
	if c := conflict(t, err); !errors.Is(c, fsys.ErrNotExist) {
		t.Errorf("gone: %v", c)
	}
	put(t, f, "\x00")
	_, err = document.Unread(f, name).Save(t.Context(), "x")
	conflict(t, err)
	_, err = document.Unread(f, name).At(name+"2").Save(t.Context(), "x")
	must(t, err)
}
