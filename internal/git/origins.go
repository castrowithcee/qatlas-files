package git

import (
	"context"
	"io"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// originsScript prints the URLs of the remotes of every repository in the folders given after the first one, and of those
// up to two levels below the first. It reads their configuration alone, so it runs nothing from them.
const originsScript = `below=$1
shift
for dir in "$@" "$below"/* "$below"/*/*; do
  [ -f "$dir/.git/config" ] && git config --file "$dir/.git/config" --get-regexp '^remote\..*\.url$'
done 2>/dev/null
exit 0`

// Origins are the places, see PlaceOf, that the repositories dirs and those in the folder below come from.
func Origins(ctx context.Context, files fsys.FS, below string, dirs []string) (map[string]bool, error) {
	out := map[string]bool{}
	read := &lines{take: func(line string) {
		// The name of a remote may hold a space, but a URL that someone clones from does not.
		if i := strings.LastIndexByte(line, ' '); i >= 0 {
			if place := PlaceOf(line[i+1:]); place != "" {
				out[place] = true
			}
		}
	}}
	ctx = fsys.OwnRights(ctx)
	var err error
	if files.Can(fsys.WindowsNames) {
		err = originsOneByOne(ctx, files, below, dirs, read)
	} else {
		_, err = files.Run(ctx, fsys.Command{Args: append([]string{"sh", "-c", originsScript, "sh", below}, dirs...), Dir: "/", Stdout: read})
	}
	read.end()
	return out, err
}

// originsOneByOne does what originsScript does on a host without sh.
func originsOneByOne(ctx context.Context, files fsys.FS, below string, dirs []string, out io.Writer) error {
	level := []string{below}
	dirs = slices.Clone(dirs)
	for range 2 {
		var next []string
		for _, dir := range level {
			// What cannot be read holds nothing here.
			held, _ := fsys.Entries(ctx, files, dir)
			for name, info := range held {
				if info.Mode.IsDir() && name[0] != '.' {
					next = append(next, path.Join(dir, name))
				}
			}
		}
		dirs, level = append(dirs, next...), next
	}
	for _, dir := range dirs {
		if info, err := files.Stat(ctx, path.Join(dir, ".git/config")); err != nil || !info.Mode.IsRegular() {
			continue
		}
		if _, err := files.Run(ctx, fsys.Command{Args: []string{"git", "config", "--file", ".git/config", "--get-regexp", `^remote\..*\.url$`},
			Dir: dir, Stdout: out}); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// PlaceOf is the host and the path a URL names, the same for every way to the same repository. It is empty for a URL
// ParseSource refuses.
func PlaceOf(raw string) string {
	s, err := ParseSource(raw)
	if err != nil {
		return ""
	}
	host, path := "", ""
	if m := shortForm.FindStringSubmatch(s.URL); m != nil && !strings.Contains(s.URL, "://") {
		_, host, _ = strings.Cut(strings.TrimSuffix(s.URL, ":"+m[2]), "@")
		path = m[2]
	} else if u, err := url.Parse(s.URL); err == nil {
		host, path = u.Hostname(), u.Path
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	return strings.ToLower(strings.Trim(host, "[]") + "/" + path)
}
