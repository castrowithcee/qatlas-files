// Package archives packs files and folders of any host into an archive, and unpacks one into a new folder.
//
// On this device qfiles does it itself. Another host uses its own programs, so that the content does not go over the
// connection twice, and where it lacks one or the rights of the user do not do, qfiles does it through the file access.
package archives

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Format is a kind of archive, named as the ending of its files without the first dot.
type Format string

// The formats.
const (
	Zip    Format = "zip"
	TarGz  Format = "tar.gz"
	TarZst Format = "tar.zst"
	// Tar is only for unpacking.
	Tar Format = "tar"
)

// Formats are those to pack in, the usual one first.
var Formats = []Format{Zip, TarGz, TarZst}

// Programs remembers which programs each remote host has, as long as its connection lasts. It is safe for concurrent
// use, and the zero value asks each time.
type Programs struct {
	// Session returns something else after each new connection to host.
	Session func(host string) any

	mu    sync.Mutex
	known map[string]known
}

type known struct {
	session any
	tools   tools
}

// tools are the programs of a host.
type tools struct {
	names []string
	// gnu and bsd say whose tar it is. Others lack options that packing needs.
	gnu, bsd bool
}

func (t tools) has(name string) bool { return slices.Contains(t.names, name) }

// askTools prints the name of each argument that is a program, and then what tar says about itself.
const askTools = `for p; do command -v "$p" >/dev/null 2>&1 && echo "$p"; done; tar --version 2>/dev/null | head -n 1`

// of returns the programs of host, which files reaches.
func (p *Programs) of(ctx context.Context, host string, files fsys.FS) (tools, error) {
	if !files.Can(fsys.CanRun) || files.Can(fsys.WindowsNames) {
		return tools{}, nil
	}
	var session any
	if p.Session != nil {
		session = p.Session(host)
		p.mu.Lock()
		k, ok := p.known[host]
		p.mu.Unlock()
		if ok && k.session == session {
			return k.tools, nil
		}
	}
	var out strings.Builder
	_, err := files.Run(ctx, fsys.Command{Args: []string{"sh", "-c", askTools, "sh", "tar", "gzip", "zstd", "zip", "unzip"}, Stdout: &out})
	if err != nil && !noProgram(err) {
		return tools{}, err
	}
	var t tools
	for line := range strings.Lines(out.String()) {
		line = strings.TrimSpace(line)
		if strings.Contains(line, " ") {
			t.gnu, t.bsd = strings.Contains(line, "GNU tar"), strings.HasPrefix(line, "bsdtar")
		} else {
			t.names = append(t.names, line)
		}
	}
	if p.Session != nil {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.known == nil {
			p.known = map[string]known{}
		}
		p.known[host] = known{session, t}
	}
	return t, nil
}

// noProgram reports whether err means that a program cannot run on the host.
func noProgram(err error) bool {
	return errors.Is(err, fsys.ErrNotExist) || errors.Is(err, fsys.ErrPermission) || errors.Is(err, fsys.ErrUnsupported)
}
