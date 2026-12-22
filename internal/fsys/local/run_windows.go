package local

import (
	"context"
	"io"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Run starts nothing on Windows yet.
func (f *FS) Run(ctx context.Context, c fsys.Command) (int, error) {
	name := ""
	if len(c.Args) > 0 {
		name = c.Args[0]
	}
	if err := ctx.Err(); err != nil {
		return 0, fail(fsys.OpRun, name, err)
	}
	return 0, fsys.NotOnWindows(fsys.OpRun, name)
}

// Line runs nothing on Windows yet.
func Line(line string) (*Terminal, error) { return nil, fsys.NotOnWindows(fsys.OpRun, "sh") }

// Shell opens nothing on Windows yet.
func Shell(dir string) (*Terminal, error) { return nil, fsys.NotOnWindows(fsys.OpRun, dir) }

// Start starts nothing on Windows yet.
func Start(args []string, _ io.Writer) (io.ReadWriteCloser, error) {
	return nil, fsys.NotOnWindows(fsys.OpRun, args[0])
}
