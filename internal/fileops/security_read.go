package fileops

import (
	"context"
	"maps"
	"slices"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
)

// Described is what Windows keeps of the rights of an entry, for a person to read.
type Described struct {
	Security fsys.Security
	Entries  []winacl.Entry
	// Access is what the user may do, see winacl.LevelOf.
	Access uint32
	// Err is why there is nothing else.
	Err error
}

// Describe reads the rights of the entries at paths, in their order, and the names of all accounts in them by SID. An
// account nobody knows has its SID for a name. It asks nothing. Each entry costs a look of its own, so it is for those
// on the screen and not for a whole folder.
func Describe(ctx context.Context, files fsys.FS, paths []string) ([]Described, map[string]string, error) {
	ctx = fsys.Quiet(ctx)
	who, err := files.Identity(ctx)
	if err != nil {
		return nil, nil, err
	}
	out, all := make([]Described, len(paths)), make([]int, len(paths))
	for i := range all {
		all[i] = i
	}
	each(all, func(i int) {
		d := &out[i]
		if d.Security, d.Err = files.Security(ctx, paths[i]); d.Err == nil {
			d.Entries, d.Err = winacl.Entries(d.Security)
			d.Access = winacl.Access(who, d.Security)
		}
	})
	names := map[string]string{}
	for _, d := range out {
		names[d.Security.Owner] = ""
		for _, e := range d.Entries {
			names[e.SID] = ""
		}
	}
	delete(names, "")
	accounts, err := files.Accounts(ctx, slices.Sorted(maps.Keys(names)))
	for _, a := range accounts {
		names[a.SID] = a.Name
	}
	return out, names, err
}
