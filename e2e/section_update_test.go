package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// sectionUpdate installs and updates qfiles on the test machine itself.
func sectionUpdate(t *testing.T, s *scenario) {
	if out, err := newClient(t, nil).run(t, "", s.qfiles, "update", "--yes"); err == nil || !strings.Contains(err.Error(), "development build") {
		t.Errorf("update in a development build: %q, %v", out, err)
	}
	dir := buildReleases(t)
	if runtime.GOOS != "windows" { // where the installer is another one, see installInHome
		out, err := newClient(t, nil).run(t, "", "/bin/sh", "update.sh", dir)
		t.Log(out)
		if err != nil {
			t.Fatal(err)
		}
	}
	updateInside(t, dir)
	channelInside(t, dir)
}

// updateInside updates qfiles from its own interface, which goes on working.
func updateInside(t *testing.T, dir string) {
	t.Helper()
	c := newClient(t, nil)
	qfiles := installInHome(t, c, dir, "v0.1.0")
	start := func(key string) *terminal {
		term := c.start(t, releaseServer(dir), "serve", filepath.Join(dir, key), "v0.1.1="+filepath.Join(dir, "v0.1.1"),
			"--", qfiles, filepath.Join(c.home, "work"))
		term.waitFor("→ v0.1.1")
		term.send("U")
		term.answer("Update qfiles from v0.1.0 to v0.1.1?", "y")
		return term
	}
	term := start("foreign")
	// A key right behind escape would read as one with alt, so the screen has to come back first.
	term.answer("The update failed.", "\x1b")
	term.waitNext("→ v0.1.1")
	term.send("q")
	term.exit(0)
	isVersion(t, qfiles, "v0.1.0")

	term = start("trusted")
	term.answer("is installed and runs from the next start on", "\x1b")
	term.waitNext("inner")
	term.send("\x1b[H\r") // the first folder, inner
	term.waitFor("This folder is empty.")
	term.send("q")
	term.exit(0)
	updated(t, c, qfiles, "v0.1.1")
	changeVersionInside(t, c, dir, qfiles)
}

// changeVersionInside goes from v0.1.1 to the older v0.1.0 from the interface, runs it, and goes to a newer release.
// The release left behind is not offered on the way.
func changeVersionInside(t *testing.T, c *client, dir, qfiles string) {
	t.Helper()
	start := func(releases ...string) *terminal {
		args := []string{"serve", filepath.Join(dir, "trusted")}
		for _, v := range releases {
			args = append(args, v+"="+filepath.Join(dir, v))
		}
		args = append(args, "--", qfiles, filepath.Join(c.home, "work"))
		term := c.start(t, releaseServer(dir), args...)
		term.waitFor("inner")
		return term
	}

	term := start("v0.1.1", "v0.1.0")
	term.send(":")
	term.waitNext("ommand")
	term.send("change version\r")
	term.waitNext("installed") // the list is filled
	term.send("\x1b[B\r")      // from the installed v0.1.1 to v0.1.0
	term.answer("Change qfiles from v0.1.1 to v0.1.0?", "y")
	term.answer("is installed and runs from the next start on", "\x1b")
	term.waitNext("inner")
	term.send("q")
	term.exit(0)
	updated(t, c, qfiles, "v0.1.0")

	// v0.1.0 runs, and v0.1.1 is not offered again.
	term = start("v0.1.1", "v0.1.0")
	term.send("U")
	term.waitToast("v0.1.1 is skipped")
	term.send("q")
	term.exit(0)

	term = start("v0.1.2", "v0.1.1", "v0.1.0")
	term.waitNext("→ v0.1.2")
	term.send("U")
	term.answer("Update qfiles from v0.1.0 to v0.1.2?", "y")
	term.answer("is installed and runs from the next start on", "\x1b")
	term.waitNext("inner")
	term.send("q")
	term.exit(0)
	updated(t, c, qfiles, "v0.1.2")
}

// channelInside follows the update channel of the device: a release candidate comes only after it was chosen in
// the settings, and going back to stable keeps the installed candidate.
func channelInside(t *testing.T, dir string) {
	t.Helper()
	c := newClient(t, nil)
	qfiles := installInHome(t, c, dir, "v0.1.2")
	served := []string{"serve", filepath.Join(dir, "trusted"), "v0.1.3-rc.1=" + filepath.Join(dir, "v0.1.3-rc.1"),
		"v0.1.2=" + filepath.Join(dir, "v0.1.2"), "--", qfiles}
	check := func(want string) {
		t.Helper()
		args := append(slices.Clone(served), "update", "--check")
		out, err := c.run(t, "", releaseServer(dir), args...)
		if err != nil || !strings.Contains(out, want) {
			t.Fatalf("update --check: %q, %v, want %q", out, err, want)
		}
	}
	start := func() *terminal {
		args := append(slices.Clone(served), filepath.Join(c.home, "work"))
		term := c.start(t, releaseServer(dir), args...)
		term.waitFor("inner")
		return term
	}
	check("qfiles v0.1.2 is up to date")
	term := start()
	term.send("U")
	term.waitToast("v0.1.2 is up to date")
	chooseChannel(t, term, "\x1b[B")

	check("can be updated to v0.1.3-rc.1 (release candidate)")
	term = start()
	term.waitFor("→ v0.1.3-rc.1 (release candidate)")
	term.send("U")
	term.answer("to v0.1.3-rc.1 (release", "y")
	term.answer("is installed", "\x1b")
	term.waitNext("inner")
	chooseChannel(t, term, "\x1b[A")

	check("qfiles v0.1.3-rc.1 is up to date")
	term = start()
	term.send("U")
	term.waitToast("v0.1.3-rc.1 is up to date")
	term.send("q")
	term.exit(0)
	updated(t, c, qfiles, "v0.1.3-rc.1")
	// Windows keeps what was running beside the program, until a later start.
	testwait.Until(t, stepTimeout, "the older programs to go", func() bool {
		mustRun(t, "", qfiles, "update", "links")
		left, err := os.ReadDir(filepath.Dir(qfiles))
		return err == nil && len(left) == 3
	})
}

func isVersion(t *testing.T, qfiles, want string) {
	t.Helper()
	if got := mustRun(t, "", qfiles, "version"); strings.TrimSpace(got) != "qfiles "+want {
		t.Fatalf("version is %q, want %s", got, want)
	}
}

// updated is isVersion after an update, which makes the short names. They lead to the new program and start its snippets.
func updated(t *testing.T, c *client, qfiles, want string) {
	t.Helper()
	isVersion(t, qfiles, want)
	program, err := os.Stat(qfiles)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"qsn", "qsnip"} {
		short := filepath.Join(filepath.Dir(qfiles), programFile(name))
		if got, err := os.Stat(short); err != nil || !os.SameFile(got, program) {
			t.Fatalf("%s does not lead to qfiles %s: %v", name, want, err)
		}
		if out, err := c.run(t, "", short); err == nil || !strings.Contains(err.Error(), "qfiles snip needs a terminal") {
			t.Fatalf("%s: %q, %v", name, out, err)
		}
	}
}

// chooseChannel takes the other channel in the settings, whose last field it is, with key as the step in its list,
// and quits.
func chooseChannel(t *testing.T, term *terminal, key string) {
	t.Helper()
	term.send(":")
	term.waitNext("ommand")
	term.send("settings\r")
	term.waitFor("Folder for clones") // a field with the same name on every system
	term.send("\x1b[Z")               // back from the first field is the last one
	term.waitFor("This device only.")
	term.send("\r" + key + "\r")
	term.send(keySave)
	term.waitToast("Settings saved.")
	term.send("q")
	term.exit(0)
}

// installInHome puts a release of dir where the installer would, beside a folder to open. On Windows the installer does it.
func installInHome(t *testing.T, c *client, dir, version string) string {
	t.Helper()
	qfiles := filepath.Join(c.home, "bin", programFile("qfiles"))
	if err := os.MkdirAll(filepath.Join(c.home, "work", "inner"), 0o700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		installScript(t, c, dir, version)
		return qfiles
	}
	program, err := os.ReadFile(filepath.Join(dir, version))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(qfiles), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, qfiles, string(program), 0o700)
	return qfiles
}

// installScript runs the installer for Windows with the home of the client as its folder.
func installScript(t *testing.T, c *client, dir, version string) {
	t.Helper()
	// PowerShell needs more of the environment than a client has. Without the last two the installer would change the
	// account that runs the test.
	env := append(os.Environ(), c.env...)
	env = append(env, "LOCALAPPDATA="+c.home, "QFILES_VERSION=", "QFILES_INSTALL_PREFIX="+c.home,
		"QFILES_INSTALL_USER_PATH_FILE="+filepath.Join(c.home, "user-path"))
	out, err := runWithin(t, time.Minute, env, "", releaseServer(dir), "serve", filepath.Join(dir, "trusted"), version+"="+filepath.Join(dir, version),
		"--", "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "irm $env:QFILES_INSTALL_BASE_URL/download/"+version+"/install.ps1 | iex")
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

// releaseServer is the program fakerelease in the folder of buildReleases.
func releaseServer(dir string) string { return filepath.Join(dir, programFile("fakerelease")) }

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
	build(programFile("fakerelease"), module+"/e2e/fakerelease", "")
	key := strings.TrimSpace(mustRun(t, "", releaseServer(dir), "key", filepath.Join(dir, "trusted")))
	mustRun(t, "", releaseServer(dir), "key", filepath.Join(dir, "foreign"))
	for _, v := range []string{"v0.1.0", "v0.1.1", "v0.1.2", "v0.1.3-rc.1"} {
		build(v, module, "-X "+module+"/internal/cli.version="+v+" -X '"+module+"/internal/release.testKey="+key+"'")
	}
	return dir
}
