package archives

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

var kinds = []Format{Zip, Tar, TarGz, TarZst}

// member is what a test puts into an archive. A name with "/" at its end is a folder.
type member struct {
	name, content, link, hard string
	mode                      int64
	kind                      byte
}

var longAgo = time.Date(2025, 3, 4, 5, 6, 8, 0, time.UTC)

func archiveOf(t *testing.T, f Format, members ...member) []byte {
	t.Helper()
	var out bytes.Buffer
	if f == Zip {
		w := zip.NewWriter(&out)
		for _, m := range members {
			h := &zip.FileHeader{Name: m.name, Method: zip.Deflate, Modified: longAgo}
			h.SetMode(fs.FileMode(m.mode & 0o777))
			switch {
			case m.link != "":
				h.SetMode(fs.ModeSymlink | 0o777)
				m.content = m.link
			case strings.HasSuffix(m.name, "/"):
				h.SetMode(fs.ModeDir | fs.FileMode(m.mode&0o777))
			case m.mode&0o4000 != 0:
				h.SetMode(h.Mode() | fs.ModeSetuid)
			}
			to, err := w.CreateHeader(h)
			must(t, err)
			_, err = io.WriteString(to, m.content)
			must(t, err)
		}
		must(t, w.Close())
		return out.Bytes()
	}
	w := tar.NewWriter(&out)
	for _, m := range members {
		h := &tar.Header{Name: m.name, Typeflag: tar.TypeReg, Mode: m.mode, Size: int64(len(m.content)), ModTime: longAgo, Uid: 7, Gid: 8, Uname: "ann", Gname: "staff"}
		switch {
		case m.kind != 0:
			h.Typeflag = m.kind
		case m.link != "":
			h.Typeflag, h.Linkname, h.Mode = tar.TypeSymlink, m.link, 0o777
		case m.hard != "":
			h.Typeflag, h.Linkname = tar.TypeLink, m.hard
		case strings.HasSuffix(m.name, "/"):
			h.Typeflag = tar.TypeDir
		}
		must(t, w.WriteHeader(h))
		_, err := io.WriteString(w, m.content)
		must(t, err)
	}
	must(t, w.Close())
	switch f {
	case TarGz:
		var packed bytes.Buffer
		w := gzip.NewWriter(&packed)
		_, err := w.Write(out.Bytes())
		must(t, err)
		must(t, w.Close())
		return packed.Bytes()
	case TarZst:
		w, err := zstd.NewWriter(nil)
		must(t, err)
		return w.EncodeAll(out.Bytes(), nil)
	}
	return out.Bytes()
}

func needUnpacker(t *testing.T, f Format) {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	for _, name := range map[Format][]string{Zip: {"unzip"}, Tar: {"tar"}, TarGz: {"tar", "gzip"}, TarZst: {"tar", "zstd"}}[f] {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(err)
		}
	}
}

// unpack unpacks names, on this device where host is empty, and returns the new folders and how the job ended.
func (p *place) unpack(host string, names ...string) ([]string, jobs.Status) {
	p.Helper()
	spec := UnpackSpec{Host: host, Programs: &Programs{}, Journal: p.journal, Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }}
	for _, name := range names {
		spec.Paths = append(spec.Paths, p.at(name))
	}
	work, ended := NewUnpack(spec), make(chan jobs.Status, 1)
	(&jobs.Queue{}).Add(jobs.Spec{Title: func() string { return "" }, Run: work.Run, Ended: func(s jobs.Status) { ended <- s }})
	s := <-ended
	return work.Made(), s
}

func (p *place) put(name string, data []byte) {
	p.Helper()
	must(p, os.WriteFile(p.native(name), data, 0o600))
}

// unpacked reports whether a program unpacked.
func (p *place) unpacked() bool {
	return slices.ContainsFunc(p.calls, func(call string) bool {
		return strings.Contains(call, "unzip -n") || strings.Contains(call, "--extract")
	})
}

// accent is a letter that the program for f leaves as it is.
func accent(f Format) string {
	if runtime.GOOS == "darwin" && f != Zip {
		return "e"
	}
	return "é"
}

// TestUnpackBothWays unpacks the same archives with the programs and with qfiles.
func TestUnpackBothWays(t *testing.T) {
	for _, f := range kinds {
		t.Run(string(f), func(t *testing.T) {
			needUnpacker(t, f)
			p := newPlace(t)
			name := "some [a-z]: things." + string(f)
			members := []member{{name: "a b/", mode: 0o750}, {name: "a b/" + accent(f) + ".txt", content: "one", mode: 0o640}, {name: "run.sh", content: "#!", mode: 0o4755},
				{name: "-x", content: "option", mode: 0o600}, {name: "closed/", mode: 0o555}, {name: "closed/in", content: "x", mode: 0o400},
				{name: "implied/deep/file", content: "deep", mode: 0o644}, {name: "link", link: "../run.sh"}, {name: "far", link: "/nowhere/at/all"},
				{name: "nothing", mode: 0o644}, {name: "large", content: strings.Repeat("0123456789", 300_000), mode: 0o644}, {name: " lead ", content: "space", mode: 0o644}}
			if f != Zip {
				members = append(members, member{name: "a\nb\\n", content: "odd", mode: 0o644}, member{name: "again", hard: "run.sh", mode: 0o4755})
			}
			p.put(name, archiveOf(t, f, members...))
			t.Cleanup(func() { _ = exec.Command("chmod", "-R", "u+w", p.dir).Run() })
			own, s := p.unpack("", name)
			if len(own) != 1 || s.State != jobs.Done || len(p.calls) > 0 {
				t.Fatalf("on this device: %q, %+v after %q", own, s, p.calls)
			}
			host, s := p.unpack("web", name)
			if len(host) != 1 || s.State != jobs.Done || s.Share() != 1 {
				t.Fatalf("on the host: %q, %+v", host, s)
			}
			if !p.unpacked() {
				t.Errorf("the host did not unpack itself: %q", p.calls)
			}
			base := strings.TrimSuffix(name, "."+string(f))
			p.only(name, base, base+" (2)")
			want, got := holds(t, p.FS, own[0]), holds(t, p.FS, host[0])
			for _, dir := range []string{"/implied", "/implied/deep"} { // these have the time of now
				want[dir], got[dir] = want[dir][:10], got[dir][:10]
			}
			if !maps.Equal(got, want) {
				t.Errorf("the host unpacked\n%.2000q, qfiles\n%.2000q", fmt.Sprint(got), fmt.Sprint(want))
			}
			p.checkUnpacked(f, want)
			if f == Zip {
				return
			}
			p.put("closed."+string(f), archiveOf(t, f, member{name: "a", content: "1"}, member{name: "b", hard: "a"}))
			if made, s := p.unpack("", "closed."+string(f)); len(made) != 1 || s.State != jobs.Done {
				t.Errorf("a file nobody may read: %+v", s)
			}
		})
	}
}

func (p *place) checkUnpacked(f Format, want map[string]string) {
	p.Helper()
	if want["/run.sh"] != fmt.Sprintf("-rwxr-xr-x %d #!", longAgo.Unix()) || want["/link"] != "-> ../run.sh" || f != Zip && !strings.HasSuffix(want["/a\nb\\n"], "odd") {
		p.Errorf("qfiles unpacked %.2000q", fmt.Sprint(want))
	}
}

// TestUnpackPacked takes what the programs and qfiles pack.
func TestUnpackPacked(t *testing.T) {
	for _, f := range Formats {
		needUnpacker(t, f)
		need(t, f)
		p := newPlace(t)
		e := accent(f)
		p.write(map[string]string{"in/" + e: "1", "in/b/c": "2", "in/b/empty/": ""})
		for _, packer := range []string{"", "web"} {
			name := "x" + packer + "." + string(f)
			_, err := p.pack(t.Context(), packer, name, f, "in/"+e, "in/b")
			must(t, err)
			for _, host := range []string{"", "web"} {
				p.calls = nil
				made, s := p.unpack(host, name)
				if len(made) != 1 || s.State != jobs.Done || p.unpacked() != (host != "") {
					t.Fatalf("%s: %q, %+v after %q", name, made, s, p.calls)
				}
				if got := holds(t, p.FS, made[0]); !maps.Equal(got, holds(t, p.FS, p.dir+"/in")) {
					t.Errorf("%s: %q", name, got)
				}
			}
		}
	}
}

// TestNothingOutside has archives whose entries want to go somewhere else.
func TestNothingOutside(t *testing.T) {
	for _, f := range kinds {
		for _, host := range []string{"", "web"} {
			needUnpacker(t, f)
			outside := newPlace(t)
			outside.put("theirs", []byte("theirs"))
			bad := [][]member{
				{{name: "../up", content: "x", mode: 0o644}}, {{name: "a/../../up", content: "x", mode: 0o644}},
				{{name: outside.dir + "/absolute", content: "x", mode: 0o644}},
				{{name: "l", link: outside.dir}, {name: "l/through", content: "x", mode: 0o644}},
				{{name: "l", link: ".."}, {name: "l/through", content: "x", mode: 0o644}},
			}
			if f != Zip {
				bad = append(bad, []member{{name: "h", hard: outside.dir + "/theirs", mode: 0o644}}, []member{{name: "h", hard: "../x.tar", mode: 0o644}},
					[]member{{name: "pipe", kind: tar.TypeFifo, mode: 0o644}}, []member{{name: "device", kind: tar.TypeChar, mode: 0o644}})
			}
			for i, members := range bad {
				t.Run(fmt.Sprintf("%s %s %d", f, host, i), func(t *testing.T) {
					newPlace(t).leavesOut(host, archiveOf(t, f, append(members, member{name: "good", content: "good", mode: 0o644})...))
				})
			}
			outside.only("theirs")
		}
	}
}

// leavesOut unpacks an archive with one entry that must not be there, and the file good.
func (p *place) leavesOut(host string, packed []byte) {
	p.Helper()
	p.put("x.zip", packed)
	made, s := p.unpack(host, "x.zip")
	if len(made) != 1 || s.State != jobs.Failed || s.Err != nil || len(s.Failures) != 1 {
		p.Fatalf("%q, %+v", made, s)
	}
	if err := s.Failures[0].Err; !errors.Is(err, archive.ErrUnsafe) && !errors.Is(err, fileops.ErrSpecial) {
		p.Errorf("error %v", err)
	}
	got := holds(p.T, p.FS, made[0])
	if !strings.HasSuffix(got["/good"], "good") || len(got) > 3 || strings.HasPrefix(got["/l"], "->") && len(got) > 2 {
		p.Errorf("the folder holds %q", got)
	}
	p.only("x.zip", "x")
	if p.unpacked() {
		p.Errorf("a program unpacked after %q", p.calls)
	}
}

// TestUnpackItself leaves what a program may see in another way to qfiles.
func TestUnpackItself(t *testing.T) {
	file := func(name, content string) member { return member{name: name, content: content, mode: 0o644} }
	for _, f := range kinds {
		needUnpacker(t, f)
		for about, members := range map[string][]member{
			"twice":             {file("a", "old"), file("a", "new")},
			"twice, cleaned":    {file("a", "old"), file("./a", "new")},
			"a file and folder": {file("a", "x"), file("a/b", "new")},
		} {
			p := newPlace(t)
			p.put("x", archiveOf(t, f, members...))
			made, _ := p.unpack("web", "x")
			if len(made) != 1 || p.unpacked() {
				t.Fatalf("%s %s: %q after %q", f, about, made, p.calls)
			}
			if got := fmt.Sprint(holds(t, p.FS, made[0])); !strings.Contains(got, "new") || strings.Contains(got, "old") {
				t.Errorf("%s %s: %q", f, about, got)
			}
		}
		p := newPlace(t)
		p.put("x."+string(f), archiveOf(t, f, file("A", "1"), file("a", "2")))
		if made, s := p.unpack("web", "x."+string(f)); s.State == jobs.Done && len(holds(t, p.FS, made[0])) != 2 {
			t.Errorf("%s: one of two names is gone", f)
		}
	}
}

func TestUnpackWithoutPrograms(t *testing.T) {
	for f, lack := range map[Format]string{Zip: "unzip", TarGz: "gzip", TarZst: "zstd", Tar: "tar"} {
		p := newPlace(t)
		p.lacks = []string{lack}
		p.put("a", archiveOf(t, f, member{name: "x", content: "1", mode: 0o644}))
		made, s := p.unpack("web", "a")
		if len(made) != 1 || path.Base(made[0]) != "a unpacked" || p.unpacked() || s.State != jobs.Done || len(holds(t, p.FS, made[0])) != 1 {
			t.Errorf("%s: %q, %+v after %q", f, made, s, p.calls)
		}
	}
}

// TestUnpackBroken names what is wrong with an archive, leaves nothing of it, and goes on with the next one.
func TestUnpackBroken(t *testing.T) {
	for _, f := range kinds {
		needUnpacker(t, f)
		for _, host := range []string{"", "web"} {
			p := newPlace(t)
			whole := archiveOf(t, f, member{name: "a/b", content: strings.Repeat("0123456789abcdef", 1<<12), mode: 0o644}, member{name: "c", content: "1", mode: 0o644})
			cut := whole[:len(whole)/2]
			p.put("good."+string(f), whole)
			p.put("cut."+string(f), cut)
			p.put("text."+string(f), []byte("no archive at all"))
			made, s := p.unpack(host, "cut."+string(f), "text."+string(f), "good."+string(f))
			if len(made) != 1 || s.State != jobs.Failed || len(s.Failures) != 2 || !errors.Is(s.Failures[0].Err, archive.ErrDamaged) {
				t.Errorf("%s %q: %q, %+v", f, host, made, s)
			}
			p.only("good."+string(f), "cut."+string(f), "text."+string(f), "good")
		}
	}
	p := newPlace(t)
	locked := archiveOf(t, Zip, member{name: "a", content: "1", mode: 0o644})
	for _, mark := range []string{"PK\x03\x04", "PK\x01\x02"} { // the flag for a password
		locked[bytes.Index(locked, []byte(mark))+map[string]int{"PK\x03\x04": 6, "PK\x01\x02": 8}[mark]] |= 1
	}
	p.put("locked.zip", locked)
	for _, host := range []string{"", "web"} {
		if made, s := p.unpack(host, "locked.zip"); len(made) != 0 || len(s.Failures) != 1 || !errors.Is(s.Failures[0].Err, archive.ErrEncrypted) {
			t.Errorf("%q: %q, %+v", host, made, s)
		}
	}
	p.only("locked.zip")
}

// TestUnpackStopped ends an unpacking on both ways.
func TestUnpackStopped(t *testing.T) {
	for _, f := range kinds {
		needUnpacker(t, f)
		p := newPlace(t)
		p.put("x."+string(f), archiveOf(t, f, member{name: "closed/", mode: 0o555}, member{name: "closed/a", content: strings.Repeat("0123456789", 1_000_000), mode: 0o644}))
		ctx, stop := context.WithCancel(t.Context())
		spec := UnpackSpec{Host: "web", Paths: []string{p.dir + "/x." + string(f)}, Programs: &Programs{}, Journal: p.journal,
			Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }}
		p.before = func(cmd fsys.Command) {
			if strings.Contains(strings.Join(cmd.Args, " "), p.dir+"/.qfiles") && cmd.Args[0] == "env" {
				stop()
			}
		}
		if err := NewUnpack(spec).Run(ctx, &jobs.Progress{}); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error %v", f, err)
		}
		p.only("x." + string(f))

		files := memfs.New()
		must(t, files.Create(t.Context(), "/home/user/x", 0o644, bytes.NewReader(archiveOf(t, f, member{name: "d/", mode: 0o555}, member{name: "d/a", content: "1", mode: 0o644}, member{name: "b", content: "1", mode: 0o644}))))
		ctx, stop = context.WithCancel(t.Context())
		files.Before = func(_ context.Context, op fsys.Op, _ string) error {
			if op == fsys.OpSetModTime {
				stop()
			}
			return nil
		}
		spec = UnpackSpec{Paths: []string{"/home/user/x"}, Journal: p.journal, Connect: func(context.Context, string) (fsys.FS, error) { return files, nil }}
		if err := NewUnpack(spec).Run(ctx, &jobs.Progress{}); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: error %v", f, err)
		}
		if found, err := fsys.Entries(t.Context(), files, "/home/user"); err != nil || len(found) != 1 {
			t.Errorf("%s: the folder holds %v, %v", f, found, err)
		}
	}
	if rec, ok := (&fileops.Journal{}).Last(); ok {
		t.Errorf("there is something to undo: %+v", rec)
	}
}

func TestListingLines(t *testing.T) {
	for line, want := range map[string]string{
		"-rw-r--r-- 1234567/0         2 2023-11-14 23:13  a b":         " a b",
		`-rw-r--r-- 0/0 2 2023-11-14 23:13 \303\251\n\\n`:              "é\n\\n",
		"lrwxrwxrwx 0/0 0 2023-11-14 23:13 l -> x":                     "l",
		"lrwxrwxrwx 0/0 0 2023-11-14 23:13 l -> x -> y":                "",
		"hrw-r--r-- 0/0 0 2023-11-14 23:13 h link to /etc/passwd":      "",
		"-rw-r--r-- 0/0 2 2023-11-14 23:13 /a":                         "",
		"-rw-r--r-- 0/0 2 2023-11-14 23:13 a/..":                       "",
		"crw-r--r-- 0/0 1,3 2023-11-14 23:13 null":                     "",
		"V--------- 0/0 0 2023-11-14 23:13 vol--Volume Header--":       "",
		"bsd -rw-r--r--  0 501    20          2 Nov 14  2023  a b":     " a b",
		"bsd -rw-r--r--  0 501    20          2 Nov  4 12:13 a":        "a",
		"bsd -rw-r--r--  0 501    20          2 Nov  4 12:13 a/._b":    "",
		"bsd prw-r--r--  0 501    20          0 Nov  4 12:13 pipe":     "",
		`bsd -rw-r--r--  0 501    20          2 Nov  4 12:13 \303\251`: "",
		"bsd lrwxr-xr-x  0 501    20          0 Nov  4 12:13 l -> x":   "l",
		"bsd l---------  0 501    20          0 Nov  4 12:13 l -> x":   "",
	} {
		l := newListing("/a.tar")
		line, bsd := strings.CutPrefix(line, "bsd ")
		l.gnu = !bsd
		l.line(line)
		got := ""
		if !l.odd {
			got = l.entries[0].name
		}
		if got != want {
			t.Errorf("%q: name %q, want %q", line, got, want)
		}
	}
}
