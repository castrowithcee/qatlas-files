package archive

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Stem is name without the ending of an archive. It is not ok for any other name.
func Stem(name string) (stem string, ok bool) {
	for _, e := range endings {
		if at := len(name) - len(e.ending); at > 0 && strings.EqualFold(name[at:], e.ending) {
			return name[:at], true
		}
	}
	return name, false
}

// Kind tells by the content what the file at name is, as "zip", "tar", "tar.gz", "tar.zst" or "" for no archive.
func Kind(ctx context.Context, files fsys.FS, name string) (string, error) {
	file, err := files.Open(ctx, name)
	if err != nil {
		return "", err
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat(ctx)
	if err != nil {
		return "", err
	}
	src := newSource(ctx, file, info.Size)
	found, err := detect(src)
	if err != nil {
		return "", src.fail(fsys.OpOpen, name, err)
	}
	return map[format]string{zipped: "zip", plainTar: "tar", gzipTar: "tar.gz", zstdTar: "tar.zst"}[found], nil
}

// Entry is something an archive holds.
type Entry struct {
	// Name is the path below the archive.
	Name string
	Info fsys.Info
	// Implied marks a folder that only the names of others tell of.
	Implied bool
	// Odd says that another program may see it under another name or with other content.
	Odd bool
	// Same is the entry before this one that has the same content, as for a hard link, or "".
	Same string
	// Err says why it cannot be read.
	Err error
}

// maxPath is longer than the path any system takes.
const maxPath = 4 << 10

var errLongPath = errors.New("a path in the archive is too long")

// Entries returns all the archive at name holds, a folder before what is in it, and then everything else in the order
// that reads the archive only once.
func (f *FS) Entries(ctx context.Context, name string) ([]Entry, error) {
	v, err := f.enter(ctx, fsys.OpList, name, name)
	if errors.Is(err, errNone) {
		return nil, &fsys.Error{Op: fsys.OpList, Path: name, Kind: fsys.ErrUnsupported, Err: err}
	}
	if err != nil {
		return nil, err
	}
	defer v.close()
	var folders, rest []Entry
	index := map[string]int{}
	var walk func(dir string, n *node) error
	walk = func(dir string, n *node) error {
		for _, kid := range slices.Sorted(maps.Keys(n.children)) {
			n, at := n.children[kid], path.Join(dir, kid)
			if len(at) > maxPath {
				return v.fail(fsys.ErrUnsupported, errLongPath)
			}
			e, err := v.entry(at, n)
			if err != nil {
				return err
			}
			if !n.info.Mode.IsDir() {
				rest = append(rest, e)
				index[at] = n.index
				continue
			}
			folders = append(folders, e)
			if err := walk(at, n); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk("", v.cat.root); err != nil {
		return nil, err
	}
	slices.SortStableFunc(rest, func(a, b Entry) int { return cmp.Compare(index[a.Name], index[b.Name]) })
	for i := range rest[min(1, len(rest)):] {
		first, again := rest[i], &rest[i+1]
		if index[first.Name] == index[again.Name] && first.Err == nil && again.Info.Mode.IsRegular() {
			again.Same = cmp.Or(first.Same, first.Name)
		}
	}
	return append(folders, rest...), nil
}

// ArchiveOf implements fsys.Archiver.
func (f *FS) ArchiveOf(ctx context.Context, name string) string {
	if fsys.CheckPath(fsys.OpStat, name) != nil {
		return ""
	}
	if _, err := f.FS.Lstat(ctx, name); !errors.Is(err, fsys.ErrNotExist) {
		return ""
	}
	at := f.file(ctx, name, false)
	if at == "" {
		return ""
	}
	v, err := f.enter(ctx, fsys.OpStat, name, at)
	if err != nil {
		return ""
	}
	v.close()
	return at
}

// Sequence implements fsys.Archiver. Only a packed tar has to be read from its start.
func (f *FS) Sequence(ctx context.Context, at string, names []string) []string {
	v, err := f.enter(ctx, fsys.OpStat, at, at)
	if err != nil {
		return nil
	}
	defer v.close()
	if v.cat.format != gzipTar && v.cat.format != zstdTar {
		return nil
	}
	index := make(map[string]int, len(names))
	for _, name := range names {
		v.rest = strings.TrimPrefix(name, at)
		if n, err := v.find(false); err == nil {
			index[name] = n.index
		}
	}
	out := slices.Clone(names)
	slices.SortStableFunc(out, func(a, b string) int { return cmp.Compare(index[a], index[b]) })
	return out
}

func (v *view) entry(at string, n *node) (Entry, error) {
	info, err := v.info(n)
	if err != nil {
		return Entry{}, err
	}
	e := Entry{Name: at, Info: info, Implied: n.implied, Odd: n.again}
	switch {
	case n.unsafe:
		e.Err = &fsys.Error{Op: fsys.OpOpen, Path: v.name + "/" + at, Kind: fsys.ErrUnsupported, Err: ErrUnsafe}
	case n.zip != nil && n.zip.Flags&1 != 0:
		e.Err = &fsys.Error{Op: fsys.OpOpen, Path: v.name + "/" + at, Kind: fsys.ErrUnsupported, Err: ErrEncrypted}
	case info.Mode.Type() == fs.ModeSymlink && info.Link == "":
		e.Err = &fsys.Error{Op: fsys.OpReadLink, Path: v.name + "/" + at, Err: ErrDamaged}
	}
	if n.zip != nil && !e.Odd {
		const unix = 3
		plain := !n.zip.NonUTF8 || n.zip.CreatorVersion>>8 == unix && utf8.ValidString(n.zip.Name) || !strings.ContainsFunc(n.zip.Name, func(r rune) bool { return r >= utf8.RuneSelf })
		// "up" begins a field that gives the name once more.
		e.Odd = !plain || bytes.Contains(n.zip.Extra, []byte("up"))
	}
	return e, nil
}
