package hosts_test

import (
	"context"
	"strings"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall/hostinstalltest"
)

func TestInstallStartRemove(t *testing.T) {
	f := &fake{names: []string{"web1", "db1"}}
	s := start(t, f, list, 110, 30)
	s.WaitFor("deploy@web1-internal")
	s.Press("s")
	s.WaitFor("qfiles is not installed on web1. I installs it.")
	s.Has("not installed")
	s.Press("I")
	s.WaitFor("Install qfiles v0.2.0 on web1?")
	s.Has("Place: "+hostinstalltest.Place, "Installed: not installed, new: v0.2.0")
	s.Press("y")
	s.WaitFor(`export PATH="$HOME/.local/bin:$PATH"`)
	s.Has("The shell does not find " + hostinstalltest.Place + " on web1")
	s.Press("esc")
	s.WaitFor("connected      v0.2.0")
	s.Press("I")
	s.WaitFor("qfiles v0.2.0 on web1 is up to date.")
	s.Press("s")
	s.WaitFor("Starting qfiles on web1.")
	for len(f.started) == 0 {
		s.Receive()
	}
	if f.started[0] != "web1:"+hostinstalltest.Place {
		t.Errorf("started %q", f.started)
	}
	s.Command("remove qfiles")
	s.WaitFor("Remove qfiles v0.2.0 from web1?")
	s.Has("and data in ~/.qatlas/files/ stay")
	s.Press("y")
	s.WaitFor("qfiles is gone from web1. Its settings and data are still in ~/.qatlas/files/.")
	s.WaitFor("connected      not installed")
	if _, err := f.disk("web1").Lstat(t.Context(), hostinstalltest.Place); err == nil {
		t.Error("the program is still there")
	}
}

func TestListNamesNewerRelease(t *testing.T) {
	f := &fake{names: []string{"web1", "db1"}}
	s := start(t, f, list, 110, 30)
	if err := hostinstalltest.Put(t.Context(), f.disk("web1"), "v0.1.0"); err != nil {
		t.Fatal(err)
	}
	s.WaitFor("deploy@web1-internal")
	f.set("web1", ssh.Connected, nil)
	s.WaitFor("v0.1.0 (v0.2.0 is out)")
	s.Press("I")
	s.WaitFor("Update qfiles on web1 from v0.1.0 to v0.2.0?")
	s.Press("esc")
	f.set("web1", ssh.Disconnected, nil)
	s.WaitFor("web1  not connected")
	s.Lacks("v0.1.0 (")
}

func TestNothingElseWhileInstalling(t *testing.T) {
	f := &fake{names: []string{"web1"}}
	s := start(t, f, list, 110, 30)
	going := make(chan struct{})
	f.disk("web1").Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpCreate {
			<-going
		}
		return nil
	}
	s.WaitFor("deploy@web1-internal")
	s.Press("I")
	s.WaitFor("Install qfiles v0.2.0 on web1?")
	s.Press("y")
	for len(f.queue.List()) == 0 {
		s.Receive()
	}
	s.Press("I")
	s.Has("already at work on this host")
	close(going)
	s.WaitFor(`export PATH="$HOME/.local/bin:$PATH"`)
	if n := len(f.queue.List()); n != 1 {
		t.Errorf("%d jobs, want 1", n)
	}
}

func TestInstallRefused(t *testing.T) {
	f := &fake{names: []string{"web1"}}
	s := start(t, f, list, 110, 30)
	if err := hostinstalltest.Put(t.Context(), f.disk("web1"), "something else"); err != nil {
		t.Fatal(err)
	}
	s.WaitFor("deploy@web1-internal")
	s.Press("I")
	s.WaitFor(hostinstalltest.Place + " on web1 is not qfiles")
	s.Has("another program")
	s.Wait(kit.ToastDuration)
	s.Lacks("is not qfiles")
	s.Command("remove qfiles")
	s.WaitFor(hostinstalltest.Place + " on web1 is not qfiles")

	f = &fake{names: []string{"web1"}, releases: hostinstall.Source{Version: "dev"}}
	s = start(t, f, list, 110, 30)
	s.WaitFor("deploy@web1-internal")
	s.Press("I")
	s.Has("development build")
	if f.connected() != 0 || strings.Contains(s.Text(), "Looking for") {
		t.Error("a development build connects to install")
	}
}
