package excerpt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const name = "/log"

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func source(t *testing.T, content string) Source {
	t.Helper()
	f := memfs.New()
	must(t, f.Create(t.Context(), name, 0o644, strings.NewReader(content)))
	return Source{f, name}
}

// put gives the file another content, under another file or in place.
func put(t *testing.T, s Source, content string) {
	t.Helper()
	info, err := s.Files.Stat(t.Context(), name)
	must(t, err)
	_, err = s.Files.Replace(t.Context(), name, strings.NewReader(content), info.Version())
	must(t, err)
}

func pieces(e *Excerpt) []string {
	var out []string
	for _, l := range e.Lines {
		out = append(out, fmt.Sprintf("%d:%s", e.Number(l), e.Data[l.Start:l.End]))
	}
	return out
}

func TestLines(t *testing.T) {
	long := strings.Repeat("a", MaxLine-1) + "äb"
	for content, want := range map[string]string{
		"":                  "",
		"\n":                "1:",
		"a\r\nb\n\nc":       "1:a|2:b|3:|4:c",
		long + "\nnext\n":   "1:" + long[:MaxLine-1] + "|0:äb|2:next",
		"\r\n\xff\x1b[2J\n": "1:|2:\xff\x1b[2J",
	} {
		e, err := source(t, content).Around(t.Context(), 0)
		must(t, err)
		if got := strings.Join(pieces(e), "|"); got != want {
			t.Errorf("%.20q: lines %.80q, want %.80q", content, got, want)
		}
	}
}

func TestBinary(t *testing.T) {
	cut := strings.Repeat("x", probeSize-1) + "ä"
	for text, want := range map[string]bool{"": false, "plain\n": false, "Gr\xfc\xdfe aus einer alten Datei\n": false, cut: false,
		"\x1b[31mred\x1b[0m": false, "a\x00b": true, "\x89PNG\xff\xfe\xfd": true} {
		if Binary([]byte(text)) != want {
			t.Errorf("%.20q: binary %v", text, !want)
		}
	}
}

// numbered is a log of n lines that name themselves.
func numbered(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "line %d of the log\n", i+1)
	}
	return b.String()
}

func TestExcerptsOfALargeFile(t *testing.T) {
	const lines = 200_000
	s := source(t, numbered(lines))
	first, err := s.Around(t.Context(), 0)
	must(t, err)
	var all []string
	for e := first; ; {
		if len(e.Data) > Size {
			t.Fatalf("an excerpt holds %d bytes", len(e.Data))
		}
		for _, l := range e.Lines[:len(e.Lines)-1] {
			all = append(all[:min(int(e.Number(l))-1, len(all))], string(e.Data[l.Start:l.End]))
			if want := fmt.Sprintf("line %d of the log", e.Number(l)); all[len(all)-1] != want {
				t.Fatalf("line %d is %q", e.Number(l), all[len(all)-1])
			}
		}
		if e.AtEnd() {
			break
		}
		at := e.End() - 100
		if e.Suits(at) {
			t.Fatalf("no more is needed at %d of an excerpt from %d to %d", at, e.Start, e.End())
		}
		next, err := s.Around(t.Context(), at)
		must(t, err)
		if !next.Suits(at) {
			t.Fatalf("a new excerpt is not enough at %d", at)
		}
		next.NumberFrom(e)
		e = next
	}
	if len(all) != lines-1 {
		t.Errorf("read %d lines", len(all))
	}
	end, err := s.Tail(t.Context())
	must(t, err)
	if l := end.Lines[0]; end.Number(l) != 0 || !bytes.HasPrefix(end.Data, []byte("line ")) || !end.AtEnd() {
		t.Errorf("the end begins with line %d: %.40q", end.Number(l), end.Data)
	}
}

func TestFollow(t *testing.T) {
	ctx := t.Context()
	start := numbered(10)
	for _, c := range []struct {
		what, now string
		replaced  bool
	}{
		{"grown", start + "more\n", false},
		{"grown within a line", start + "mo", false},
		{"grown by a lot", start + numbered(100_000), false},
		{"cut", "line 1", true},
		{"replaced by a longer one", "other\n" + numbered(20), true},
	} {
		s := source(t, start)
		e, err := s.Tail(ctx)
		must(t, err)
		if next, _, err := s.Follow(ctx, e); next != nil || err != nil {
			t.Fatalf("%s: a change before there is one, %v", c.what, err)
		}
		put(t, s, c.now)
		next, replaced, err := s.Follow(ctx, e)
		must(t, err)
		if replaced != c.replaced || next == nil || !strings.HasSuffix(c.now, string(next.Data)) || !next.AtEnd() || len(next.Data) > Size {
			t.Errorf("%s: replaced %v, %.40q", c.what, replaced, next.Data)
		}
	}
}

func TestFollowKeepsTheSizeOfAnExcerpt(t *testing.T) {
	const step = 5000
	s := source(t, numbered(step))
	e, err := s.Tail(t.Context())
	must(t, err)
	for n := 2 * step; n <= 12*step; n += step {
		put(t, s, numbered(n))
		next, replaced, err := s.Follow(t.Context(), e)
		must(t, err)
		last := next.Lines[len(next.Lines)-1]
		if got := string(next.Data[last.Start:last.End]); replaced || len(next.Data) > Size || next.Number(last) != int64(n) || got != fmt.Sprintf("line %d of the log", n) {
			t.Fatalf("after %d lines: replaced %v, %d bytes, line %d: %q", n, replaced, len(next.Data), next.Number(last), got)
		}
		e = next
	}
}

func TestFollowAnExcerptFromTheMiddle(t *testing.T) {
	s := source(t, numbered(100_000))
	e, err := s.Around(t.Context(), 0)
	must(t, err)
	put(t, s, numbered(100_001))
	next, replaced, err := s.Follow(t.Context(), e)
	must(t, err)
	if replaced || next.End() != e.End() || next.Info.Size <= e.Info.Size {
		t.Errorf("replaced %v, end %d, size %d", replaced, next.End(), next.Info.Size)
	}
	put(t, s, "x"+numbered(100_001))
	if _, replaced, err = s.Follow(t.Context(), next); err != nil || !replaced {
		t.Errorf("another file was not noticed: %v", err)
	}
}

func TestNumbersEndWhereTheFileChanged(t *testing.T) {
	s := source(t, numbered(100_000))
	e, err := s.Around(t.Context(), 0)
	must(t, err)
	put(t, s, "one line more\n"+numbered(100_000))
	next, err := s.Around(t.Context(), e.End()-100)
	must(t, err)
	if next.NumberFrom(e); next.First != 0 {
		t.Errorf("the excerpt begins with line %d", next.First)
	}
}

func TestFind(t *testing.T) {
	// The match in the middle lies across two steps of the search.
	gap := strings.Repeat("-", chunk-9)
	s := source(t, "NEEDLE"+gap+"needle"+gap+gap+"Größe")
	second, size := int64(6+len(gap)), int64(0)
	for _, c := range []struct {
		text string
		from int64
		back bool
		want int64
	}{
		{"needle", 0, false, 0}, {"Needle", 1, false, second}, {"needle", second + 1, false, 0},
		{"needle", second, true, 0}, {"needle", second + 1, true, second}, {"needle", 0, true, second},
		{"GRÖSSE", 0, false, -1}, {"GRÖßE", 0, false, second + 6 + 2*int64(len(gap))}, {"gröẞe", 9, true, second + 6 + 2*int64(len(gap))},
	} {
		m, ok, err := s.Find(t.Context(), NewNeedle(c.text), c.from, c.back, nil)
		must(t, err)
		if !ok {
			m.Start = -1
		}
		if m.Start != c.want {
			t.Errorf("%q from %d, back %v: %d, want %d", c.text, c.from, c.back, m.Start, c.want)
		}
		size = max(size, m.End)
	}
	if size != second+6+2*int64(len(gap))+int64(len("Größe")) {
		t.Errorf("the last match ends at %d", size)
	}
}

func TestFindEndsWithItsContext(t *testing.T) {
	s := source(t, strings.Repeat("-", 3*chunk))
	ctx, stop := context.WithCancel(t.Context())
	steps := 0
	_, _, err := s.Find(ctx, NewNeedle("x"), 0, false, func(float64) { steps++; stop() })
	if !errors.Is(err, context.Canceled) || steps != 1 {
		t.Errorf("%d steps, %v", steps, err)
	}
}

// TestHugeFile reads a file of 5 GiB, most of which takes no room on the disk.
func TestHugeFile(t *testing.T) {
	const size = 5 << 30
	file := filepath.Join(t.TempDir(), "huge")
	f, err := os.Create(file)
	must(t, err)
	testwait.Sparse(t, f)
	must(t, f.Truncate(size))
	marks := map[int64]string{0: "the start\n", size / 2: "\nthe middle\n", size - 8: "\nthe end"}
	for at, text := range marks {
		_, err := f.WriteAt([]byte(text), at)
		must(t, err)
	}
	must(t, f.Close())

	s := Source{local.New(), fsys.ParsePath(file)}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	began := time.Now()
	for at, text := range marks {
		e, err := s.Around(t.Context(), at)
		must(t, err)
		if !bytes.HasPrefix(e.Data[at-e.Start:], []byte(text)) {
			t.Errorf("at %d: %.20q", at, e.Data[at-e.Start:])
		}
	}
	runtime.ReadMemStats(&after)
	if took := time.Since(began); took > testwait.Scaled(time.Second) {
		t.Errorf("took %v", took)
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 8<<20 {
		t.Errorf("took %d bytes of memory", used)
	}
}

func TestOnlyRegularFiles(t *testing.T) {
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/dir", 0o755))
	if _, err := (Source{f, "/dir"}).Around(t.Context(), 0); !errors.Is(err, fsys.ErrUnsupported) {
		t.Errorf("a folder: %v", err)
	}
}
