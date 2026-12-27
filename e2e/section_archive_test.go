package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// formats are the endings in the order of the form, with what unpacks the file packed in the folder $1.
var formats = []struct{ ending, unpack string }{
	{"zip", `cd "$1" && LC_ALL=C.UTF-8 unzip -q packed`},
	{"tar.gz", `cd "$1" && gzip -dc packed | tar -xf -`},
	{"tar.zst", `cd "$1" && zstd -dc <packed | tar -xf -`},
}

// packed packs the folder tree of p in each format with a new client, unpacks it again beside it, and hands each archive
// to check.
func packed(t *testing.T, c *client, s *scenario, p place, check func(name, unpack string)) {
	t.Helper()
	want := p.tree(t)
	for i, f := range formats {
		name := "tree." + f.ending
		term := c.start(t, s.qfiles, p.at)
		term.waitFor("tree/")
		term.send("M")
		term.waitFor("Make an archive")
		if i > 0 {
			term.send("\t\r\x1b[B\r") // the next format in the list; the form begins with that of the last time
		}
		term.send(keySave)
		testwait.Until(t, 4*stepTimeout, name, func() bool { _, err := p.sh(`test -e "$1/`+name+`"`, p.dir); return err == nil })
		term.waitPacked()
		term.send("X")
		term.waitFor("Done: extract " + name)
		term.send("q")
		term.exit(0)
		if got, err := p.sh(listTree, p.dir+"/tree (2)/tree"); err != nil || got != want {
			t.Errorf("%s became\n%s\nwant\n%s, %v", name, got, want, err)
		}
		p.run(t, `rm -r "$1/tree (2)"`)
		check(name, f.unpack)
		if left, err := p.sh(`find "$1" -name '.qfiles-*' -o -name 'zi??????'`, p.dir); err != nil || left != "" {
			t.Errorf("beside %s there is %q, %v", name, left, err)
		}
		p.run(t, `rm "$1/`+name+`"`)
	}
}

// waitPacked waits until the new archive is the selected entry, which comes apart from the message. Only the preview of
// a file says "Size", that of the packed folder does not.
func (p *terminal) waitPacked() {
	p.t.Helper()
	p.waitFor("Done: pack")
	p.waitFor("Size")
}

// takeFirst remembers the first entry of a folder to copy once it shows. Its name may be on the screen from before.
func (p *terminal) takeFirst() {
	p.t.Helper()
	for range 30 {
		p.send("c")
		if p.term.WaitForText(testwait.Scaled(time.Second), "copies it" /* the toast wraps the rest */) == nil {
			return
		}
	}
	p.t.Fatalf("nothing to copy shows\n%q", p.term.Output())
}

// browsed opens the archive name of p as a folder and copies the tree in it to this device.
func browsed(t *testing.T, c *client, s *scenario, p place, name, want string) {
	t.Helper()
	to := localPlace(t, c, c.home)
	to.run(t, `: >"$1/arrived"`)
	term := c.start(t, s.qfiles, p.at)
	term.waitFor(name)
	term.send("\x1b[F\r")
	term.waitFor("archive, read-only")
	term.takeFirst()
	term.send("g\x15" + to.at + "\r")
	term.waitFor("arrived")
	term.send("v")
	term.waitFor("Done: copy")
	if got := to.tree(t); got != want {
		t.Errorf("%s holds\n%s\nwant\n%s", name, got, want)
	}
	term.send("q")
	term.exit(0)
}

// sectionArchive packs on this device, where qfiles uses no program.
func sectionArchive(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	p := localPlace(t, c, c.home)
	p.run(t, makeTree)
	want := p.tree(t)
	packed(t, c, s, p, func(name, unpack string) {
		browsed(t, c, s, p, name, want)
		for _, program := range []string{"unzip", "zstd"} {
			if !strings.Contains(unpack, program) {
				continue
			}
			if _, err := p.sh("command -v "+program, p.dir); err != nil {
				t.Log("this device has no " + program)
				return
			}
		}
		to := localPlace(t, c, c.home)
		data, err := os.ReadFile(filepath.Join(p.dir, name))
		if err == nil {
			err = os.WriteFile(filepath.Join(to.dir, "packed"), data, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
		want := want
		if runtime.GOOS == "darwin" && strings.HasSuffix(name, ".zip") {
			// The unzip of macOS makes no link that leads out of the folder it unpacks into.
			unpack += " -x tree/broken"
			want = strings.Replace(want, "./broken /nowhere\n", "", 1)
		}
		to.run(t, unpack)
		got := to.tree(t)
		if runtime.GOOS == "darwin" {
			got = strings.ReplaceAll(got, "o\u0308", "ö") // its tar takes accents apart
		}
		if got != want {
			t.Errorf("%s holds\n%s\nwant\n%s", name, got, want)
		}
	})
}

// sectionArchiveHosts packs on every host with its programs and without them, and unpacks on the next one.
func sectionArchiveHosts(t *testing.T, s *scenario) {
	home := "/home/" + userPassword
	for i, h := range s.hosts.all {
		next := s.hosts.all[(i+1)%len(s.hosts.all)]
		for _, programs := range []bool{true, false} {
			name := h.name
			if !programs {
				name += " without programs"
			}
			t.Run(name, func(t *testing.T) {
				if !programs {
					h.asRoot(t, "sh", "-c", `for p in zip unzip zstd gzip; do mv "/usr/bin/$p" "/usr/bin/$p.away"; done`)
					t.Cleanup(func() {
						h.asRoot(t, "sh", "-c", `for p in zip unzip zstd gzip; do mv "/usr/bin/$p.away" "/usr/bin/$p"; done`)
					})
				}
				p := hostPlace(t, h, home)
				p.run(t, makeTree)
				want := p.tree(t)
				c := newClient(t, s.hosts)
				packed(t, c, s, p, func(name, unpack string) {
					if programs { // which make no difference to it
						browsed(t, c, s, p, name, want)
					}
					to := hostPlace(t, next, home)
					mustRun(t, "", "/bin/sh", "-c", `docker exec "$1" cat "$2" | docker exec --interactive --user "$3" "$4" sh -c 'cat >"$1"' sh "$5"`, "sh",
						h.container, p.dir+"/"+name, userPassword, next.container, to.dir+"/packed")
					to.run(t, unpack)
					if got := to.tree(t); got != want {
						t.Errorf("%s holds\n%s\nwant\n%s", name, got, want)
					}
				})
			})
		}
		t.Run(h.name+" with sudo", func(t *testing.T) { h.archiveWithSudo(t, newClient(t, s.hosts), s) })
		t.Run(h.name+" only for root", func(t *testing.T) { h.archiveForRoot(t, newClient(t, s.hosts), s) })
	}
}

// archiveWithSudo packs a file only root may read in a folder of root, and unpacks it there.
func (h *host) archiveWithSudo(t *testing.T, c *client, s *scenario) {
	t.Helper()
	dir := strings.TrimSpace(h.asRoot(t, "sh", "-c", `d=$(mktemp -d /srv/qf.XXXXXX); chmod 755 "$d"; cd "$d"; mkdir box; echo "for root" >box/secret; chmod 600 box/secret; echo "$d"`))
	t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
	term := c.start(t, s.qfiles, h.name+":"+dir)
	term.waitFor("box/")
	term.send("M")
	term.waitFor("Make an archive")
	term.send("\r")
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	see := `cd "$1" && test ! -e box.zip || unzip -p box.zip box/secret`
	testwait.Until(t, 4*stepTimeout, "the archive", func() bool { return h.asRoot(t, "sh", "-c", see, "sh", dir) == "for root\n" })
	term.waitPacked()
	term.send("X")
	term.waitFor("Done: extract")
	term.send("q")
	term.exit(0)
	if got := h.asRoot(t, "sh", "-c", `cat "$1/box (2)/box/secret"; ls -A "$1"`, "sh", dir); got != "for root\nbox\nbox (2)\nbox.zip\n" {
		t.Errorf("the host holds %q", got)
	}
}

// archiveForRoot copies a file out of an archive only root may read.
func (h *host) archiveForRoot(t *testing.T, c *client, s *scenario) {
	t.Helper()
	dir := strings.TrimSpace(h.asRoot(t, "sh", "-c", `d=$(mktemp -d /srv/qf.XXXXXX); chmod 755 "$d"; cd "$d"; echo "for root" >secret; tar -czf box.tar.gz secret; rm secret; chmod 600 box.tar.gz; echo "$d"`))
	t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
	to := localPlace(t, c, c.home)
	to.run(t, `: >"$1/arrived"`)
	term := c.start(t, s.qfiles, h.name+":"+dir)
	term.waitFor("box.tar.gz")
	term.send("\r")
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	term.waitFor("archive, read-only")
	term.takeFirst()
	term.send("g\x15" + to.at + "\r")
	term.waitFor("arrived")
	term.send("v")
	term.waitFor("Done: copy")
	if got, err := to.sh(`cat "$1/secret"`, to.dir); err != nil || got != "for root\n" {
		t.Errorf("the copy holds %q, %v", got, err)
	}
	term.send("q")
	term.exit(0)
}
