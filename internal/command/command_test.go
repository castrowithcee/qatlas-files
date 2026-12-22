package command_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func TestTypedForSh(t *testing.T) {
	for line, want := range map[string]string{
		"wc -l {}":              `wc -l "$@"`,
		"tar cf x.tar {} && ls": `tar cf x.tar "$@" && ls`,
		`find . -exec ls \{} +`: `find . -exec ls \{} +`,
		`echo 'it''s' {}`:       `echo 'it''s' "$@"`,
		`echo "a\"b" {}`:        `echo "a\"b" "$@"`,
		"make":                  "make",
		// Named placeholders belong to snippets, a typed line keeps them.
		`docker ps --format '{{Names}}'`: `docker ps --format '{{Names}}'`,
		"echo {{a}} {{{b}}} {{} {}}":     `echo {{a}} {{{b}}} {"$@" "$@"}`,
	} {
		if got, err := command.Typed(false, line, []string{"/a b"}); err != nil || !slices.Equal(got, []string{"sh", "-c", want, "sh", "/a b"}) {
			t.Errorf("%s: got %q, %v", line, got, err)
		}
	}
	for line, want := range map[string]error{"  ": command.ErrEmpty, `echo "{}"`: snippets.ErrQuoted, `echo 'a {}'`: snippets.ErrQuoted, "echo `ls {}`": snippets.ErrQuoted} {
		if _, err := command.Typed(false, line, nil); !errors.Is(err, want) {
			t.Errorf("%s: got %v", line, err)
		}
	}
}

func run(t *testing.T, ctx context.Context, dir, line string, paths ...string) (string, int, error) {
	t.Helper()
	call, err := command.Typed(false, line, paths)
	if err != nil {
		t.Fatal(err)
	}
	out := command.NewOutput()
	code, err := command.Run(ctx, local.New(), dir, call, out)
	return text(out), code, err
}

// text is everything in out, which has ended.
func text(out *command.Output) string {
	var all []string
	for more := true; more; {
		var lines []string
		lines, more = out.Take()
		all = append(all, lines...)
	}
	return strings.Join(all, "\n")
}

// TestHardNames hands over names a shell would take apart, run or read as an option.
func TestHardNames(t *testing.T) {
	testwait.NotOnWindows(t, testwait.NoCommands)
	dir := t.TempDir()
	names := []string{"two words", `it's "quoted"`, "line\nbreak", "-rf", "$(touch ran)", "; touch ran", "*", `back\slash`, "`touch ran`", "{}"}
	var paths []string
	for i, name := range names {
		paths = append(paths, filepath.Join(dir, name))
		if err := os.WriteFile(paths[i], []byte(fmt.Sprint(i)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, code, err := run(t, t.Context(), dir, `cat {}; echo; echo $#; rm {}`, paths...)
	if out != "0123456789\n10" || code != 0 || err != nil {
		t.Errorf("got %q, %d, %v", out, code, err)
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != 0 {
		t.Errorf("left %v, %v", left, err)
	}
}

func TestCodeAndBothStreams(t *testing.T) {
	testwait.NotOnWindows(t, testwait.NoCommands)
	out, code, err := run(t, t.Context(), t.TempDir(), "echo out; echo err >&2; exit 3")
	if code != 3 || err != nil || !strings.Contains(out, "out") || !strings.Contains(out, "err") {
		t.Errorf("got %q, %d, %v", out, code, err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if _, _, err := run(t, ctx, t.TempDir(), "sleep 60"); !errors.Is(err, context.Canceled) {
		t.Errorf("a stopped command gives %v", err)
	}
}

func TestOutputIsPlainAndBounded(t *testing.T) {
	for line, want := range map[string]string{"\x1b[31mred\x1b[0m\x1b]0;title\a": "red", " 10%\r 90%\r100%\r": "100%", "a\tb\x07\x00c": "a       bc", "grün": "grün"} {
		if got := command.Clean(line); got != want {
			t.Errorf("%q: got %q", line, got)
		}
	}
	out := command.NewOutput()
	if _, err := out.Write([]byte(strings.Repeat("x", 40<<10) + "\n" + strings.Repeat("line\n", 50_000) + "last\n")); err != nil {
		t.Fatal(err)
	}
	lines, more := out.Take()
	if len(lines) > 10_000 || !more || lines[len(lines)-1] != "last" || slices.ContainsFunc(lines, func(l string) bool { return len(l) > 16<<10 }) {
		t.Errorf("%d lines wait, more %v", len(lines), more)
	}
}
