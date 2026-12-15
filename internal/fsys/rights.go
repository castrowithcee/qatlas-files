package fsys

import "context"

type rightsKey struct{}

type rights uint8

const (
	asUser rights = iota + 1
	asRoot
)

// AsUser keeps calls with the returned context at the rights of the user, also where more are at hand.
func AsUser(ctx context.Context) context.Context { return context.WithValue(ctx, rightsKey{}, asUser) }

// AsRoot makes calls with the returned context use the rights of root at once, for a way that offers CanRoot. Other
// ways take no notice. Commands keep the rights of the user.
func AsRoot(ctx context.Context) context.Context { return context.WithValue(ctx, rightsKey{}, asRoot) }

// IsAsUser reports whether ctx comes from AsUser. It is for the implementations, as IsAsRoot is.
func IsAsUser(ctx context.Context) bool { return ctx.Value(rightsKey{}) == asUser }

// IsAsRoot reports whether ctx comes from AsRoot.
func IsAsRoot(ctx context.Context) bool { return ctx.Value(rightsKey{}) == asRoot }
