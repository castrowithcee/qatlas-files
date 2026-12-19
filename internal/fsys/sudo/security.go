package sudo

import (
	"context"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

func (f *files) Security(ctx context.Context, name string) (fsys.Security, error) {
	return try(ctx, f, fsys.OpSecurity, name, func(to fsys.FS) (fsys.Security, error) { return to.Security(ctx, name) })
}

func (f *files) SetSecurity(ctx context.Context, name string, was, now fsys.Security) error {
	return f.do(ctx, fsys.OpSetSecurity, name, func(to fsys.FS) error { return to.SetSecurity(ctx, name, was, now) })
}

// Identity and Accounts never need more rights: the person stays who it is.
func (f *files) Identity(ctx context.Context) (fsys.Identity, error) { return f.plain.Identity(ctx) }
func (f *files) Accounts(ctx context.Context, asked []string) ([]fsys.Account, error) {
	return f.plain.Accounts(ctx, asked)
}
