package folder

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// The list of the kit takes no backslash in a name, since it parts paths on Windows. A name shows "⧵" for it, and
// "␛" escapes the two signs where a name holds them itself, so that every name has exactly one shown form.
var (
	nameShown = strings.NewReplacer(`\`, "⧵", "⧵", "␛⧵", "␛", "␛␛")
	nameReal  = strings.NewReplacer("␛⧵", "⧵", "␛␛", "␛", "⧵", `\`)
)

// parts are the names of the folders that lead to the absolute path dir, as the list shows them.
func parts(dir string) []string {
	names := strings.FieldsFunc(dir, func(r rune) bool { return r == '/' })
	for i, n := range names {
		names[i] = nameShown.Replace(n)
	}
	return names
}

// join is the path of the shown names.
func join(names []string) string {
	real := make([]string, len(names))
	for i, n := range names {
		real[i] = nameReal.Replace(n)
	}
	return "/" + path.Join(real...)
}

// entry is info as the list shows it.
func entry(info fsys.Info, me user) kit.FileEntry {
	e := kit.FileEntry{Name: nameShown.Replace(info.Name), Kind: kindOf(info.Mode), LinkTarget: info.Link, Size: -1, Unreadable: info.NameOnly}
	if info.NameOnly {
		return e
	}
	if info.Mode.IsRegular() {
		e.Size = info.Size
	}
	e.Rights, e.Owner, e.Group = rights(info.Mode), owner(info), group(info)
	if !info.ModTime.IsZero() {
		e.Modified = info.ModTime.Local()
	}
	if me.readOnly(info) {
		e.Mark = kit.FileMark{Sign: "r", Style: kit.StyleWarn}
	}
	return e
}

func kindOf(mode fs.FileMode) kit.FileKind {
	switch mode.Type() {
	case fs.ModeDir:
		return kit.FileDir
	case fs.ModeSymlink:
		return kit.FileLink
	}
	return kit.FileRegular
}

// rights writes the permissions as ls does.
func rights(mode fs.FileMode) string {
	out := []byte(mode.Perm().String()[1:])
	special := func(bit fs.FileMode, at int, set, unset byte) {
		switch {
		case mode&bit == 0:
		case out[at] == 'x':
			out[at] = set
		default:
			out[at] = unset
		}
	}
	special(fs.ModeSetuid, 2, 's', 'S')
	special(fs.ModeSetgid, 5, 's', 'S')
	special(fs.ModeSticky, 8, 't', 'T')
	return string(out)
}

func owner(info fsys.Info) string { return nameOr(info.User, info.UID) }
func group(info fsys.Info) string { return nameOr(info.Group, info.GID) }

func nameOr(name string, id int) string {
	if name == "" {
		return strconv.Itoa(id)
	}
	return name
}

// user is who the rights on a host count for.
type user struct {
	// home is empty where the host does not say.
	home   string
	known  bool
	uid    int
	groups []int
}

// whoami asks the host. The user stays unknown where it runs no commands.
func whoami(ctx context.Context, files fsys.FS) user {
	var out strings.Builder
	home, _ := files.Home(ctx)
	if !files.Can(fsys.CanRun) {
		return user{home: home}
	}
	code, err := files.Run(ctx, fsys.Command{Args: []string{"sh", "-c", "id -u && id -G"}, Stdout: &out})
	if err != nil || code != 0 {
		return user{home: home}
	}
	var ids []int
	for _, word := range strings.Fields(out.String()) {
		n, err := strconv.Atoi(word)
		if err != nil {
			return user{home: home}
		}
		ids = append(ids, n)
	}
	if len(ids) < 2 {
		return user{home: home}
	}
	return user{home: home, known: true, uid: ids[0], groups: ids[1:]}
}

// readOnly reports that the permissions keep u from writing. A link has none of its own, and nothing is said where
// the user is unknown.
func (u user) readOnly(info fsys.Info) bool {
	if !u.known || u.uid == 0 || info.NameOnly || info.Mode.Type() == fs.ModeSymlink {
		return false
	}
	bit := fs.FileMode(0o002)
	switch {
	case info.UID == u.uid:
		bit = 0o200
	case slices.Contains(u.groups, info.GID):
		bit = 0o020
	}
	return info.Mode&bit == 0
}

// bytes writes n with a binary unit, as the list does.
func bytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	size, units := float64(n)/1024, []string{"KiB", "MiB", "GiB", "TiB", "PiB"}
	for size >= 1024 && len(units) > 1 {
		size, units = size/1024, units[1:]
	}
	return fmt.Sprintf("%.1f %s", size, units[0])
}
