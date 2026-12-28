package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"
)

func TestNextSkipped(t *testing.T) {
	cases := []struct{ name, skipped, left, installed, want string }{
		{"a change to an older release skips the one left", "", "v0.2.0", "v0.1.5", "v0.2.0"},
		{"a pre-release left for a release", "", "v0.2.0-rc.1", "v0.1.5", "v0.2.0-rc.1"},
		{"a newer skipped release stays", "v0.3.0", "v0.2.0", "v0.1.5", "v0.3.0"},
		{"a newer one left replaces an older skipped one", "v0.2.0", "v0.3.0", "v0.1.5", "v0.3.0"},
		{"the skipped release again ends the skip", "v0.2.0", "v0.1.5", "v0.2.0", ""},
		{"a newer release ends the skip", "v0.2.0", "v0.1.5", "v0.2.1", ""},
		{"a newer release that is still older than the skipped one keeps it", "v0.3.0", "v0.1.5", "v0.2.0", "v0.3.0"},
		{"an update without a skip", "", "v0.1.5", "v0.1.6", ""},
	}
	for _, c := range cases {
		if got := nextSkipped(c.skipped, c.left, c.installed); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func jsonOf(t *testing.T, text string) map[string]any {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal([]byte(text), &got); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return got
}

// TestLeftReleaseIsNotOfferedAgain walks the whole path: v0.2.0 is left for v0.1.5, nothing offers it, a newer one is
// offered, and naming it installs it and ends the skip.
func TestLeftReleaseIsNotOfferedAgain(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.2.0", signer, signer, "v0.2.0", "v0.1.5")
	if code, _, errOut := run(t, "update", "--version", "v0.1.5", "--yes"); code != 0 {
		t.Fatalf("change to the older release: code %d, stderr %q", code, errOut)
	}
	if got := skippedRelease(); got != "v0.2.0" {
		t.Fatalf("skipped %q, want v0.2.0", got)
	}
	version = "v0.1.5" // the older release now runs
	before := steps(t, exe)
	code, out, _ := run(t, "update", "--yes")
	if code != 0 || !strings.Contains(out, "v0.2.0 is skipped") || !strings.Contains(out, "--version v0.2.0") || steps(t, exe) != before {
		t.Fatalf("update offers the left release: code %d, output %q", code, out)
	}
	code, out, _ = run(t, "--output", "json", "update", "--check")
	if got := jsonOf(t, out); code != 0 || got["skipped"] != "v0.2.0" || got["update_available"] != false {
		t.Fatalf("check: code %d, output %q", code, out)
	}
}

// TestInterfaceDoesNotOfferTheLeftRelease is what the start of the interface and its update command see.
func TestInterfaceDoesNotOfferTheLeftRelease(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.5", signer, signer, "v0.2.0", "v0.1.5")
	if err := rememberLeft("v0.2.0", "v0.1.5"); err != nil {
		t.Fatal(err)
	}
	if got, err := NewerRelease()(context.Background()); err != nil || got != "" {
		t.Errorf("the start offers %q, %v", got, err)
	}
	if r, err := Update()(t.Context()); err != nil || r.Version != "" || r.Skipped != "v0.2.0" {
		t.Errorf("the interface offers %+v, %v", r, err)
	}
}

// TestNewerReleaseIsOfferedAndTheLeftOneStaysInstallable continues where a release is skipped.
func TestNewerReleaseIsOfferedAndTheLeftOneStaysInstallable(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.5", signer, signer, "v0.2.1", "v0.2.0", "v0.1.5")
	// v0.2.0 was left for v0.1.5 by the program that is running now.
	if err := rememberLeft("v0.2.0", "v0.1.5"); err != nil {
		t.Fatal(err)
	}
	if got := skippedRelease(); got != "v0.2.0" {
		t.Fatalf("skipped %q, want v0.2.0", got)
	}
	if got, err := NewerRelease()(context.Background()); err != nil || got != "v0.2.1" {
		t.Errorf("a newer release is offered as %q, %v", got, err)
	}
	if code, _, errOut := run(t, "update", "--version", "v0.2.0", "--yes"); code != 0 {
		t.Fatalf("explicit choice of the left release: code %d, stderr %q", code, errOut)
	}
	if got := skippedRelease(); got != "" {
		t.Errorf("skipped %q after going back to it", got)
	}
}

func TestFailedInstallSkipsNothing(t *testing.T) {
	updateEnv(t, "v0.2.0", releasetest.NewSigner(t), releasetest.NewSigner(t), "v0.2.0", "v0.1.5")
	if code, _, _ := run(t, "update", "--version", "v0.1.5", "--yes"); code == 0 {
		t.Fatal("an untrusted release was installed")
	}
	if got := skippedRelease(); got != "" {
		t.Errorf("skipped %q although nothing changed", got)
	}
}

// TestInterfaceRemembersTheReleaseLeft is the way of the interface: the change it installs skips like the command.
func TestInterfaceRemembersTheReleaseLeft(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.2.0", signer, signer, "v0.2.0", "v0.1.5")
	list, err := ChangeVersion()(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	change, err := list.Choose(t.Context(), "v0.1.5")
	if err != nil || !change.Older || change.Install == nil {
		t.Fatalf("%+v, %v", change, err)
	}
	if unfinished, err := change.Install(t.Context()); unfinished != nil || err != nil {
		t.Fatal(unfinished, err)
	}
	if got := skippedRelease(); got != "v0.2.0" {
		t.Errorf("skipped %q, want v0.2.0", got)
	}
}
