package cli

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

func chooseChannel(t *testing.T, channel string) {
	t.Helper()
	file, err := openUpdates()
	if err == nil {
		err = file.Update(func(u *store.Updates) error { u.Channel = channel; return nil })
	}
	if err != nil {
		t.Fatal(err)
	}
}

// TestEverySearchFollowsTheChannel chooses the channel after the searches were made, as the settings do in a running
// interface.
func TestEverySearchFollowsTheChannel(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.0", signer, signer, "v0.2.0-rc.1", "v0.1.1")
	newer, update := NewerRelease(), Update()
	for _, c := range []struct{ channel, want string }{
		{"", "v0.1.1"}, {"nightly", "v0.1.1"}, {store.ChannelReleaseCandidate, "v0.2.0-rc.1"}, {store.ChannelStable, "v0.1.1"},
	} {
		chooseChannel(t, c.channel)
		if got, err := newer(context.Background()); err != nil || got != c.want {
			t.Errorf("channel %q: hint %q, %v, want %q", c.channel, got, err, c.want)
		}
		if r, err := update(t.Context()); err != nil || r.Version != c.want {
			t.Errorf("channel %q: update %+v, %v, want %q", c.channel, r, err, c.want)
		}
	}
	file, err := openUpdates()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file.Path(), []byte("[: broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := newer(context.Background()); err != nil || got != "v0.1.1" || steps(t, exe) != "" {
		t.Errorf("unreadable file: hint %q, %v", got, err)
	}
}

func TestReleaseCandidateIsNamed(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.1.0", signer, signer, "v0.2.0-rc.1", "v0.1.1")
	chooseChannel(t, store.ChannelReleaseCandidate)
	code, out, errOut := run(t, "update", "--check")
	if code != 0 || out != "qfiles v0.1.0 can be updated to v0.2.0-rc.1 (release candidate)\n" {
		t.Fatalf("code %d, output %q, stderr %q", code, out, errOut)
	}
	var got map[string]any
	if _, out, _ = run(t, "--output", "json", "update", "--check"); json.Unmarshal([]byte(out), &got) != nil ||
		got["version"] != "v0.2.0-rc.1" || got["release_candidate"] != true {
		t.Errorf("output %q", out)
	}
	code, out, errOut = run(t, "update", "--yes")
	if code != 0 || !strings.Contains(out, "to v0.2.0-rc.1 (release candidate)") || steps(t, exe) == "" {
		t.Fatalf("code %d, output %q, stderr %q", code, out, errOut)
	}
}

func TestBackToStableNeverGoesOlder(t *testing.T) {
	signer := releasetest.NewSigner(t)
	exe := updateEnv(t, "v0.2.0-rc.1", signer, signer, "v0.2.0-rc.1", "v0.1.1")
	chooseChannel(t, store.ChannelStable)
	if got, err := NewerRelease()(context.Background()); err != nil || got != "" {
		t.Errorf("hint %q, %v", got, err)
	}
	if code, out, errOut := run(t, "update", "--yes"); code != 0 || !strings.Contains(out, "up to date") || steps(t, exe) != "" {
		t.Errorf("code %d, output %q, stderr %q", code, out, errOut)
	}
}

func TestSkippedReleaseCandidateStaysSkipped(t *testing.T) {
	signer := releasetest.NewSigner(t)
	updateEnv(t, "v0.1.0", signer, signer, "v0.2.0-rc.1", "v0.1.0")
	chooseChannel(t, store.ChannelReleaseCandidate)
	if err := rememberLeft("v0.2.0-rc.1", "v0.1.0"); err != nil {
		t.Fatal(err)
	}
	if u := loadUpdates(); !u.ReleaseCandidates() || u.Skipped != "v0.2.0-rc.1" {
		t.Fatalf("remembered %+v", u)
	}
	if got, err := NewerRelease()(context.Background()); err != nil || got != "" {
		t.Errorf("hint %q, %v", got, err)
	}
	if _, out, _ := run(t, "update", "--check"); !strings.Contains(out, "v0.2.0-rc.1 (release candidate) is skipped") {
		t.Errorf("output %q", out)
	}
}
