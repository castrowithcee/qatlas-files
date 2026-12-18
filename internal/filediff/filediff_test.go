package filediff

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

// side is a file with content on a host of its own.
func side(t *testing.T, content string) Side {
	t.Helper()
	files := memfs.New()
	if err := files.Create(t.Context(), "/file", 0o644, strings.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	return Side{files, "/file"}
}

func show(r Result) string {
	var out strings.Builder
	for _, h := range r.Diff.Hunks {
		fmt.Fprintf(&out, "@%d,%d %d,%d\n", h.OldStart, h.OldLines, h.NewStart, h.NewLines)
		for _, l := range h.Lines {
			out.WriteString(string(l.Sign) + l.Text)
			if l.NoBreak {
				out.WriteString("|")
			}
			out.WriteString("\n")
		}
	}
	return out.String()
}

func TestLines(t *testing.T) {
	long := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n12\n"
	for _, c := range []struct {
		name, old, now string
		same           bool
		first          int64
		lines          string
		ends           string
		boms           [2]bool
	}{
		{name: "same", old: long, now: long, same: true},
		{name: "both empty", same: true},
		{name: "one empty", now: "a\nb\n", lines: "@1,0 1,2\n+a\n+b\n"},
		{name: "no break at the end", old: "a\nb\n", now: "a\nb", first: 3, lines: "@1,2 1,2\n a\n-b\n+b|\n"},
		{name: "two places", old: long, now: strings.Replace(strings.Replace(long, "2\n", "two\n2.5\n", 1), "11\n", "", 1), first: 2,
			lines: "@1,4 1,5\n 1\n-2\n+two\n+2.5\n 3\n 4\n@9,4 10,3\n 9\n 10\n-11\n 12\n"},
		{name: "only line endings", old: "a\nb\n", now: "a\r\nb\r\n", first: 1, ends: "1 2"},
		{name: "mixed endings", old: "a\nb\r\n", now: "a\r\nb\n", first: 1, ends: "3 3"},
		{name: "endings and a line", old: "a\nb\n", now: "a\r\nc\r\n", first: 1, ends: "1 2", lines: "@1,2 1,2\n a\n-b\n+c\n"},
		{name: "only the mark", old: bom + "a\n", now: "a\n", boms: [2]bool{true, false}},
	} {
		got, err := Compare(t.Context(), side(t, c.old), side(t, c.now), nil)
		if err != nil || !got.Text || got.Same != c.same || got.First != c.first || show(got) != c.lines {
			t.Errorf("%s: %v, %+v\n%s", c.name, err, got, show(got))
		}
		ends := ""
		if got.OtherEnds() {
			ends = fmt.Sprint(got.Old.Ends, got.New.Ends)
		}
		if ends != c.ends || got.Old.BOM != c.boms[0] || got.New.BOM != c.boms[1] {
			t.Errorf("%s: endings %q, marks %v and %v", c.name, ends, got.Old.BOM, got.New.BOM)
		}
	}
}

func TestWithoutLines(t *testing.T) {
	large := strings.Repeat("0123456789abcdef", MaxText/16+1)
	for _, c := range []struct {
		name, old, now string
		same           bool
		first          int64
	}{
		{"binary", "a\x00b", "a\x00c", false, 2},
		{"same binary", "a\x00b", "a\x00b", true, 0},
		{"text and binary", "a\n", "a\x00", false, 1},
		{"large", large, large[:blockSize+5] + "X" + large[blockSize+6:], false, blockSize + 5},
		{"same large", large, large, true, 0},
		{"large and longer", large, large + "x", false, int64(len(large))},
		{"large and empty", large, "", false, 0},
	} {
		last := 0.0
		got, err := Compare(t.Context(), side(t, c.old), side(t, c.now), func(share float64) { last = share })
		if err != nil || got.Text || got.Same != c.same || got.First != c.first || got.Old.Info.Size != int64(len(c.old)) {
			t.Errorf("%s: %v, %+v", c.name, err, got)
		}
		if c.name == "same large" && (last < 0.9 || last > 1) {
			t.Errorf("the last share is %v", last)
		}
	}
}

func TestFailures(t *testing.T) {
	good := side(t, "a")
	if err := good.Files.Mkdir(t.Context(), "/folder", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		old, now Side
		new      bool
		kind     error
	}{{Side{good.Files, "/gone"}, good, false, fsys.ErrNotExist}, {good, Side{good.Files, "/gone"}, true, fsys.ErrNotExist}, {good, Side{good.Files, "/folder"}, true, document.ErrSpecial}} {
		_, err := Compare(t.Context(), c.old, c.now, nil)
		failed := (*Error)(nil)
		if !errors.Is(err, c.kind) || !errors.As(err, &failed) || failed.New != c.new {
			t.Errorf("%s and %s: %v", c.old.Path, c.now.Path, err)
		}
	}
	ctx, stop := context.WithCancel(t.Context())
	large := side(t, strings.Repeat("x", 3*blockSize))
	if _, err := Compare(ctx, large, large, func(float64) { stop() }); !errors.Is(err, context.Canceled) {
		t.Errorf("stopped: %v", err)
	}
}
