package document

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func show(lines []Line, more bool) string {
	var b strings.Builder
	for _, l := range lines {
		if l.Op == Gap {
			b.WriteString("...\n")
			continue
		}
		fmt.Fprintf(&b, "%c%d %s", " -+"[l.Op], l.Number, l.Text)
		if l.Open {
			b.WriteString("|")
		}
		b.WriteString("\n")
	}
	if more {
		b.WriteString("more\n")
	}
	return b.String()
}

func TestCompare(t *testing.T) {
	file := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n11\n"
	for _, c := range []struct{ theirs, mine, want string }{
		{"", "", ""},
		{"", "a\n", "+1 a\n"},
		{"a", "", "-1 a|\n"},
		{"a", "a\n", "-1 a|\n+1 a\n"},
		{"a\r\nb\r\n", "a\nb\r\n", "-1 a\r\n+1 a\n 2 b\r\n"},
		{file, strings.Replace(file, "5\n", "five\n", 1), " 3 3\n 4 4\n-5 5\n+5 five\n 6 6\n 7 7\n"},
		{file, strings.Replace(strings.Replace(file, "2\n", "", 1), "11\n", "11\n12", 1),
			" 1 1\n-2 2\n 2 3\n 3 4\n...\n 9 10\n 10 11\n+11 12|\n"},
	} {
		if got := show(compare(c.theirs, c.mine, 50)); got != c.want {
			t.Errorf("%q and %q:\n%s\nwant\n%s", c.theirs, c.mine, got, c.want)
		}
	}
	if got, want := show(compare(file, "x\n", 3)), "-1 1\n-2 2\n-3 3\nmore\n"; got != want {
		t.Errorf("cut:\n%s", got)
	}
}

// TestCompareLeadsFromOneToTheOther builds the own text again from the file and the lines.
func TestCompareLeadsFromOneToTheOther(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	for range 500 {
		texts := [2]string{}
		for i := range texts {
			for range random.IntN(12) {
				texts[i] += string(rune('a'+random.IntN(3))) + "\n"
			}
		}
		lines, _ := edits(texts[0], texts[1])
		got := [2]string{}
		for _, l := range lines {
			if l.Op != Mine {
				got[0] += l.Text + "\n"
			}
			if l.Op != Theirs {
				got[1] += l.Text + "\n"
			}
		}
		if got != texts {
			t.Fatalf("%q became %q", texts, got)
		}
	}
}

func TestCompareOfLargeTextsIsFast(t *testing.T) {
	number := func(format string, n int) string {
		var b strings.Builder
		for i := range n {
			fmt.Fprintf(&b, format, i)
		}
		return b.String()
	}
	began := time.Now()
	for _, c := range [][2]string{
		{strings.Repeat("\n", MaxBytes), strings.Repeat("x\n", MaxBytes/2)},
		{strings.Repeat("a", MaxBytes), strings.Repeat("b", MaxBytes)},
		{number("a %d\n", maxLines), number("b %d\n", maxLines)},
		{strings.Repeat("a\nb\n", maxLines/2), strings.Repeat("b\nb\na\n", maxLines/3)},
	} {
		if lines, _ := compare(c[0], c[1], 200); len(lines) == 0 || len(lines) > 200 || lines[0].Op != Theirs {
			t.Errorf("%d lines", len(lines))
		}
	}
	if took := time.Since(began); took > testwait.Scaled(3*time.Second) {
		t.Errorf("took %v", took)
	}
}
