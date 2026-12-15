package e2e

import (
	"strings"
	"testing"
)

// sectionHosts proves without qfiles that every host is reachable with key, agent and password, offers SFTP and
// treats sudo as its accounts promise, so a later failure points at qfiles.
func sectionHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			for _, user := range []string{userPassword, userNoPasswd, userPlain} {
				checkLogins(t, c, h.name, user, s.hosts.password)
			}
			checkSFTP(t, c, h.name)
			checkSudo(t, c, h.name, s.hosts.password)
		})
	}
}

func checkLogins(t *testing.T, c *client, host, user, password string) {
	t.Helper()
	target := user + "@" + host
	for name, only := range map[string][]string{
		"key file": {"-o", "IdentityAgent=none"},
		"agent":    {"-F", c.home + "/.ssh/config" + agentOnly},
	} {
		out, err := c.run(t, "", sshOf(c), append(only, "-o", "BatchMode=yes", target, "id -un")...)
		if err != nil || strings.TrimSpace(out) != user {
			t.Errorf("%s with %s: %q, %v", target, name, out, err)
		}
	}
	term := c.start(t, "ssh", "-o", "PreferredAuthentications=password", target, "echo logged in as $(id -un)")
	term.answerSecret("password:", password)
	term.waitFor("logged in as " + user)
	term.exit(0)
}

func checkSFTP(t *testing.T, c *client, host string) {
	t.Helper()
	out, err := c.run(t, "pwd\n", "sftp", "-S", sshOf(c), "-b", "-", host)
	if err != nil || !strings.Contains(out, "/home/"+userPassword) {
		t.Errorf("sftp to %s: %q, %v", host, out, err)
	}
}

func checkSudo(t *testing.T, c *client, host, password string) {
	t.Helper()
	for _, k := range []struct {
		name, user, stdin, command string
		root                       bool
	}{
		{"password", userPassword, password + "\n", "sudo -S -p '' id -u", true},
		{"wrong password", userPassword, "wrong\n", "sudo -S -p '' id -u", false},
		{"no password given", userPassword, "", "sudo -n id -u", false},
		{"NOPASSWD", userNoPasswd, "", "sudo -n id -u", true},
		{"no sudo", userPlain, password + "\n", "sudo -S -p '' id -u", false},
	} {
		out, err := c.run(t, k.stdin, sshOf(c), "-o", "BatchMode=yes", k.user+"@"+host, k.command)
		if root := err == nil && strings.TrimSpace(out) == "0"; root != k.root || (err == nil) != k.root {
			t.Errorf("sudo on %s, %s: %q, %v", host, k.name, out, err)
		}
	}
}

// sshOf returns the ssh that uses the configuration of the client.
func sshOf(c *client) string { return c.home + "/bin/ssh" }
