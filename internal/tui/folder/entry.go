package folder

import (
	"context"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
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
	e := kit.FileEntry{Name: nameShown.Replace(info.Name), Kind: fileinfo.Kind(info.Mode), LinkTarget: fsys.Native("", info.Link), Size: -1, Unreadable: info.NameOnly,
		Hidden: info.Hidden}
	if info.NameOnly {
		return e
	}
	if info.Mode.IsRegular() {
		e.Size = info.Size
	}
	if fileinfo.HasRights(info) {
		e.Rights, e.Owner, e.Group = fileinfo.Rights(info.Mode), fileinfo.Owner(info), fileinfo.Group(info)
	}
	if !info.ModTime.IsZero() {
		e.Modified = info.ModTime.Local()
	}
	if me.readOnly(info) {
		e.Mark = kit.FileMark{Sign: "r", Style: kit.StyleWarn}
	}
	return e
}

// user is who the rights on a host count for.
type user struct {
	// home is empty where the host does not say.
	home   string
	known  bool
	uid    int
	groups []int
}

// whoami asks the host. The user stays unknown where it runs no commands and on Windows, which has no such numbers.
func whoami(ctx context.Context, files fsys.FS) user {
	var out strings.Builder
	home, _ := files.Home(ctx)
	if !files.Can(fsys.CanRun) || files.Can(fsys.WindowsNames) {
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
	if !fileinfo.HasRights(info) {
		// On Windows the owner's bit stands for an attribute of the file, which counts for everybody.
		return info.Mode.IsRegular() && info.Mode&0o200 == 0
	}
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
