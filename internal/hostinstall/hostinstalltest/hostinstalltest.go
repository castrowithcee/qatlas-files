// Package hostinstalltest plays the commands that package hostinstall runs on a host in memory, and the releases it
// installs there. It is for tests only.
package hostinstalltest

import (
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/releasefake"
)

// Place is where qfiles lies on a host.
const Place = memfs.HomeDir + "/.local/bin/qfiles"

// Releases has the release v0.2.0 for a program that is v0.2.0 itself. The content of each program is its version.
var Releases = sync.OnceValue(func() hostinstall.Source {
	signer := releasetest.NewSigner(releasefake.Outside())
	return hostinstall.Source{Version: "v0.2.0", API: "http://127.0.0.1/repos/castrowithcee/qatlas-files", Keys: []ssh.PublicKey{signer.PublicKey()},
		Web: releasefake.Offline(releasefake.Outside(), signer, releasefake.Release{Tag: "v0.2.0", Program: []byte("v0.2.0"), Everywhere: true})}
})

// Put makes version the installed one on a host without qfiles.
func Put(ctx context.Context, files fsys.FS, version string) error {
	for _, dir := range []string{path.Dir(path.Dir(Place)), path.Dir(Place)} {
		if err := files.Mkdir(ctx, dir, 0o755); err != nil {
			return err
		}
	}
	return files.Create(ctx, Place, 0o755, strings.NewReader(version))
}

// Run plays c on a Linux host whose login shell does not look into the folder of Place. known is false for a command
// that is none of hostinstall.
func Run(ctx context.Context, files fsys.FS, c fsys.Command) (code int, known bool) {
	script := ""
	if c.Args[0] == "sh" && len(c.Args) > 2 {
		script = c.Args[2]
	}
	switch {
	case strings.HasPrefix(script, "uname -s"):
		fmt.Fprintf(c.Stdout, "Linux\nx86_64\n%s\n", memfs.HomeDir)
		if version, err := read(ctx, files, Place); err == nil {
			fmt.Fprintf(c.Stdout, "%s\nno\nqfiles %s\n", Place, version)
		}
	case strings.Contains(script, "-l -c env"):
		fmt.Fprintln(c.Stdout, "SHELL=/bin/bash\nPATH=/usr/bin:/bin")
	case c.Args[0] == "cp":
		return 1, true
	case path.Dir(c.Args[0]) != path.Dir(Place):
		return 0, false
	case c.Args[1] == "version":
		version, err := read(ctx, files, c.Args[0])
		if err != nil {
			return 1, true
		}
		fmt.Fprintln(c.Stdout, "qfiles "+version)
	}
	return 0, true
}

func read(ctx context.Context, files fsys.FS, name string) (string, error) {
	f, err := files.Open(ctx, name)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat(ctx)
	if err != nil {
		return "", err
	}
	text, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, info.Size))
	return string(text), err
}
