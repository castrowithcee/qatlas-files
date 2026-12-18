package git

import (
	"context"
	"net/url"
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
	_, err := files.Run(fsys.OwnRights(ctx), fsys.Command{Args: append([]string{"sh", "-c", originsScript, "sh", below}, dirs...), Dir: "/", Stdout: read})
	read.end()
	return out, err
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
