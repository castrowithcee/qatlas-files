//go:build !windows

package recyclebin

import "github.com/castrowithcee/qatlas-files/internal/fsys"

// All returns the Recycle Bins of the volumes of this device, also those whose folder is missing.
func All() ([]Bin, error) { return nil, fsys.ErrNotOnWindows }

// Of returns the Recycle Bin for the entries of the folder dir, a path without links.
func Of(string) (Bin, error) { return Bin{}, fsys.ErrNotOnWindows }

// Check returns nil where the folder of b is there and belongs to the user alone.
func (b Bin) Check() error { return fsys.ErrNotOnWindows }

// Make is Check, but makes the folder first where it is missing.
func (b Bin) Make() error { return fsys.ErrNotOnWindows }
