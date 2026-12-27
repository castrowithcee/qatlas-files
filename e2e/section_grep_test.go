package e2e

import "testing"

// grepTree makes the folder $1/w with a match far down in a large file, text that a shell would read, and files that a
// search leaves out.
const grepTree = `set -eu
mkdir -p "$1/w/a" "$1/w/some folder" "$1/w/node_modules" && cd "$1/w"
seq 200000 >"some folder/large.log"; echo 'BEFORE needle-far BEHIND' >>"some folder/large.log"; seq 300 >>"some folder/large.log"
cat >"some folder/-e größe" <<'END'
-x $(touch owned) "Größe" ACCEPTED
END
echo needle-far >node_modules/dependency.js; printf 'needle-far\0' >binary; ln -s .. "some folder/up"`

// grepIn finds text in the files below the place at the terminal.
func grepIn(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	if _, err := p.sh(grepTree, p.dir); err != nil {
		t.Fatal(err)
	}
	term := c.start(t, s.qfiles, p.at+"/w")
	term.waitFor("some folder/")
	term.send("E")
	term.waitFor("Find text in files")
	term.send("needle-far\r")
	// The match itself has a colour of its own, so only the rest comes in one piece.
	term.waitNext(" BEHIND")
	term.send("\r")
	term.waitNext("follow") // the action bar of the viewer, which is drawn before the text
	term.waitNext("199999")
	term.send("q")
	term.exit(0)

	term = c.start(t, s.qfiles, p.at+"/w")
	term.waitFor("some folder/")
	term.send("E")
	term.waitFor("Find text in files")
	term.send("-x $(touch owned) \"größe\"\r")
	term.waitFor("ACCEPTED")
	term.send("q")
	term.exit(0)
	if _, err := p.sh(`cd "$1/w" && test ! -e owned && test ! -e "some folder/owned" && test ! -e ../owned`, p.dir); err != nil {
		t.Error("the text of a search has run as a command")
	}
}

func sectionGrep(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	grepIn(t, c, s, localPlace(t, c, c.home))
}

// sectionGrepHosts searches with what every host has. Only one of them has rg.
func sectionGrepHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			p := hostPlace(t, h, "/home/"+userPassword)
			if _, err := p.sh("command -v rg", p.dir); (err == nil) != (h.name == "debian") {
				t.Fatalf("rg on this host: %v", err)
			}
			grepIn(t, c, s, p)
		})
	}
}
