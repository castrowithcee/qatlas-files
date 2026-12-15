package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sectionUpdate installs and updates qfiles on the test machine itself.
func sectionUpdate(t *testing.T, s *scenario) {
	if out, err := newClient(t, nil).run(t, "", s.qfiles, "update", "--yes"); err == nil || !strings.Contains(err.Error(), "development build") {
		t.Errorf("update in a development build: %q, %v", out, err)
	}
	out, err := newClient(t, nil).run(t, "", "/bin/sh", "update.sh", buildReleases(t))
	t.Log(out)
	if err != nil {
		t.Fatal(err)
	}
}

// sectionUpdateHosts does the same on every host, as a user without sudo.
func sectionUpdateHosts(t *testing.T, s *scenario) {
	dir := buildReleases(t)
	script, err := os.ReadFile("update.sh")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "update.sh"), string(script), 0o600)
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			mustRun(t, "", "docker", "cp", dir, h.container+":/srv/releases")
			mustRun(t, "", "docker", "exec", h.container, "chown", "-R", userPlain, "/srv/releases")
			out, err := c.run(t, "", sshOf(c), "-o", "BatchMode=yes", userPlain+"@"+h.name,
				"sh /srv/releases/update.sh /srv/releases")
			t.Log(out)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// buildReleases makes the folder update.sh takes. Only programs built this way trust a test key and take their
// release server from the environment.
func buildReleases(t *testing.T) string {
	t.Helper()
	const module = "github.com/castrowithcee/qatlas-files"
	dir := t.TempDir()
	build := func(name, pkg, ldflags string) {
		t.Helper()
		env := append(os.Environ(), "CGO_ENABLED=0")
		if _, err := runWithin(t, 5*time.Minute, env, "", "go", "build", "-ldflags", ldflags, "-o", filepath.Join(dir, name), pkg); err != nil {
			t.Fatal(err)
		}
	}
	build("fakerelease", module+"/e2e/fakerelease", "")
	key := strings.TrimSpace(mustRun(t, "", filepath.Join(dir, "fakerelease"), "key", filepath.Join(dir, "trusted")))
	mustRun(t, "", filepath.Join(dir, "fakerelease"), "key", filepath.Join(dir, "foreign"))
	for _, v := range []string{"v0.1.0", "v0.1.1"} {
		build(v, module, "-X "+module+"/internal/cli.version="+v+" -X '"+module+"/internal/release.testKey="+key+"'")
	}
	return dir
}
