package e2e

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// makeTree fills the folder $1/tree with 2,000 files in 40 folders, links and a few special cases. The shell on Windows
// is slow, so there are 200 files there, and it makes no link that leads nowhere.
const makeTree = `set -eu
mkdir -p "$1/tree" && cd "$1/tree"
d=0; while [ $d -lt 40 ]; do mkdir "folder $d"; d=$((d+1)); done
n=2000; [ -z "${MSYS-}" ] || n=200
i=0; while [ $i -lt $n ]; do echo "content of $i" >"folder $((i%40))/file-$i.txt"; i=$((i+1)); done
ln -s "../folder 1/file-1.txt" "folder 2/link"; [ -n "${MSYS-}" ] || ln -s /nowhere broken
mkdir empty; : >nothing; head -c 5000000 /dev/zero | tr '\0' x >"größe.bin"
echo 'exit 0' >run.sh; chmod 750 run.sh; chmod 700 "folder 3"
: >old; touch -t 202601020304 nothing "folder 4"; touch -t 202601020305 old`

// listTree describes everything below the folder $1 with content, links, rights and what is as old as makeTree made it.
const listTree = `cd "$1" 2>/dev/null || exit 0
find . -type f -exec cksum {} + | LC_ALL=C sort
find . -type l -exec sh -c 'for l; do echo "$l $(readlink "$l")"; done' sh {} + | LC_ALL=C sort
find . ! -type l -exec ls -ld {} + | while read -r mode _; do echo "$mode" | cut -c1-10; done | LC_ALL=C sort | uniq -c
find . ! -newer old | LC_ALL=C sort`

// place is a folder a section works in, seen through a shell there.
type place struct {
	// at is the folder as qfiles takes it, and dir as the shell does.
	at, dir string
	sh      func(script, dir string) (string, error)
}

func (p place) tree(t *testing.T) string {
	t.Helper()
	out, err := p.sh(listTree, filepath.Join(p.dir, "tree"))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// localPlace is a new folder of the test on this device.
func localPlace(t *testing.T, c *client, parent string) place {
	t.Helper()
	dir, err := os.MkdirTemp(parent, "qf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return place{at: dir, dir: dir, sh: func(script, dir string) (string, error) { return c.sh(t, script, dir) }}
}

// transfer brings the tree from one place to another at the terminal, key being "c" to copy or "x" to move.
func transfer(t *testing.T, c *client, s *scenario, from, to place, key string) {
	t.Helper()
	if _, err := from.sh(makeTree, from.dir); err != nil {
		t.Fatal(err)
	}
	// Its name on the screen says that qfiles is there.
	if _, err := to.sh(`: >"$1/arrived"`, to.dir); err != nil {
		t.Fatal(err)
	}
	want := from.tree(t)
	term := c.start(t, s.qfiles, from.at)
	term.waitFor("tree/")
	term.send(key + "g\x15" + to.at + "\r")
	term.waitFor("arrived")
	began := time.Now()
	term.send("v")
	var got string
	testwait.Until(t, 4*stepTimeout, "the tree at "+to.at, func() bool { got = to.tree(t); return got == want })
	t.Logf("%s to %s took %v", from.at, to.at, time.Since(began).Round(time.Millisecond))
	if key == "x" {
		testwait.Until(t, 4*stepTimeout, "the end of the source", func() bool { return from.tree(t) == "" })
	} else if from.tree(t) != want {
		t.Error("the copy changed its source")
	}
	// Quitting asks nothing once the job has ended.
	testwait.Until(t, stepTimeout, "the end of the job", func() bool {
		left, err := to.sh(`find "$1" -name '.qfiles-*'`, to.dir)
		return err == nil && left == ""
	})
	term.waitToast("Done")
	term.send("q")
	term.exit(0)
}

// sectionCopy proves that a tree is the same after a copy and a move on this device.
func sectionCopy(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	transfer(t, c, s, localPlace(t, c, c.home), localPlace(t, c, c.home), "c")
	if runtime.GOOS == "linux" {
		// A file system of its own, so that the move has to copy.
		transfer(t, c, s, localPlace(t, c, c.home), localPlace(t, c, "/dev/shm"), "x")
	}
	transfer(t, c, s, localPlace(t, c, c.home), localPlace(t, c, c.home), "x")
	p := localPlace(t, c, c.home)
	p.run(t, makeTwin)
	duplicate(t, c.start(t, s.qfiles, p.at), "", func() (string, error) { return p.sh(seeTwin, p.dir) })
}

// makeTwin makes a folder to duplicate, and seeTwin shows what is in its copy.
const (
	makeTwin = `mkdir twin && echo "one of two" >twin/file && ln -s file twin/link`
	seeTwin  = `cd "$1/twin (2)" 2>/dev/null && cat file && readlink link || true`
)

// duplicate duplicates the folder twin, the only entry on the screen of term. question is what qfiles asks before
// that, "" for nothing, and password the answer.
func duplicate(t *testing.T, term *terminal, question string, see func() (string, error), password ...string) {
	t.Helper()
	term.waitFor("twin/")
	term.send("C")
	if question != "" {
		term.answer(question, password[0]+"\r")
	}
	testwait.Until(t, stepTimeout, "the copy", func() bool { got, err := see(); return err == nil && got == "one of two\nfile\n" })
	term.waitFor("twin (2)/")
	term.send("q")
	term.exit(0)
}

// duplicateWithSudo duplicates in a folder of root, from here and by qfiles on the host itself.
func (h *host) duplicateWithSudo(t *testing.T, c *client, s *scenario) {
	t.Helper()
	docker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, "", "docker", "cp", s.qfiles, h.container+":/e2e/qfiles-copy")
	for _, inside := range []bool{false, true} {
		dir := strings.TrimSpace(h.asRoot(t, "sh", "-c", `d=$(mktemp -d /srv/qf.XXXXXX); chmod 755 "$d"; cd "$d"; `+makeTwin+`; echo "$d"`))
		t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
		at, name := h.name+":"+dir, h.name
		var term *terminal
		if inside {
			name = "this device"
			term = c.start(t, docker, "exec", "--interactive", "--tty", "--user", userPassword, "--env", "TERM=xterm-256color", "--env", "LANG=C.UTF-8",
				"--env", "HOME=/home/"+userPassword, h.container, "/e2e/qfiles-copy", dir)
		} else {
			term = c.start(t, s.qfiles, at)
		}
		duplicate(t, term, "Your password for sudo on "+name, func() (string, error) { return h.asRoot(t, "sh", "-c", seeTwin, "sh", dir), nil }, s.hosts.password)
	}
}

// hostPlace is a new folder of the test on a host.
func hostPlace(t *testing.T, h *host, parent string) place {
	t.Helper()
	sh := func(script, dir string) (string, error) {
		return runCommand(t, nil, "", "docker", "exec", "--user", userPassword, h.container, "sh", "-c", script, "sh", dir)
	}
	out, err := sh(`mktemp -d "$1/qf.XXXXXX"`, parent)
	if err != nil {
		t.Fatal(err)
	}
	dir := strings.TrimSpace(out)
	t.Cleanup(func() {
		if _, err := sh(`rm -r "$1"`, dir); err != nil {
			t.Error(err)
		}
	})
	return place{at: h.name + ":" + dir, dir: dir, sh: sh}
}

// sectionCopyHosts proves the same between two hosts, between a host and this device, and within a host.
func sectionCopyHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	home := "/home/" + userPassword
	for i, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			next := s.hosts.all[(i+1)%len(s.hosts.all)]
			transfer(t, c, s, hostPlace(t, h, home), hostPlace(t, next, home), "c")
			transfer(t, c, s, hostPlace(t, h, home), hostPlace(t, next, home), "x")
			transfer(t, c, s, hostPlace(t, h, home), hostPlace(t, h, home), "c")
			// A file system of its own, so that the move has to copy.
			transfer(t, c, s, hostPlace(t, h, home), hostPlace(t, h, "/dev/shm"), "x")
			p := hostPlace(t, h, home)
			p.run(t, makeTwin)
			duplicate(t, c.start(t, s.qfiles, p.at), "", func() (string, error) { return p.sh(seeTwin, p.dir) })
			h.duplicateWithSudo(t, c, s)
		})
	}
	first := s.hosts.all[0]
	transfer(t, c, s, localPlace(t, c, c.home), hostPlace(t, first, home), "c")
	transfer(t, c, s, hostPlace(t, first, home), localPlace(t, c, c.home), "x")
}
