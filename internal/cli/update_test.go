package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"
	"github.com/castrowithcee/qatlas-kit/selfupdate"
	"github.com/castrowithcee/qatlas-kit/transition"

	"github.com/castrowithcee/qatlas-files/internal/releasefake"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/transitions"
)

// programEnv makes the test binary act as the newly installed program: the self-update runs the program it just
// installed, and here that program is a copy of the test binary.
const programEnv = "QFILES_TEST_AS_PROGRAM"

// leaveEnv makes this test program stand for qfiles under the function of shell-init.
const leaveEnv = "QFILES_TEST_LEAVES"

func TestMain(m *testing.M) {
	if os.Getenv(leaveEnv) != "" {
		if len(os.Args) > 1 && os.Args[1] == "stay" {
			os.Exit(4)
		}
		if err := os.WriteFile(os.Getenv(LastFolderEnv), []byte(os.Getenv("TARGET")), 0o600); err != nil {
			os.Exit(1)
		}
		os.Exit(3)
	}
	if os.Getenv(programEnv) != "" {
		// Log the arguments next to the program, as the kit's own tests do, then run the real command.
		if f, err := os.OpenFile(os.Args[0]+".steps", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			_, _ = f.WriteString(strings.Join(os.Args[1:], " ") + "\n")
			_ = f.Close()
		}
		os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr, nil, nil))
	}
	os.Exit(m.Run())
}

// updateEnv installs a copy of the test binary as the running program at version running and serves tags, signed
// by signer, from a fake release server. It returns the installed program.
func updateEnv(t *testing.T, running string, signer ssh.Signer, trusted ssh.Signer, tags ...string) string {
	t.Helper()
	testwait.NotOnWindows(t, "there are no releases for Windows yet")
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(t.TempDir(), "bin", "qfiles")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, self, 0o755); err != nil {
		t.Fatal(err)
	}
	var releases []releasefake.Release
	for _, tag := range tags {
		releases = append(releases, releasefake.Release{Tag: tag, Program: self})
	}
	srv := releasefake.New(t, signer, releases...)
	oldHost, oldVersion := selfUpdateHost, version
	selfUpdateHost.api = srv.API
	selfUpdateHost.keys = func() []ssh.PublicKey { return []ssh.PublicKey{trusted.PublicKey()} }
	selfUpdateHost.executable = func() (string, error) { return exe, nil }
	version = running
	t.Cleanup(func() { selfUpdateHost, version = oldHost, oldVersion })
	t.Setenv(store.DirEnv, t.TempDir())
	t.Setenv(programEnv, "1")
	return exe
}

func steps(t *testing.T, exe string) string {
	t.Helper()
	b, err := os.ReadFile(exe + ".steps")
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(b)
}

func TestUpdateRefusedInDevelopmentBuild(t *testing.T) {
	code, _, errOut := run(t, "update", "--yes")
	if code == 0 || !strings.Contains(errOut, "development build") {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
}

func TestUpdateInstallsAndRunsTransitions(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.0", signer, signer, "v0.1.1", "v0.1.0")
	code, out, errOut := run(t, "--output", "json", "update", "--yes")
	if code != 0 {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out, errOut)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil || got["version"] != "v0.1.1" || got["updated"] != true {
		t.Fatalf("output %q, err %v", out, err)
	}
	// The new program ran the transition step with the previous version appended.
	if got := steps(t, exe); got != "update migrate v0.1.0\n" {
		t.Fatalf("transition step arguments %q", got)
	}
	man, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "..", "share", "man", "man1", "qfiles.1"))
	if err != nil || !strings.Contains(string(man), "v0.1.1") {
		t.Fatalf("manpage %q, err %v", man, err)
	}
}

func TestUpdateCheckChangesNothing(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.0", signer, signer, "v0.1.1")
	code, out, _ := run(t, "--output", "json", "update", "--check")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil || got["version"] != "v0.1.1" ||
		got["update_available"] != true || got["updated"] != false {
		t.Fatalf("code %d, output %q, err %v", code, out, err)
	}
	if s := steps(t, exe); s != "" {
		t.Fatalf("a check ran the new program: %q", s)
	}
}

func TestNewerRelease(t *testing.T) {
	if NewerRelease() != nil {
		t.Error("a development build asks for a newer release")
	}
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.0", signer, signer, "v0.2.0-rc.1", "v0.1.1")
	if got, err := NewerRelease()(context.Background()); err != nil || got != "v0.1.1" {
		t.Errorf("got %q, %v, want v0.1.1", got, err)
	}
	version = "v0.1.1"
	if got, err := NewerRelease()(context.Background()); err != nil || got != "" {
		t.Errorf("the newest release reports %q, %v", got, err)
	}
	t.Setenv(noUpdateCheck, "1")
	if NewerRelease() != nil {
		t.Error("the check runs although it is switched off")
	}
}

func TestUpdateUpToDate(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.1", signer, signer, "v0.1.1")
	code, out, _ := run(t, "update", "--yes")
	if code != 0 || !strings.Contains(out, "up to date") || steps(t, exe) != "" {
		t.Fatalf("code %d, output %q", code, out)
	}
}

func TestUpdateToOlderAndPrereleaseNeedExplicitVersion(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.1", signer, signer, "v0.2.0-rc.1", "v0.1.1", "v0.1.0")
	if code, out, _ := run(t, "update", "--yes"); code != 0 || !strings.Contains(out, "up to date") {
		t.Fatalf("the release candidate was taken: code %d, output %q", code, out)
	}
	if code, _, errOut := run(t, "update", "--version", "v0.1.0", "--yes"); code != 0 {
		t.Fatalf("older release: code %d, stderr %q", code, errOut)
	}
	if got := steps(t, exe); got != "update migrate v0.1.1\n" {
		t.Fatalf("transition step arguments %q", got)
	}
}

func TestUpdateFromAPrereleaseToTheNext(t *testing.T) {
	signer := releasetest.NewSigner(t)
	for _, c := range []struct{ from, to string }{{"v0.1.0-rc.2", "v0.1.0-rc.3"}, {"v0.1.0-rc.2", "v0.1.0-rc.1"}} {
		exe := updateEnv(t, c.from, signer, signer, "v0.1.0-rc.3", "v0.1.0-rc.2", "v0.1.0-rc.1")
		if code, out, errOut := run(t, "update", "--yes"); steps(t, exe) != "" {
			t.Fatalf("a pre-release was taken without --version: code %d, output %q, stderr %q", code, out, errOut)
		}
		if code, _, errOut := run(t, "update", "--version", c.to, "--yes"); code != 0 {
			t.Fatalf("%s to %s: code %d, stderr %q", c.from, c.to, code, errOut)
		}
		if got := steps(t, exe); got != "update migrate "+c.from+"\n" {
			t.Errorf("%s to %s: transition step arguments %q", c.from, c.to, got)
		}
	}
	exe := updateEnv(t, "v0.1.0-rc.3", signer, signer, "v0.2.0-rc.1", "v0.1.0", "v0.1.0-rc.3")
	if code, out, errOut := run(t, "update", "--yes"); code != 0 || !strings.Contains(out, "to v0.1.0\n") || steps(t, exe) == "" {
		t.Fatalf("stable release: code %d, output %q, stderr %q", code, out, errOut)
	}
}

func TestUpdateUnknownVersionIsUsageError(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.0", signer, signer, "v0.1.1")
	if code, _, _ := run(t, "update", "--version", "v9.9.9", "--yes"); code != 2 {
		t.Fatalf("code %d, want 2", code)
	}
}

func TestUpdateRefusesUntrustedSignature(t *testing.T) {
	exe := updateEnv(t, "v0.1.0", releasetest.NewSigner(t), releasetest.NewSigner(t), "v0.1.1")
	before, _ := os.ReadFile(exe)
	code, _, errOut := run(t, "update", "--yes")
	after, _ := os.ReadFile(exe)
	if code == 0 || string(before) != string(after) || steps(t, exe) != "" {
		t.Fatalf("code %d, stderr %q: an unverified release changed the installation", code, errOut)
	}
}

func TestInterfaceInstallsAsTheCommandDoes(t *testing.T) {
	if Update() != nil {
		t.Error("a development build offers an update")
	}
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.0", signer, signer, "v0.2.0-rc.1", "v0.1.1")
	t.Setenv(noUpdateCheck, "1")
	r, err := Update()(t.Context())
	if err != nil || r.Installed != "v0.1.0" || r.Version != "v0.1.1" || steps(t, exe) != "" {
		t.Fatalf("got %+v, %v", r, err)
	}
	ended, stop := context.WithCancel(t.Context())
	stop()
	if _, err := r.Install(ended); err == nil || steps(t, exe) != "" {
		t.Errorf("installed after the end: %v", err)
	}
	if unfinished, err := r.Install(t.Context()); unfinished != nil || err != nil {
		t.Fatal(unfinished, err)
	}
	if got := steps(t, exe); got != "update migrate v0.1.0\n" {
		t.Errorf("transition step arguments %q", got)
	}
	version = "v0.1.1"
	if r, err := Update()(t.Context()); err != nil || r.Version != "" || r.Installed != "v0.1.1" {
		t.Errorf("the newest release reports %+v, %v", r, err)
	}
}

func TestInterfaceRefusesUntrustedSignature(t *testing.T) {
	exe := updateEnv(t, "v0.1.0", releasetest.NewSigner(t), releasetest.NewSigner(t), "v0.1.1")
	before, _ := os.ReadFile(exe)
	r, err := Update()(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.Install(t.Context())
	after, _ := os.ReadFile(exe)
	if err == nil || !strings.Contains(err.Error(), "not trusted") || string(before) != string(after) || steps(t, exe) != "" {
		t.Errorf("an unverified release changed the installation: %v", err)
	}
}

func TestMigrateExitsRevertedWhenTakenBack(t *testing.T) {
	t.Setenv(store.DirEnv, t.TempDir())
	old := transitions.Register
	t.Cleanup(func() { transitions.Register = old })
	transitions.Register = []transition.Transition{{
		ID:    "v0.1.0-fails",
		Done:  func(context.Context, transition.Host) (bool, error) { return false, nil },
		Apply: func(context.Context, transition.Host) error { return errors.New("boom") },
	}}
	if code, _, errOut := run(t, "update", "migrate", "v0.1.0"); code != selfupdate.ExitTransitionReverted {
		t.Fatalf("code %d, stderr %q, want %d", code, errOut, selfupdate.ExitTransitionReverted)
	}
}
