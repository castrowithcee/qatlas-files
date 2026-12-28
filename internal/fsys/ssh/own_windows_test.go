package ssh

import (
	"context"
	"io"
	"io/fs"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// onlyOurs takes the rights of everyone else off a file, without which ssh refuses a key and a configuration.
func onlyOurs(t *testing.T, path string) {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	rights, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		t.Fatal(err)
	}
	list, _, err := rights.DACL()
	if err != nil {
		t.Fatal(err)
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		user.User.Sid, nil, list, nil); err != nil {
		t.Fatal(err)
	}
}

// running reports whether a process is still there.
func running(pid int) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	state, err := windows.WaitForSingleObject(h, 0)
	return err == nil && state == uint32(windows.WAIT_TIMEOUT)
}

// endAll is for a shared connection, which does not exist here.
func endAll(*exec.Cmd) {}

// shellFiles are the files of this device as the shell of the counterpart sees them: C:\x is /c/x there.
func shellFiles(dir string) (fsys.FS, string) {
	at := fsys.ParsePath(dir)
	return drives{local.New()}, "/" + strings.ToLower(at[1:2]) + at[3:]
}

type drives struct{ *local.FS }

func native(path string) string {
	if len(path) < 3 || path[2] != '/' {
		return path
	}
	return "/" + strings.ToUpper(path[1:2]) + ":" + path[2:]
}

func (d drives) Mkdir(ctx context.Context, path string, perm fs.FileMode) error {
	return d.FS.Mkdir(ctx, native(path), perm)
}

func (d drives) Create(ctx context.Context, path string, perm fs.FileMode, content io.Reader) error {
	return d.FS.Create(ctx, native(path), perm, content)
}
