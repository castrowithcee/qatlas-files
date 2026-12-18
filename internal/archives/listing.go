package archives

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

const (
	// maxListed is how many entries qfiles takes from an archive itself, and maxName is longer than the path any system
	// takes.
	maxListed = 1 << 20
	maxName   = 4 << 10
)

// listing is what a program would unpack.
type listing struct {
	archive string
	gnu     bool
	entries []entry
	// kinds are the types by the cleaned names, and folded those names in lower case.
	kinds  map[string]fs.FileMode
	folded map[string]bool
	// top says that the archive describes the folder it goes to. alike says that two names differ only in their case.
	// odd says that qfiles has to unpack itself.
	top, alike, odd bool
}

func newListing(archive string) *listing {
	return &listing{archive: archive, kinds: map[string]fs.FileMode{}, folded: map[string]bool{}}
}

// add takes an entry. linked is the name of the entry a hard link is to.
func (l *listing) add(e entry, linked string) {
	if l.odd {
		return
	}
	name, ok := inner(e.name)
	if !ok || len(l.entries) == maxListed {
		l.odd = true
		return
	}
	if linked != "" {
		to, ok := inner(linked)
		if kind, there := l.kinds[to]; !ok || !there || kind.IsDir() {
			l.odd = true
			return
		}
	}
	e.path = path.Join(l.archive, name)
	l.entries = append(l.entries, e)
	if name == "." {
		l.odd, l.top = l.top || !e.info.Mode.IsDir(), true
		return
	}
	if _, twice := l.kinds[name]; twice {
		l.odd = true
		return
	}
	l.kinds[name] = e.info.Mode.Type()
	low := strings.ToLower(name)
	l.alike = l.alike || l.folded[low]
	l.folded[low] = true
}

// inner cleans a name and is not ok for one that could lead out of the folder.
func inner(name string) (clean string, ok bool) {
	if name == "" || name[0] == '/' || len(name) > maxName || strings.ContainsRune(name, 0) {
		return "", false
	}
	for elem := range strings.SplitSeq(name, "/") {
		if elem == ".." {
			return "", false
		}
	}
	return path.Clean(name), true
}

// clean reports whether a program unpacks all of it just as qfiles would. outer is a folder with letters in its name.
func (l *listing) clean(ctx context.Context, files fsys.FS, outer string) (bool, error) {
	if l.odd {
		return false, nil
	}
	for name := range l.kinds {
		for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
			kind, there := l.kinds[dir]
			if there && !kind.IsDir() {
				return false, nil // it would go through a link
			}
			if there {
				break // which is looked at on its own
			}
		}
	}
	if !l.alike {
		return true, nil
	}
	_, err := files.Lstat(ctx, path.Join(path.Dir(outer), strings.ToLower(path.Base(outer))))
	if errors.Is(err, fsys.ErrNotExist) {
		return true, nil
	}
	return false, err // the file system ignores case, so one of the two would replace the other
}

// The lines of tar, with the type, the size and the name.
var (
	gnuLine = regexp.MustCompile(`^([-dlh])[-rwxsStT]{9} \d+/\d+ +(\d+) \d+-\d\d-\d\d \d\d:\d\d (.+)$`)
	bsdLine = regexp.MustCompile(`^([-dlh])[-rwxsStT]{9} +\d+ +\d+ +\d+ +(\d+) \pL{3} [ \d]\d [ \d:]{5} (.+)$`)
)

// line takes a line of tar.
func (l *listing) line(line string) {
	form := bsdLine
	if l.gnu {
		form = gnuLine
	}
	m := form.FindStringSubmatch(line)
	if m == nil {
		l.odd = true
		return
	}
	e := entry{name: m[3]}
	e.info.Size, _ = strconv.ParseInt(m[2], 10, 64)
	linked, ok := "", true
	switch m[1] {
	case "d":
		e.info.Mode = fs.ModeDir
	case "l":
		e.info.Mode = fs.ModeSymlink
		e.name, _, ok = cutOnce(e.name, " -> ")
	case "h":
		e.name, linked, ok = cutOnce(e.name, " link to ")
	}
	name, plain := unescape(e.name)
	to, plainTo := unescape(linked)
	// The tar of macOS puts an entry of such a name into the attributes of another file, writes accents in its own way,
	// and gives a link rights that can keep everybody from reading it.
	apple := !l.gnu && (strings.HasPrefix(path.Base(name), "._") || strings.ContainsFunc(name, func(r rune) bool { return r >= utf8.RuneSelf }) ||
		m[1] == "l" && line[1] != 'r')
	if !ok || !plain || !plainTo || apple {
		l.odd = true
		return
	}
	e.name = name
	l.add(e, to)
}

// cutOnce is strings.Cut where sep is there exactly once.
func cutOnce(s, sep string) (before, after string, ok bool) {
	before, after, ok = strings.Cut(s, sep)
	return before, after, ok && !strings.Contains(after, sep)
}

// unescape reads a name as tar shows it.
func unescape(s string) (string, bool) {
	if !strings.Contains(s, `\`) {
		return s, true
	}
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			out.WriteByte(s[i])
			continue
		}
		if i++; i == len(s) {
			return "", false
		}
		if at := strings.IndexByte(`abfnrtv\`, s[i]); at >= 0 {
			out.WriteByte("\a\b\f\n\r\t\v\\"[at])
			continue
		}
		if i+3 > len(s) {
			return "", false
		}
		n, err := strconv.ParseUint(s[i:i+3], 8, 8)
		if err != nil {
			return "", false
		}
		out.WriteByte(byte(n))
		i += 2
	}
	return out.String(), true
}
