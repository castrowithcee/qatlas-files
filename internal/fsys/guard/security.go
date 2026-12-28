package guard

import (
	"context"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

func (g *guarded) SetSecurity(ctx context.Context, name string, was, now fsys.Security) error {
	return g.change(ctx, fsys.OpSetSecurity, false, func(*operation) error { return g.FS.SetSecurity(ctx, name, was, now) }, name)
}
