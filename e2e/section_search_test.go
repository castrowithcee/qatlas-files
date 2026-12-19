package e2e

import (
	"strings"
	"testing"
)

// searchTree makes the folder $1/w with difficult names, a circle of links and a repository. Its first folder is empty,
// so that the preview of the folder tab shows no name the search is about.
const searchTree = `set -eu
mkdir -p "$1/w/a" "$1/w/some folder" "$1/w/node_modules" "$1/w/repo/build" && cd "$1/w"
ln -s .. "some folder/up"; : >"some folder/größe needle-one.txt"; [ -n "${MSYS-}" ] || : >"$(printf 'line\nbreak')"
: >node_modules/needle-dependency.js; cd repo; git init -q; echo build/ >.gitignore; : >build/needle-built.o; : >main.go`

// searchIn finds a file below the place at the terminal and opens its folder.
func searchIn(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	if _, err := p.sh(searchTree, p.dir); err != nil {
		t.Fatal(err)
	}
	term := c.start(t, s.qfiles, p.at+"/w")
	term.waitFor("some folder/")
	term.send("Sneedle")
	// The matching letters have a colour of their own, so only the rest comes in one piece.
	term.waitFor("-one.txt")
	term.send("\tq")
	term.exit(0)
	if strings.Contains(term.term.Output(), "needle-dependency") {
		t.Error("the search shows what is in node_modules")
	}

	// What Git ignores shows until Git has said so. Only one file matches this query, so its result never changes.
	term = c.start(t, s.qfiles, p.at+"/w")
	term.waitFor("some folder/")
	term.send("Sneedle-one")
	term.waitFor(".txt")
	// In its folder the file stands beside the link, whose target no search shows.
	term.send("\tO")
	term.waitFor("up -> ..")
	term.send("q")
	term.exit(0)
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
