//go:build unix

package ssh

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// fakeSudo stands in for sudo. It gives no rights, and takes the password "right".
const fakeSudo = `#!/bin/sh
[ "$1" = -n ] && exit 1
prompt=$4; shift 7
while printf %s "$prompt" >&2; read -r got; do
	[ "$got" = right ] && exec "$@"
	echo 'Sorry, try again.' >&2
done
`

// withFakeSudo leaves no real sudo in the PATH, whatever goes wrong.
func withFakeSudo(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root needs no sudo")
	}
	bin := t.TempDir()
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !strings.HasPrefix(e.Name(), "su") {
				_ = os.Symlink(filepath.Join(dir, e.Name()), filepath.Join(bin, e.Name()))
			}
		}
	}
	if err := os.WriteFile(filepath.Join(bin, "sudo"), []byte(fakeSudo), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

// locked are the files of a user without any rights.
type locked struct{ fsys.FS }

func (locked) Open(_ context.Context, p string) (fsys.File, error) {
	return nil, &fsys.Error{Op: fsys.OpOpen, Path: p, Kind: fsys.ErrPermission}
}

func (locked) Create(_ context.Context, p string, _ fs.FileMode, _ io.Reader) error {
	return &fsys.Error{Op: fsys.OpCreate, Path: p, Kind: fsys.ErrPermission}
}

// admin is a host whose user needs sudo for everything.
type admin struct {
	*client
	host   *counterpart
	ssh    *Host
	keeper *sudo.Keeper
	files  fsys.FS
	// asked counts the questions. The second answer follows a wrong one.
	asked int
}

func newAdmin(t *testing.T) *admin {
	t.Helper()
	if sftpServer() == "" {
		missing(t, "sftp-server")
	}
	withFakeSudo(t)
	a := &admin{host: newCounterpart(t), keeper: sudo.New(func() time.Duration { return sudo.UntilClose })}
	a.host.know()
	a.client = a.host.visit(a.host.use(""), nil)
	a.ssh = a.pool.Host("web")
	plain := sftp.New(a.ssh)
	t.Cleanup(plain.Close)
	t.Cleanup(a.keeper.Close)
	a.keeper.Attach(func(_ context.Context, q sudo.Question) ([]byte, error) {
		if a.asked++; !q.Password || q.Host != "web" || q.Again != (a.asked == 2) {
			t.Errorf("asked %+v", q)
		}
		if a.asked == 1 {
			return []byte("wrong"), nil
		}
		return []byte("right"), nil
	}, func() {})
	a.files = a.keeper.FS("web", locked{plain}, a.ssh)
	return a
}

// holds reads name with the rights of root and compares it with text.
func (a *admin) holds(ctx context.Context, name, text string) error {
	f, err := a.files.Open(ctx, name)
	if err != nil {
		return err
	}
	defer f.Close()
	got, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, int64(2*len(text))))
	if err == nil && string(got) != text {
		a.Errorf("%d bytes come back from %d", len(got), len(text))
	}
	return err
}

// TestRealSudo reaches files with more rights through the ssh of this device, with a shared connection and without.
func TestRealSudo(t *testing.T) {
	a := newAdmin(t)
	name, text := filepath.Join(t.TempDir(), "conf"), strings.Repeat("it's\x00\xff\\100%\n", 50_000)
	if err := a.files.Create(t.Context(), name, 0o600, strings.NewReader(text)); err != nil {
		t.Fatal(err)
	}
	quiet := fsys.Quiet(t.Context())
	if err := a.holds(quiet, name, text); err != nil {
		t.Error(err)
	}
	// Commands go on beside the service.
	if got, err := a.echo(a.ssh, "beside"); err != nil || got != "beside" {
		t.Errorf("the host says %q, %v", got, err)
	}
	if a.asked != 2 {
		t.Errorf("asked %d times, want 2", a.asked)
	}

	a.keeper.End("web")
	testwait.Until(t, patience, "the end of the service", func() bool { return !a.keeper.Open() })
	if err := a.holds(quiet, name, text); err == nil || a.asked != 2 {
		t.Errorf("the rights last beyond their end, or %d questions", a.asked)
	}

	// The service goes with the connection.
	if err := a.holds(t.Context(), name, text); err != nil || a.asked != 3 {
		t.Errorf("%v after %d questions", err, a.asked)
	}
	a.host.cut()
	testwait.Until(t, patience, "the loss of the service", func() bool { return !a.keeper.Open() })
}
