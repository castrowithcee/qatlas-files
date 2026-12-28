package archives

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// TestThereAndBack packs with qfiles itself and unpacks the same way, on every system.
func TestThereAndBack(t *testing.T) {
	for _, f := range Formats {
		p := newPlace(t)
		p.write(map[string]string{"in/é.txt": "1", "in/sub/deep/file": "deep", "in/empty/": "", "in/large": strings.Repeat("0123456789", 300_000)})
		must(t, p.Symlink(t.Context(), "sub/deep/file", p.at("in/link")))
		name := "out." + string(f)
		_, err := p.pack(t.Context(), "", name, f, "in/é.txt", "in/sub", "in/empty", "in/large", "in/link")
		must(t, err)
		made, s := p.unpack("", name)
		if len(made) != 1 || s.State != jobs.Done {
			t.Fatalf("%s: %q, %+v", f, made, s)
		}
		if got, want := holds(t, p.FS, made[0]), holds(t, p.FS, p.at("in")); !maps.Equal(got, want) {
			t.Errorf("%s: %.2000q, want %.2000q", f, got, want)
		}
		p.only("in", name, "out")
	}
}

// TestUnpackForWindows leaves out what Windows does not take, and unpacks the rest.
func TestUnpackForWindows(t *testing.T) {
	p := newPlace(t)
	if !p.Can(fsys.WindowsNames) {
		t.Skip("this is no Windows")
	}
	p.put("a.tar", archiveOf(t, Tar, member{name: "good", content: "good", mode: 0o644}, member{name: "aux.c", content: "x", mode: 0o644},
		member{name: "what?/in", content: "x", mode: 0o644}, member{name: "far", link: "/etc/hosts"}))
	made, s := p.unpack("", "a.tar")
	if len(made) != 1 || s.State != jobs.Failed || s.Err != nil || len(s.Failures) < 3 {
		t.Fatalf("%q, %+v", made, s)
	}
	for _, f := range s.Failures {
		if !errors.Is(f.Err, fsys.ErrInvalid) {
			t.Errorf("%s: %v", f.Path, f.Err)
		}
	}
	if got := holds(t, p.FS, made[0]); len(got) != 1 || !strings.HasSuffix(got["/good"], "good") {
		t.Errorf("the folder holds %q", got)
	}
}

// TestUnpackLinkFails ends the unpacking with the error of the file access where a link cannot be made.
func TestUnpackLinkFails(t *testing.T) {
	files := memfs.New()
	must(t, files.Create(t.Context(), "/home/user/a.tar", 0o644, bytes.NewReader(archiveOf(t, Tar, member{name: "l", link: "x"}))))
	files.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpSymlink {
			return &fsys.Error{Op: op, Path: name, Kind: fsys.ErrUnsupported, Err: errors.ErrUnsupported}
		}
		return nil
	}
	progress := &jobs.Progress{}
	work := NewUnpack(UnpackSpec{Paths: []string{"/home/user/a.tar"}, Journal: &fileops.Journal{},
		Connect: func(context.Context, string) (fsys.FS, error) { return files, nil }})
	must(t, work.Run(t.Context(), progress))
	if len(work.Made()) != 0 || !progress.Failed() {
		t.Errorf("made %q, failed %v", work.Made(), progress.Failed())
	}
}
