package e2e

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
)

// sectionSFTP keeps the contract of the file access on every host and changes files there in qfiles.
func sectionSFTP(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, e := range c.env {
		name, value, _ := strings.Cut(e, "=")
		t.Setenv(name, value)
	}
	pool, err := ssh.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			f := sftp.New(pool.Host(h.name))
			defer f.Close()
			home := "/home/" + userPassword
			info, err := f.Stat(t.Context(), home)
			if err != nil || info.User != userPassword || info.Group != userPassword {
				t.Errorf("home %+v, %v", info, err)
			}
			checkContract(t, f, home, false, h.run)

			work := home + "/work"
			h.run(t, "mkdir", work)
			changeFiles(t, c, s, h.name+":"+work, func(name string) bool {
				_, err := runCommand(t, nil, "", "docker", "exec", h.container, "test", "-e", work+"/"+name)
				return err == nil
			})
			h.run(t, "rm", "-r", work)
		})
	}
}

// run runs a command on the host as the user with a password, past everything under test, and asRoot one as root.
func (h *host) run(t *testing.T, args ...string) string {
	t.Helper()
	return mustRun(t, "", "docker", append([]string{"exec", "--user", userPassword, h.container}, args...)...)
}

func (h *host) asRoot(t *testing.T, args ...string) string {
	t.Helper()
	return mustRun(t, "", "docker", append([]string{"exec", h.container}, args...)...)
}
