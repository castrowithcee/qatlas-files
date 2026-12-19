package e2e

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"runtime"
	"testing"
)

// The file of this section has a name that the programs write in another way. Its text ends with no line break.
const (
	sumText  = "text of the checksum"
	makeText = `printf '%s' '` + sumText + `' >"$1/back\\slash
-n"`
)

// checksumIn computes the checksum of the only file in the folder at. question is what qfiles asks before that, "" for
// nothing, and password the answer.
func checksumIn(t *testing.T, term *terminal, question, password string) {
	t.Helper()
	sum := sha256.Sum256([]byte(sumText))
	want := hex.EncodeToString(sum[:])
	term.waitFor("slash")
	term.send(":")
	term.waitNext("ommand")
	term.send("checksum\r")
	if question != "" {
		term.answer(question, password+"\r")
	}
	term.waitNext(want[:32])
	term.answer(want[32:], "y")
	term.waitNext(base64.StdEncoding.EncodeToString([]byte(want)))
	term.send("q")
	term.exit(0)
}

func sectionChecksum(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	p := localPlace(t, c, c.home)
	if runtime.GOOS == "windows" { // which takes no such name
		p.run(t, `printf '%s' '`+sumText+`' >"$1/slash"`)
	} else {
		p.run(t, makeText)
	}
	checksumIn(t, c.start(t, s.qfiles, p.at), "", "")
}

// sectionChecksumHosts uses the program of each host, then qfiles alone, also for a file only root may read.
func sectionChecksumHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			p := hostPlace(t, h, "/home/"+userPassword)
			p.run(t, makeText)
			checksumIn(t, c.start(t, s.qfiles, p.at), "", "")

			h.asRoot(t, "chown", "-R", "root", p.dir)
			h.asRoot(t, "sh", "-c", `chmod 755 "$1" && chmod 600 "$1"/*`, "sh", p.dir)
			checksumIn(t, c.start(t, s.qfiles, p.at), "Your password for sudo on "+h.name, s.hosts.password)
			h.asRoot(t, "chown", "-R", userPassword, p.dir)

			h.withoutSums(t)
			checksumIn(t, c.start(t, s.qfiles, p.at), "", "")
		})
	}
}

// withoutSums hides the programs for checksums until the end of the test.
func (h *host) withoutSums(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		h.asRoot(t, "sh", "-c", `for f in /usr/bin/*.e2e-hidden; do mv "$f" "${f%.e2e-hidden}"; done`)
	})
	h.asRoot(t, "sh", "-c", `for f in /usr/bin/sha256sum /usr/bin/shasum; do [ ! -e "$f" ] || mv "$f" "$f.e2e-hidden"; done; ! command -v sha256sum && ! command -v shasum`)
}
