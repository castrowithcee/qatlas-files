package cli

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"
	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-files/internal/formats"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

func listed(t *testing.T) VersionList {
	t.Helper()
	list, err := ChangeVersion()(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func names(list VersionList) []string {
	var out []string
	for _, e := range list.Entries {
		out = append(out, e.Version)
	}
	return out
}

// stable returns v0.1.<from> to v0.1.<to> as releases.
func stable(from, to int) []string {
	var out []string
	for i := to; i >= from; i-- {
		out = append(out, fmt.Sprintf("v0.1.%d", i))
	}
	return out
}

func TestListHasTenStableReleasesAndNewerPrereleases(t *testing.T) {
	signer := releasetest.NewSigner(t)
	// The pre-release of v0.1.12 is older than that release, the one of v0.1.0 is far back.
	tags := append([]string{"v0.2.0-rc.2", "v0.2.0-rc.1", "v0.1.12-rc.1"}, stable(1, 12)...)
	tags = append(tags, "v0.1.0-rc.3")
	updateEnv(t, "v0.1.2", signer, signer, tags...)
	list := listed(t)
	// v0.1.2 is the eleventh stable release and in the list all the same.
	want := append(append([]string{"v0.2.0-rc.2", "v0.2.0-rc.1"}, stable(3, 12)...), "v0.1.2")
	if got := names(list); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, e := range list.Entries {
		if e.Installed != (e.Version == "v0.1.2") || e.Prerelease != strings.Contains(e.Version, "-") ||
			e.Older != (release.Compare(e.Version, "v0.1.2") < 0) {
			t.Errorf("%+v is marked wrong", e)
		}
	}
}

func TestListWithoutAStableRelease(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.0-rc.2", signer, signer, "v0.1.0-rc.3", "v0.1.0-rc.2", "v0.1.0-rc.1")
	list := listed(t)
	if got, want := names(list), []string{"v0.1.0-rc.3", "v0.1.0-rc.2", "v0.1.0-rc.1"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !list.Entries[1].Installed || !list.Entries[2].Older || list.Entries[0].Older {
		t.Errorf("marks: %+v", list.Entries)
	}
}

func TestListHoldsTheInstalledVersionThatIsNoRelease(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.7", signer, signer, "v0.1.9", "v0.1.8", "v0.1.6")
	list := listed(t)
	if got, want := names(list), []string{"v0.1.9", "v0.1.8", "v0.1.7", "v0.1.6"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if !list.Entries[2].Installed || list.Entries[2].Older {
		t.Errorf("installed entry: %+v", list.Entries[2])
	}
	version = "v0.1.7-rc.1"
	if got, want := names(listed(t)), []string{"v0.1.9", "v0.1.8", "v0.1.7-rc.1", "v0.1.6"}; !slices.Equal(got, want) {
		t.Fatalf("pre-release: got %v, want %v", got, want)
	}
	if e := listed(t).Entries[2]; !e.Prerelease || !e.Installed {
		t.Errorf("pre-release entry: %+v", e)
	}
	version = "v0.2.0"
	if got := names(listed(t)); got[0] != "v0.2.0" || len(got) != 4 {
		t.Errorf("a version newer than every release: %v", got)
	}
}

func TestListFailsWithANamedError(t *testing.T) {
	if _, err := ChangeVersion()(t.Context()); !errors.Is(err, ErrDevelopmentBuild) {
		t.Errorf("development build: %v", err)
	}
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.0", signer, signer, "v0.1.1")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	api := "http://" + listener.Addr().String() + "/repos/castrowithcee/qatlas-files"
	_ = listener.Close() // nobody listens there any more
	selfUpdateHost.api = func() string { return api }
	if _, err := ChangeVersion()(t.Context()); !errors.Is(err, ErrNoNetwork) {
		t.Errorf("no network: %v", err)
	}
}

func TestChooseRefusesTheRunningVersionAndUnknownOnes(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.1", signer, signer, "v0.1.1", "v0.1.0")
	list := listed(t)
	for _, tag := range []string{"v0.1.1", "v9.9.9", "nonsense"} {
		var te *selfupdate.TargetError
		if _, err := list.Choose(t.Context(), tag); !errors.As(err, &te) {
			t.Errorf("%s: %v", tag, err)
		}
	}
}

// putData makes the state of a device that ran v0.1.0-rc.3: pinned tabs, an account and the history of places.
func putData(t *testing.T) string {
	t.Helper()
	dir := os.Getenv(store.DirEnv)
	for name, text := range map[string]string{"tabs.yaml": "version: 1\n", "local/accounts.yaml": "version: 1\n"} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	h, err := history.Open(filepath.Join(dir, "local"))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestChangeNamesWhatTheOlderReleaseCannotRead(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.0-rc.3", signer, signer, "v0.1.0-rc.3", "v0.1.0-rc.2", "v0.1.0-rc.1")
	putData(t)
	change, err := listed(t).Choose(t.Context(), "v0.1.0-rc.2")
	if err != nil || !change.Older || !change.Prerelease || change.Install == nil || len(change.Loses) != 0 {
		t.Fatalf("%+v, %v", change, err)
	}
	var got []string
	for _, u := range change.Unreadable {
		got = append(got, u.Format)
	}
	slices.Sort(got)
	if want := []string{"local/accounts.yaml", "local/history.db", "tabs.yaml", "vault git-token"}; !slices.Equal(got, want) {
		t.Errorf("unreadable %v, want %v", got, want)
	}
	// It goes through: the data only stays.
	if unfinished, err := change.Install(t.Context()); unfinished != nil || err != nil {
		t.Fatal(unfinished, err)
	}
	if got := steps(t, exe); got != "update migrate v0.1.0-rc.3\n" {
		t.Errorf("transition step arguments %q", got)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv(store.DirEnv), "tabs.yaml")); err != nil {
		t.Errorf("the data did not stay: %v", err)
	}
}

func TestQuestionNamesWhatTheOlderReleaseCannotRead(t *testing.T) {
	q := updateQuestion(selfupdate.Consequences{Version: "v0.1.0-rc.2", Older: true, Prerelease: true},
		[]formats.Finding{{Row: formats.Row{Holds: "the pinned tabs"}}, {Row: formats.Row{Holds: "the history"}}})
	for _, want := range []string{"older release", "release candidate", "v0.1.0-rc.2 cannot read the pinned tabs and the history", "stays on the disk"} {
		if !strings.Contains(q, want) {
			t.Errorf("question %q lacks %q", q, want)
		}
	}
}

func TestNothingIsNamedForANewerRelease(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.0-rc.1", signer, signer, "v0.1.0-rc.3", "v0.1.0-rc.1")
	putData(t)
	change, err := listed(t).Choose(t.Context(), "v0.1.0-rc.3")
	if err != nil || change.Older || len(change.Unreadable)+len(change.Loses) != 0 {
		t.Fatalf("%+v, %v", change, err)
	}
}

// lose makes favorites.yaml data that every release before v0.1.0 would lose.
func lose(t *testing.T) {
	t.Helper()
	old := formats.Known
	t.Cleanup(func() { formats.Known = old })
	formats.Known = []formats.Row{{Format: "favorites.yaml", Version: 1, Holds: "the favorites", From: "v0.1.0", Older: formats.Lost}}
	if err := os.WriteFile(filepath.Join(os.Getenv(store.DirEnv), "favorites.yaml"), []byte("version: 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestChangeThatLosesDataIsRefused(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.2.0", signer, signer, "v0.2.0", "v0.1.0", "v0.1.0-rc.2")
	lose(t)
	change, err := listed(t).Choose(t.Context(), "v0.1.0-rc.2")
	if err != nil || change.Install != nil || len(change.Loses) != 1 || change.Loses[0].Holds != "the favorites" {
		t.Fatalf("%+v, %v", change, err)
	}
	// A release that reads the data is free to go to.
	if change, err := listed(t).Choose(t.Context(), "v0.1.0"); err != nil || change.Install == nil || len(change.Loses) != 0 {
		t.Fatalf("%+v, %v", change, err)
	}
	code, _, errOut := run(t, "update", "--version", "v0.1.0-rc.2", "--yes")
	if code == 0 || !strings.Contains(errOut, "would lose the favorites") || steps(t, exe) != "" {
		t.Fatalf("code %d, stderr %q", code, errOut)
	}
	if code, _, errOut := run(t, "update", "--version", "v0.1.0-rc.2", "--check"); code == 0 || !strings.Contains(errOut, "would lose") {
		t.Fatalf("check: code %d, stderr %q", code, errOut)
	}
}

// TestDataThatAppearsAfterTheQuestionStopsTheInstallation is the last check of the kit: the state may change between the
// question and the installation.
func TestDataThatAppearsAfterTheQuestionStopsTheInstallation(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.2.0", signer, signer, "v0.2.0", "v0.1.0-rc.2")
	change, err := listed(t).Choose(t.Context(), "v0.1.0-rc.2")
	if err != nil || change.Install == nil {
		t.Fatalf("%+v, %v", change, err)
	}
	lose(t)
	if _, err := change.Install(t.Context()); err == nil || !strings.Contains(err.Error(), "would lose the favorites") || steps(t, exe) != "" {
		t.Fatalf("err %v, steps %q", err, steps(t, exe))
	}
	if got := skippedRelease(); got != "" {
		t.Errorf("skipped %q after a refused change", got)
	}
}
