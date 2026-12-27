package e2e

import (
	"runtime"
	"testing"
)

// makeUsage makes a folder of about 3 MiB with a hard link, a hole and a name with a line break, which all count right
// only where the host is asked the right way.
const makeUsage = `mkdir tree tree/sub tree/closed && head -c 3145728 /dev/zero >tree/sub/big && ln tree/sub/big tree/again &&
dd if=/dev/zero of=tree/hole bs=1 count=0 seek=90000000 2>/dev/null && mkdir 'tree/odd
5	.' && echo x >'tree/odd
5	./in' && head -c 5242880 /dev/zero >tree/closed/secret`

// sectionUsage counts a folder of this device and deletes the largest entry of it.
func sectionUsage(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	p := localPlace(t, c, c.home)
	deletes := runtime.GOOS != "windows" // where it would stay in the Recycle Bin of the user
	if deletes {
		p.run(t, makeUsage+` && rm -r tree/closed`)
	} else {
		p.run(t, `mkdir -p tree/sub && head -c 3145728 /dev/zero >tree/sub/big`)
	}
	term := c.start(t, s.qfiles, p.at)
	term.waitFor("tree")
	term.send("%")
	term.waitNext("3.0 MiB")
	term.waitNext("sub/") // the line above the list shows before anything is counted, and then only its number changes
	if deletes {
		term.send("d")
		term.waitNext("is in the trash")
	}
	term.send("q")
	term.exit(0)
}

// sectionUsageHosts counts with the du of each host, and then with sudo what only root may read.
func sectionUsageHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			p := hostPlace(t, h, "/home/"+userPassword)
			p.run(t, makeUsage)
			h.asRoot(t, "sh", "-c", `chown -R root "$1/tree/closed" && chmod 700 "$1/tree/closed"`, "sh", p.dir)
			defer h.asRoot(t, "chown", "-R", userPassword, p.dir)
			term := c.start(t, s.qfiles, p.at)
			term.waitFor("tree")
			term.send("%")
			term.waitNext("3.0 MiB")
			term.waitNext("not readable")
			term.waitFor("try sudo") // in the action bar, above what was waited for
			term.send("y")
			term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
			term.waitNext("5.0 MiB")
			term.send("q")
			term.exit(0)
		})
	}
}
