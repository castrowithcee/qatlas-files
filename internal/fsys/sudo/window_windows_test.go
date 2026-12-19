package sudo

import (
	"errors"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// TestWindowOfThisDevice opens no window.
func TestWindowOfThisDevice(t *testing.T) {
	err := Window{}.Available()
	if elevated := windows.GetCurrentProcessToken().IsElevated(); errors.Is(err, ErrRoot) != elevated {
		t.Errorf("elevated is %v, and it says %v", elevated, err)
	}
	k := New(func() time.Duration { return OneOperation })
	defer k.Close()
	if f := k.FS("", local.New(), Window{}); f.Can(fsys.CanRoot) != (err == nil) || !k.State("").Admin {
		t.Errorf("the way offers more rights: %v, though %v", f.Can(fsys.CanRoot), err)
	}
}
