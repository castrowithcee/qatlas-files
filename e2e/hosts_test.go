package e2e

import (
	"crypto/rand"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// The accounts of every host. They share one password and accept the same keys.
const (
	userPassword = "e2e-password" // sudo asks for the password
	userNoPasswd = "e2e-nopasswd" // sudo asks for nothing
	userPlain    = "e2e-plain"    // no sudo
)

// smallDisk is a file system of every host that a test can fill up.
const smallDisk = "/small"

// host is a running container with an SSH server.
type host struct {
	name      string
	container string
	port      string   // on the loopback address
	keys      []string // public host keys, taken from the container and not over the network
}

// hosts are the SSH hosts of one run, with credentials made for it.
type hosts struct {
	all      []*host
	password string
	fileKey  string // private key for IdentityFile
	agentKey string // private key that only the ssh-agent of a client holds
}

// startHosts runs one container per distribution from the images of images.sh.
func startHosts(t *testing.T) *hosts {
	t.Helper()
	dir := t.TempDir()
	h := &hosts{password: rand.Text(), fileKey: filepath.Join(dir, "file"), agentKey: filepath.Join(dir, "agent")}
	var authorized strings.Builder
	for _, key := range []string{h.fileKey, h.agentKey} {
		mustRun(t, "", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "e2e", "-f", key)
		authorized.WriteString(mustRun(t, "", "ssh-keygen", "-y", "-f", key))
	}
	for _, name := range []string{"ubuntu", "debian", "rocky"} {
		h.all = append(h.all, startHost(t, name, h.password, authorized.String()))
	}
	return h
}

func startHost(t *testing.T, name, password, authorized string) *host {
	t.Helper()
	id := strings.TrimSpace(mustRun(t, "", "docker", "run", "--detach", "--rm", "--init", "--pull", "never",
		"--hostname", name, "--publish", "127.0.0.1::22", "--tmpfs", smallDisk+":size=8m,mode=1777", "qfiles-e2e-"+name))
	t.Cleanup(func() {
		if t.Failed() {
			log, _ := runCommand(t, nil, "", "/bin/sh", "-c", "docker logs --tail 20 "+id+" 2>&1")
			t.Logf("%s:\n%s", name, log)
		}
		mustRun(t, "", "docker", "rm", "--force", id)
	})
	address := strings.TrimSpace(mustRun(t, "", "docker", "port", id, "22/tcp"))
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{userPassword, userNoPasswd, userPlain} {
		mustRun(t, user+":"+password+"\n", "docker", "exec", "--interactive", id, "chpasswd")
		mustRun(t, authorized, "docker", "exec", "--interactive", "--user", user, id, "sh", "-c",
			"umask 077 && mkdir /home/"+user+"/.ssh && cat >/home/"+user+"/.ssh/authorized_keys")
	}
	testwait.Until(t, 30*time.Second, "the SSH server of "+name, func() bool { return sshAnswers(address) })
	keys := mustRun(t, "", "docker", "exec", id, "sh", "-c", "cat /etc/ssh/ssh_host_*_key.pub")
	return &host{name: name, container: id, port: port, keys: strings.Split(strings.TrimSpace(keys), "\n")}
}

// sshAnswers reports whether an SSH server greets; the port alone is open before the server runs.
func sshAnswers(address string) bool {
	conn, err := net.DialTimeout("tcp", address, time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	greeting := make([]byte, 4)
	_, err = conn.Read(greeting)
	return err == nil && string(greeting) == "SSH-"
}

// mustRun runs a command of the test machine itself, with its own environment.
func mustRun(t *testing.T, stdin, name string, args ...string) string {
	t.Helper()
	out, err := runCommand(t, nil, stdin, name, args...)
	if err != nil {
		t.Fatal(fmt.Errorf("%q: %w", args, err))
	}
	return out
}
