package e2e

import "testing"

// sectionCompare compares a file and a folder of this device with those on each host, side by side in two folders.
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
			term.send(" =")
			term.waitNext("OLDLINE")
			term.waitNext("NEWLINE")
			term.send("q")
			term.exit(0)
		})
		t.Run(h.name+" folders", func(t *testing.T) { compareFolders(t, c, s, h) })
	}
}

// compareFolders compares two folders, the one on the host with a part that only root may read.
func compareFolders(t *testing.T, c *client, s *scenario, h *host) {
	const tree = `mkdir sub root && echo same >sub/twin && echo "$1" >sub/edited && echo secret >root/hidden && touch -d 2026-05-17T12:00:00Z sub/*`
	here, there := localPlace(t, c, c.home), hostPlace(t, h, "/home/"+userPassword)
	here.run(t, `set -- old; `+tree+`; echo x >LOCALONLY`)
	there.run(t, `set -- new; `+tree+`; echo x >REMOTEONLY`)
	h.asRoot(t, "sh", "-c", `chown -R root "$1/root" && chmod 700 "$1/root"`, "sh", there.dir)
	defer h.asRoot(t, "chown", "-R", userPassword, there.dir)
	compare := func(password string) *terminal {
		term := c.start(t, s.qfiles, here.at)
		term.waitFor("LOCALONLY")
		term.send("D\tg\x15" + there.at + "\r")
		term.waitNext("REMOTEONLY")
		term.send("=")
		if password == "" {
			term.answer("Your password for sudo on "+h.name, "\x1b")
		} else {
			term.answer("Your password for sudo on "+h.name, password+"\r")
		}
		return term
	}

	term := compare("")
	term.waitNext("Only size and date are compared")
	term.waitNext("not readable")
	term.send("q")
	term.exit(0)

	term = compare(s.hosts.password)
	term.waitNext("Only size and date are compared")
	term.send("=")
	term.waitNext("is compared: 3")
	term.waitNext("other content")
	term.send("q")
	term.exit(0)
}
