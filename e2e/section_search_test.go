package e2e

import (
	"strings"
	"testing"
)

// searchTree makes the folder $1/w with difficult names, a circle of links and a repository.
const searchTree = `set -eu
mkdir -p "$1/w/some folder" "$1/w/node_modules" "$1/w/repo/build" && cd "$1/w"
ln -s .. "some folder/up"; : >"some folder/größe needle-one.txt"; : >"$(printf 'line\nbreak')"
: >node_modules/needle-dependency.js; cd repo; git init -q; echo build/ >.gitignore; : >build/needle-built.o; : >main.go`

// searchIn finds a file below the place at the terminal and opens its folder.
func searchIn(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	if _, err := p.sh(searchTree, p.dir); err != nil {
		t.Fatal(err)
	}
	term := c.start(t, s.qfiles, p.at+"/w")
	term.waitFor("some folder/")
	term.send("fneedle")
	term.waitFor("needle-one.txt")
	// Back in the list, the folder shows with the mark on the file.
	term.send("\tO")
	term.waitFor("rw-")
	term.send("q")
	term.exit(0)
	if strings.Contains(term.term.Output(), "needle-dependency") {
		t.Error("the search shows what is in node_modules")
	}
}

func sectionSearch(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	searchIn(t, c, s, localPlace(t, c, c.home))
}

// sectionSearchHosts finds files on every host with the find and git there.
func sectionSearchHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) { searchIn(t, c, s, hostPlace(t, h, "/home/"+userPassword)) })
	}
}
