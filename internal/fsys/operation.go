package fsys

import "context"

// Operation is what a person sees as one operation, however many calls it takes.
type Operation struct{ over context.Context }

// After runs f once the operation has ended.
func (o *Operation) After(f func()) { context.AfterFunc(o.over, f) }

type (
	operationKey struct{}
	quietKey     struct{}
)

// AsOne makes all calls with the returned context one operation, until end. A way that has to ask the person for more
// rights then asks once for all of them. Within an operation it changes nothing.
func AsOne(ctx context.Context) (one context.Context, end func()) {
	if OperationOf(ctx) != nil {
		return ctx, func() {}
	}
	over, end := context.WithCancel(context.Background())
	return context.WithValue(ctx, operationKey{}, &Operation{over}), end
}

// OperationOf returns the operation ctx belongs to, or nil. It is for the implementations, as IsQuiet is.
func OperationOf(ctx context.Context) *Operation {
	o, _ := ctx.Value(operationKey{}).(*Operation)
	return o
}

// Quiet marks calls that nobody has asked for, such as those of a preview. A way asks no question for them.
func Quiet(ctx context.Context) context.Context { return context.WithValue(ctx, quietKey{}, true) }

// IsQuiet reports whether ctx comes from Quiet.
func IsQuiet(ctx context.Context) bool { return ctx.Value(quietKey{}) != nil }
