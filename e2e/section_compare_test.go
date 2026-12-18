package e2e

import "testing"

// sectionCompare compares a file of this device with one on each host, side by side in two folders.
func sectionCompare(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			here, there := localPlace(t, c, c.home), hostPlace(t, h, "/home/"+userPassword)
			here.run(t, `{ seq 500; echo OLDLINE; seq 500; } >alfa`)
			there.run(t, `{ seq 500; echo NEWLINE; seq 500; } >zulu`)
			term := c.start(t, s.qfiles, here.at)
			term.waitFor("alfa")
			// The second folder begins at the same place and goes to the host.
			term.send("D\tg\x15" + there.at + "\r")
			term.waitNext("zulu")
			term.send("=")
			term.waitNext("OLDLINE")
			term.waitNext("NEWLINE")
			term.send("q")
			term.exit(0)
		})
	}
}
