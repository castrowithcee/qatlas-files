package e2e

import (
	"context"
	"fmt"
	"os"
	"path"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/trash"
)

// trashTree makes the folder $1/wörk 1 with several rights and times.
const trashTree = `set -eu
mkdir -p "$1/wörk 1/sub" && cd "$1/wörk 1"
echo one >one; chmod 4751 one; echo two >sub/two; chmod 600 sub/two; ln -s ../one sub/link; ln -s /nowhere broken
touch -t 202601020304 one; touch -t 202601020305 sub/two; chmod 750 sub; touch -t 202601020306 sub .`

// describeTree tells content, rights, owner and time of what trashTree made, and nothing where it is gone.
const describeTree = `cd "$1/wörk 1" 2>/dev/null || exit 0
find . -exec ls -ldn {} + | LC_ALL=C sort; find . -type f -exec cksum {} + | LC_ALL=C sort`

// bin is a trash and a place whose entries go there.
type bin struct {
	place
	// path is the trash as the shell of the place knows it, and answer gives qfiles what it asks for after a deletion.
	path   string
	answer func(*terminal)
	// recycled reports whether the Recycle Bin of Windows holds the folder, nil for any other trash.
	recycled func() bool
}

func (b bin) run(t *testing.T, script string) string {
	t.Helper()
	out, err := b.sh(script, b.dir)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// waitTree waits until the place holds want, "" for nothing.
func (b bin) waitTree(t *testing.T, want string) {
	t.Helper()
	testwait.Until(t, stepTimeout, fmt.Sprintf("the folder in %s to be %q", b.at, want), func() bool { return b.run(t, describeTree) == want })
}

// waitTrash waits until the trash holds the folder, or no longer does.
func (b bin) waitTrash(t *testing.T, holds bool) {
	t.Helper()
	if b.recycled != nil {
		testwait.Until(t, stepTimeout, "the Recycle Bin", func() bool { return b.recycled() == holds })
		return
	}
	look := fmt.Sprintf(`[ -d "%[1]s/wörk 1" ] && grep -q '^Path=.*w%%C3%%B6rk%%201$' "%[2]s/wörk 1.trashinfo" && echo true || echo false`, b.files(), b.infos())
	testwait.Until(t, stepTimeout, "the trash "+b.path, func() bool { return b.run(t, look) == fmt.Sprintln(holds) })
}

func (b bin) mac() bool { return strings.HasSuffix(b.path, "/.Trash") }

func (b bin) files() string {
	if b.mac() {
		return b.path
	}
	return b.path + "/files"
}

func (b bin) infos() string {
	if b.mac() {
		return b.path + "/.qfiles-origins"
	}
	return b.path + "/info"
}

// delete starts qfiles and puts the folder into the trash.
func (b bin) delete(t *testing.T, c *client, s *scenario) *terminal {
	t.Helper()
	term := c.start(t, s.qfiles, b.at)
	term.waitNext("wörk 1/")
	term.send("d")
	if b.answer != nil {
		b.answer(term)
	}
	b.waitTree(t, "")
	b.waitTrash(t, true)
	term.waitNext("Done")
	return term
}

// check deletes the folder and brings it back by undo, then from the trash, and then empties the trash.
func (b bin) check(t *testing.T, c *client, s *scenario) {
	t.Helper()
	if b.recycled == nil {
		b.run(t, trashTree)
	} else {
		b.run(t, `mkdir -p "$1/wörk 1/sub" && cd "$1/wörk 1" && echo one >one && echo two >sub/two`)
	}
	want := b.run(t, describeTree)

	term := b.delete(t, c, s)
	term.send("\x1ay")
	b.waitTree(t, want)
	b.waitTrash(t, false)
	term.waitNext("undo:") // the console of Windows does not write "Done" again where it stands
	term.send("q")
	term.exit(0)

	term = b.delete(t, c, s)
	term.send("mt")
	term.waitNext("Lies in")
	term.send("b")
	b.waitTree(t, want)
	b.waitTrash(t, false)
	term.waitNext("store") // of "restore", which shares letters with "delete" before it
	term.send("q")
	term.exit(0)

	term = b.delete(t, c, s)
	term.send("mt")
	term.waitNext("Lies in")
	if b.recycled != nil {
		term.send("dy") // the rest of the Recycle Bin belongs to the user
		b.waitTrash(t, false)
		term.waitNext("The trash is empty.")
	} else {
		term.send("Ey")
		b.waitTrash(t, false)
		term.waitNext("Done")
	}
	term.send("q")
	term.exit(0)
	if b.recycled != nil {
		return
	}
	if got := b.run(t, `ls -A "`+b.files()+`"`); got != "" && !b.mac() {
		t.Errorf("after emptying it the trash holds %q", got)
	}
}

// sectionTrash uses the trash of this device.
func sectionTrash(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	b := bin{place: localPlace(t, c, c.home), path: c.home + "/.local/share/Trash"}
	if runtime.GOOS == "darwin" {
		b.path = c.home + "/.Trash"
	}
	if runtime.GOOS == "windows" {
		if os.Getenv("GITHUB_ACTIONS") != "true" {
			t.Skip("it would use the Recycle Bin of this device")
		}
		b.recycled = func() bool { return len(inRecycleBin(t, b.dir)) > 0 }
		t.Cleanup(func() {
			for _, item := range inRecycleBin(t, b.dir) {
				_ = trash.Delete(context.Background(), local.New(), item)
			}
		})
	}
	b.check(t, c, s)
}

// inRecycleBin are the entries of the Recycle Bin that come from the folder dir.
func inRecycleBin(t *testing.T, dir string) []trash.Item {
	t.Helper()
	ctx, files := context.Background(), local.New()
	from, err := fsys.RealPath(ctx, files, fsys.ParsePath(dir))
	if err != nil {
		t.Fatal(err)
	}
	var items []trash.Item
	bin, err := trash.Open(ctx, files, true)
	if err == nil {
		items, err = bin.List(ctx)
	}
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(items, func(i trash.Item) bool { return path.Dir(i.From) != from })
}

// sectionTrashHosts uses the trash of the user, of another file system and of root on every host.
func sectionTrashHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	home := "/home/" + userPassword
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			mine := bin{place: hostPlace(t, h, home), path: home + "/.local/share/Trash"}
			mine.check(t, c, s)
			if h.name != "rocky" { // it has no package of these tools
				mine.share(t, c, s)
			}
			uid := strings.TrimSpace(h.run(t, "id", "-u"))
			bin{place: hostPlace(t, h, smallDisk), path: smallDisk + "/.Trash-" + uid}.check(t, c, s)
			h.trashOfRoot(t, c, s)
		})
	}
}

// share uses the trash together with another program that keeps to the specification.
func (b bin) share(t *testing.T, c *client, s *scenario) {
	t.Helper()
	b.run(t, trashTree)
	want := b.run(t, describeTree)
	term := b.delete(t, c, s)
	term.send("q")
	term.exit(0)
	if got := b.run(t, "trash-list"); !strings.HasSuffix(got, " "+b.dir+"/wörk 1\n") {
		t.Errorf("trash-list shows %q", got)
	}
	b.run(t, `cd "$1" && echo 0 | trash-restore "$1/wörk 1" >/dev/null`)
	b.waitTree(t, want)

	b.run(t, `trash-put "$1/wörk 1"`)
	term = c.start(t, s.qfiles, b.at)
	term.waitNext("This folder is empty.")
	term.send("mt")
	term.waitNext("Lies in")
	term.send("b")
	b.waitTree(t, want)
	term.waitNext("Done")
	term.send("q")
	term.exit(0)
}

// trashOfRoot deletes what only root may, from a folder everybody may read.
func (h *host) trashOfRoot(t *testing.T, c *client, s *scenario) {
	t.Helper()
	dir := strings.TrimSpace(h.asRoot(t, "mktemp", "-d", "/srv/qf.XXXXXX"))
	h.asRoot(t, "chmod", "755", dir)
	t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
	b := bin{path: "/root/.local/share/Trash", place: place{at: h.name + ":" + dir, dir: dir, sh: func(script, dir string) (string, error) {
		return runCommand(t, nil, "", "docker", "exec", h.container, "sh", "-c", script, "sh", dir)
	}}}
	b.answer = func(term *terminal) { term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r") }
	b.check(t, c, s)
	if got := h.run(t, "ls", "-A", "/home/"+userPassword+"/.local/share/Trash/files"); got != "" {
		t.Errorf("the trash of the user holds %q", got)
	}
}
