package archive

import (
	"context"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Security refuses an entry of an archive, which has no rights of Windows.
func (f *FS) Security(ctx context.Context, name string) (fsys.Security, error) {
	s, err := f.FS.Security(ctx, name)
	return s, f.refuse(ctx, fsys.OpSecurity, err, name)
}

func (f *FS) SetSecurity(ctx context.Context, name string, was, now fsys.Security) error {
	return f.refuse(ctx, fsys.OpSetSecurity, f.FS.SetSecurity(ctx, name, was, now), name)
}
