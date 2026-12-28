package grep

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// without is a host that lacks a program.
type without struct {
	fsys.FS
	program string
}

func (w without) Run(ctx context.Context, c fsys.Command) (int, error) {
	if slices.Contains(c.Args, w.program) {
		return 0, &fsys.Error{Op: fsys.OpRun, Path: w.program, Kind: fsys.ErrNotExist}
	}
	return w.FS.Run(ctx, c)
}

// ways are the three ways to search the same folder. One that this device lacks is left out.
func ways(t *testing.T, root string) map[string]Tree {
	t.Helper()
	out := map[string]Tree{
		"":     {Files: without{local.New(), "rg"}, Root: root},
		"grep": {Files: without{local.New(), "rg"}, Root: root, Remote: true},
		"rg":   {Files: local.New(), Root: root, Remote: true},
	}
	if local.New().Can(fsys.WindowsNames) {
		return map[string]Tree{"": out[""]}
	}
	if code, err := local.New().Run(t.Context(), fsys.Command{Args: []string{"rg", "--version"}}); err != nil || code != 0 {
		t.Log("no rg on this device")
		delete(out, "rg")
	}
	return out
}

func lookFor(t *testing.T, tree Tree, q Query) ([]Match, Status) {
	t.Helper()
	s := Start(t.Context(), tree, q)
	testwait.Until(t, 20*time.Second, "the end of the search", func() bool { _, st := s.Since(0); return st.Done })
	found, st := s.Since(0)
	found = slices.Clone(found)
	slices.SortStableFunc(found, func(a, b Match) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line))
	})
	return found, st
}

// short writes matches as "path:line:text" with the hits in brackets.
func short(found []Match) []string {
	var out []string
	for _, m := range found {
		text, at := "", 0
		for _, h := range m.Hits {
			text += m.Text[at:h[0]] + "[" + m.Text[h[0]:h[1]] + "]"
			at = h[1]
		}
		out = append(out, fmt.Sprintf("%s:%d:%s", m.Path, m.Line, text+m.Text[at:]))
	}
	return out
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		at := fsys.Native("", path.Join(root, name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(at), 0o755), os.WriteFile(at, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEveryWayFindsTheSame(t *testing.T) {
	testwait.NotOnWindows(t, "Windows takes no such names")
	root := fsys.ParsePath(t.TempDir())
	write(t, root, map[string]string{
		"a.txt":             "one\r\nTwo needle needle\r\nthree",
		"-e":                "a needle\n",
		"b/größe *.md":      "Maß Über $(id) \"quoted\" 'x' needles\n-v needle_x\n",
		"b/line\nbreak.txt": "\n\nneedle",
		"b/zero":            "needle\n\x00",
		"b/empty":           "",
		".hidden":           "needle\n",
		"node_modules/x.js": "needle\n",
		"long":              strings.Repeat("x", maxLine) + "needle\nneedle after\n",
	})
	if err := os.Symlink("a.txt", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	plain := []string{"-e:1:a [needle]", "a.txt:2:Two [needle] [needle]", "b/größe *.md:1:Maß Über $(id) \"quoted\" 'x' [needle]s",
		"b/größe *.md:2:-v [needle]_x", "b/line\nbreak.txt:3:[needle]", "long:2:[needle] after"}
	for _, c := range []struct {
		q    Query
		want []string
	}{
		{Query{Text: "needle"}, plain},
		{Query{Text: "NEEDLE"}, plain},
		{Query{Text: "NEEDLE", Case: true}, nil},
		{Query{Text: "needle", Word: true}, []string{plain[0], plain[1], plain[4], plain[5]}},
		{Query{Text: "ÜBER"}, []string{"b/größe *.md:1:Maß [Über] $(id) \"quoted\" 'x' needles"}},
		{Query{Text: `$(id) "quoted" 'x'`}, []string{"b/größe *.md:1:Maß Über [$(id) \"quoted\" 'x'] needles"}},
		{Query{Text: "-v"}, []string{"b/größe *.md:2:[-v] needle_x"}},
		{Query{Text: "--"}, nil},
		{Query{Text: "n.e"}, nil},
		{Query{Text: "(two|three)$", Regexp: true}, []string{"a.txt:3:[three]"}},
		{Query{Text: "^-?(a|v) ne+dle", Regexp: true}, []string{"-e:1:[a needle]", "b/größe *.md:2:[-v needle]_x"}},
		{Query{Text: "needle", Names: "*.md, *.txt !a*"}, []string{plain[2], plain[3], plain[4]}},
		{Query{Text: "needle", Names: "b/*.md"}, []string{plain[2], plain[3]}},
	} {
		for name, tree := range ways(t, root) {
			found, st := lookFor(t, tree, c.q)
			if st.Err != nil || st.Tool != name {
				t.Errorf("%+v with %q: %+v", c.q, name, st)
			}
			if got := short(found); !slices.Equal(got, c.want) {
				t.Errorf("%+v with %q gives\n%q, want\n%q", c.q, name, got, c.want)
			}
		}
	}
	for name, tree := range ways(t, root) {
		tree.Hidden, tree.All = true, true
		if found, _ := lookFor(t, tree, Query{Text: "needle"}); len(found) != len(plain)+2 {
			t.Errorf("%q finds %q with hidden and ignored ones", name, short(found))
		}
	}
}

// TestPlaces reads the hits where the matches say they are.
func TestPlaces(t *testing.T) {
	root := fsys.ParsePath(t.TempDir())
	text := "first\r\nä" + strings.Repeat("ö", 500) + " needle " + strings.Repeat("ü", 500) + "\nlast needle"
	write(t, root, map[string]string{"f": text})
	for name, tree := range ways(t, root) {
		found, _ := lookFor(t, tree, Query{Text: "needle"})
		if len(found) != 2 {
			t.Fatalf("%q finds %q", name, short(found))
		}
		for i, m := range found {
			if got := text[m.Start:m.End]; got != "needle" || m.Line != int64(i+2) {
				t.Errorf("%q: match %d in line %d is %q", name, i, m.Line, got)
			}
		}
		if m := found[0]; !m.Skipped || len(m.Text) > around+4 || !strings.Contains(m.Text, "ö needle ü") || strings.ContainsRune(m.Text, '�') {
			t.Errorf("%q: the long line shows as %+v", name, m)
		}
	}
}

func TestWrongExpression(t *testing.T) {
	root := fsys.ParsePath(t.TempDir())
	write(t, root, map[string]string{"f": "x"})
	for name, tree := range ways(t, root) {
		_, st := lookFor(t, tree, Query{Text: "(x", Regexp: true})
		var syntax *SyntaxError
		if !errors.As(st.Err, &syntax) || syntax.Detail == "" {
			t.Errorf("%q: %+v", name, st)
		}
	}
	if err := CheckNames("*.go [a"); err == nil {
		t.Error("a wrong pattern for names passes")
	}
}

func TestUnreadableFiles(t *testing.T) {
	testwait.NotOnWindows(t, testwait.NoRights)
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	root := fsys.ParsePath(t.TempDir())
	write(t, root, map[string]string{"a": "needle", "b": "needle"})
	if err := os.Chmod(filepath.Join(root, "b"), 0); err != nil {
		t.Fatal(err)
	}
	for name, tree := range ways(t, root) {
		if found, st := lookFor(t, tree, Query{Text: "needle"}); len(found) != 1 || st.Unreadable != 1 || st.Err != nil {
			t.Errorf("%q: %q, %+v", name, short(found), st)
		}
	}
}

func TestTooManyMatches(t *testing.T) {
	root := fsys.ParsePath(t.TempDir())
	write(t, root, map[string]string{"a": strings.Repeat("needle\n", maxMatches+5), "b": "needle"})
	for name, tree := range ways(t, root) {
		if found, st := lookFor(t, tree, Query{Text: "needle"}); len(found) != maxMatches || !st.Full || st.Err != nil {
			t.Errorf("%q: %d matches, %+v", name, len(found), st)
		}
	}
}

// TestNothingIsCopied searches a remote host that cannot search for itself.
func TestNothingIsCopied(t *testing.T) {
	f := memfs.New()
	if err := f.Create(t.Context(), "/home/user/f", 0o644, strings.NewReader("needle")); err != nil {
		t.Fatal(err)
	}
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpOpen || op == fsys.OpRead {
			t.Errorf("%s on the remote host", op)
		}
		return nil
	}
	if _, st := lookFor(t, Tree{Files: f, Root: memfs.HomeDir, Remote: true}, Query{Text: "needle"}); !errors.Is(st.Err, fsys.ErrNotExist) {
		t.Errorf("without programs: %+v", st)
	}
	f.Lacks = map[fsys.Capability]bool{fsys.CanRun: true}
	if _, st := lookFor(t, Tree{Files: f, Root: memfs.HomeDir, Remote: true}, Query{Text: "needle"}); !errors.Is(st.Err, fsys.ErrUnsupported) {
		t.Errorf("without commands: %+v", st)
	}
}

// TestStop ends a search while a file is read.
func TestStop(t *testing.T) {
	f := memfs.New()
	if err := f.Create(t.Context(), "/home/user/f", 0o644, strings.NewReader("needle")); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	f.Before = func(ctx context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpRead {
			stop()
			<-ctx.Done()
		}
		return nil
	}
	s := Start(ctx, Tree{Files: f, Root: memfs.HomeDir}, Query{Text: "needle"})
	testwait.Until(t, 10*time.Second, "the end of the search", func() bool { _, st := s.Since(0); return st.Done })
	if found, st := s.Since(0); len(found) != 0 || !errors.Is(st.Err, context.Canceled) {
		t.Errorf("%v, %+v", found, st)
	}
}

func TestSplitter(t *testing.T) {
	type line struct {
		number, off int64
		text        string
	}
	const text = "a\n\nlonger than five\r\nfive5\n12345\r\nend"
	want := []line{{1, 0, "a"}, {2, 2, ""}, {4, 21, "five5"}, {6, 34, "end"}}
	for step := 1; step <= len(text); step++ {
		var got []line
		l := splitter{longest: 5, take: func(number, off int64, p []byte) error {
			got = append(got, line{number, off, string(p)})
			return nil
		}}
		for at := 0; at < len(text); at += step {
			_, _ = l.Write([]byte(text[at:min(at+step, len(text))]))
		}
		_ = l.end()
		if !reflect.DeepEqual(got, want) || l.long != 2 {
			t.Fatalf("in steps of %d: %v, %d too long", step, got, l.long)
		}
	}
}
