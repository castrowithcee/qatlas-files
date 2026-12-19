package testwait

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// Sparse lets the parts of f nobody writes take no room.
func Sparse(t testing.TB, f *os.File) {
	t.Helper()
	var got uint32
	if err := windows.DeviceIoControl(windows.Handle(f.Fd()), windows.FSCTL_SET_SPARSE, nil, 0, nil, 0, &got, nil); err != nil {
		t.Fatal(err)
	}
}
