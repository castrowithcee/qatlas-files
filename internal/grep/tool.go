package grep

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// tool is a way to search.
type tool struct {
	name string
	// args is the command without the files, nil where qfiles reads them itself.
	args []string
	// output takes what the command prints, and done what is left at its end.
	output func(*Search) (out io.Writer, done func() error)
}

// choose asks the host what it has. That shows at once whether the tool takes the expression.
func choose(ctx context.Context, t Tree, q Query) (tool, error) {
	if !t.Files.Can(fsys.CanRun) {
		if t.Remote {
			return tool{}, &fsys.Error{Op: fsys.OpRun, Path: "grep", Kind: fsys.ErrUnsupported}
		}
		return tool{}, newHits(q).bad()
	}
	if t.Files.Can(fsys.WindowsNames) {
		// It has no xargs.
		return tool{}, newHits(q).bad()
	}
	rg := tool{name: "rg", args: rgArgs(q), output: rgOutput}
	err := rg.try(ctx, t)
	if !errors.Is(err, fsys.ErrNotExist) && !errors.Is(err, fsys.ErrPermission) {
		return rg, err
	}
	if !t.Remote {
		return tool{}, newHits(q).bad()
	}
	grep := tool{name: "grep", args: grepArgs(q), output: grepOutput}
	return grep, grep.try(ctx, t)
}

func (h *hits) bad() error {
	if h.err != nil {
		return &SyntaxError{strings.TrimPrefix(h.err.Error(), "error parsing regexp: ")}
	}
	return nil
}

func rgArgs(q Query) []string {
	args := []string{"rg", "--no-config", "--json"}
	if !q.Regexp {
		args = append(args, "--fixed-strings")
	}
	return common(args, q)
}

func grepArgs(q Query) []string {
	// The long form of --null means the same to every grep.
	args := []string{"grep", "-n", "-b", "-H", "--null", "-I", "-D", "skip", "--color=never"}
	if q.Regexp {
		args = append(args, "-E")
	} else {
		args = append(args, "-F")
	}
	return common(args, q)
}

func common(args []string, q Query) []string {
	if !q.Case {
		args = append(args, "-i")
	}
	if q.Word {
		args = append(args, "-w")
	}
	return append(args, "-e", q.Text, "--")
}

// locale makes grep read text as UTF-8, also where the host sets nothing for commands.
var locale = []string{"env", "LC_ALL=C.UTF-8"}

// try searches an empty file.
func (w tool) try(ctx context.Context, t Tree) error {
	var said limited
	args := append(append([]string{}, locale...), append(w.args, "/dev/null")...)
	code, err := t.Files.Run(ctx, fsys.Command{Dir: t.Root, Args: args, Stderr: &said})
	if err == nil && code > 1 {
		return &SyntaxError{strings.TrimSpace(strings.TrimPrefix(said.String(), w.name+": "))}
	}
	return err
}

// limited keeps the beginning of what is written.
type limited struct{ bytes.Buffer }

func (l *limited) Write(p []byte) (int, error) {
	l.Buffer.Write(p[:min(len(p), max(1000-l.Len(), 0))])
	return len(p), nil
}

// perCall is how many files one call of the tool gets. Each call answers for its files before the next one starts.
const perCall = "1000"

// runTool lets the host search. The names go to xargs, since a command line holds only so many.
func (s *Search) runTool(ctx context.Context, t Tree, w tool, names []string) error {
	out, done := w.output(s)
	var complaints splitter
	failed := 0
	complaints.longest, complaints.take = maxLine, func(int64, int64, []byte) error { failed++; return nil }
	args := append(append([]string{}, locale...), append([]string{"xargs", "-0", "-n", perCall}, w.args...)...)
	// The exit code only repeats that a file was not readable or had no match.
	_, err := t.Files.Run(ctx, fsys.Command{Dir: t.Root, Args: args, Stdin: &list{names: names}, Stdout: out, Stderr: &complaints})
	if err == nil {
		err = done()
	}
	s.update(func(st *Status) { st.Unreadable += failed })
	return err
}

// list writes names for xargs. None of them begins with a hyphen, which would be an option.
type list struct {
	names []string
	rest  []byte
}

func (l *list) Read(p []byte) (int, error) {
	for len(l.rest) < len(p) && len(l.names) > 0 {
		l.rest = append(append(append(l.rest, "./"...), l.names[0]...), 0)
		l.names = l.names[1:]
	}
	if len(l.rest) == 0 {
		return 0, io.EOF
	}
	n := copy(p, l.rest)
	l.rest = l.rest[n:]
	return n, nil
}

func (s *Search) long() { s.update(func(st *Status) { st.LongLines++ }) }

// maxName bounds what may be the beginning of a name.
const maxName = 64 << 10

// grepOutput reads the name, a zero byte, the number, the place and the line.
func grepOutput(s *Search) (io.Writer, func() error) {
	l := &splitter{longest: maxLine}
	var begun []byte
	l.take = func(_, _ int64, line []byte) error {
		name, rest, ok := bytes.Cut(line, []byte{0})
		if !ok {
			// A name may hold line breaks.
			if begun = append(append(begun, name...), '\n'); len(begun) > maxName {
				begun = nil
			}
			return nil
		}
		name, begun = append(begun, name...), nil
		number, rest, _ := bytes.Cut(rest, []byte{':'})
		place, text, ok := bytes.Cut(rest, []byte{':'})
		n, err1 := strconv.ParseInt(string(number), 10, 64)
		off, err2 := strconv.ParseInt(string(place), 10, 64)
		if !ok || errors.Join(err1, err2) != nil {
			return nil
		}
		return s.add(s.hits.match(strings.TrimPrefix(string(name), "./"), n, off, text))
	}
	return l, func() error {
		for range l.long {
			s.long()
		}
		return l.end()
	}
}

// text is a string in the output of rg, or its bytes where it is no UTF-8.
type text struct {
	Text  string
	Bytes []byte
}

func (t text) get() []byte {
	if t.Bytes != nil {
		return t.Bytes
	}
	return []byte(t.Text)
}

// event is one line of the output of rg.
type event struct {
	Type string
	Data struct {
		Path   text
		Lines  text
		Number int64  `json:"line_number"`
		Offset int64  `json:"absolute_offset"`
		Binary *int64 `json:"binary_offset"`
	}
}

// rgOutput takes the matches of a file once rg knows that it is text.
func rgOutput(s *Search) (io.Writer, func() error) {
	var found []Match
	// The line stands in JSON, where a character can take six bytes.
	l := &splitter{longest: 6 * maxLine}
	l.take = func(_, _ int64, line []byte) error {
		var e event
		if json.Unmarshal(line, &e) != nil {
			return nil
		}
		switch e.Type {
		case "begin":
			found = nil
		case "match":
			text := bytes.TrimSuffix(bytes.TrimSuffix(e.Data.Lines.get(), []byte{'\n'}), []byte{'\r'})
			switch {
			case len(text) > maxLine:
				s.long()
			case len(found) <= maxMatches:
				found = append(found, s.hits.match(strings.TrimPrefix(string(e.Data.Path.get()), "./"), e.Data.Number, e.Data.Offset, text))
			}
		case "end":
			if e.Data.Binary == nil {
				return s.add(found...)
			}
		}
		return nil
	}
	return l, func() error {
		for range l.long {
			s.long()
		}
		return l.end()
	}
}
