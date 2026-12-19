//go:build unix

package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// optionOf returns the first value of an option among the arguments of ssh.
func optionOf(args []string, name string) string {
	for _, a := range args {
		if value, ok := strings.CutPrefix(a, name+"="); ok {
			return strings.Trim(value, `"`)
		}
	}
	return ""
}

// useAgents lets the fake ssh greet the agent it is given and write down what it has been told.
func useAgents(args []string) int {
	if err := noteAgents(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 255
	}
	return serveSessions(args)
}

func noteAgents(args []string) error {
	path := optionOf(args, "IdentityAgent")
	conn, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer conn.Close()
	if text, err := io.ReadAll(conn); err != nil || string(text) != "hello" {
		return fmt.Errorf("the agent says %q, %v", text, err)
	}
	said := fmt.Sprintf("agent %s\nforward %s\nenv %s\n", path, optionOf(args, "ForwardAgent"), os.Getenv("SSH_AUTH_SOCK"))
	for _, a := range args {
		if name, ok := strings.CutPrefix(a, "IdentityFile="); ok {
			text, _ := os.ReadFile(strings.Trim(name, `"`))
			said += "file " + strings.Trim(name, `"`) + " " + string(text) + "\n"
		}
	}
	return os.WriteFile(filepath.Join(os.Getenv(logEnv), "said"), []byte(said), 0o600)
}

// oneKey offers a key for every login.
type oneKey struct {
	hosts []string
	own   string
	none  bool
}

func (k *oneKey) For(_ context.Context, hosts []string, own string) Login {
	if k.hosts, k.own = hosts, own; k.none {
		return nil
	}
	return k
}
func (k *oneKey) Public() []string    { return []string{"ssh-ed25519 AAAA vault"} }
func (k *oneKey) Prepare()            {}
func (k *oneKey) Serve(conn net.Conn) { _, _ = io.WriteString(conn, "hello") }

func TestKeysForALogin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for name, c := range map[string]struct {
		settings, own, forward string
		hosts                  []string
		// env says that ssh finds the agent in its environment too.
		env   bool
		files bool
	}{
		"plain":             {"", "/run/own", "", []string{"keys"}, false, false},
		"forwarding":        {"forwardagent yes\n", "/run/own", "/run/own", []string{"keys"}, false, false},
		"forwarding itself": {"forwardagent $SSH_AUTH_SOCK\n", "/run/own", "/run/own", []string{"keys"}, false, false},
		"forwarding another": {"forwardagent ~/other\nidentityagent none\n", "", home + "/other", []string{"keys"},
			false, false},
		"forwarding nothing": {"forwardagent yes\nidentityagent none\n", "", "no", []string{"keys"}, false, false},
		"another agent":      {"identityagent ~/%r.sock\nforwardagent yes\n", home + "/me.sock", home + "/me.sock", []string{"keys"}, false, false},
		"jump hosts":         {"proxyjump a@one:22,two\n", "/run/own", "", []string{"keys", "a@one:22", "two"}, true, false},
		"only files":         {"identitiesonly yes\nidentityfile ~/.ssh/id\n", "/run/own", "", []string{"keys"}, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SSH_AUTH_SOCK", "/run/own")
			t.Setenv(settingsEnv, c.settings)
			client := newClient(t, nil)
			k := &oneKey{}
			client.pool.AttachKeys(k)
			if err := client.connect("keys"); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(k.hosts, c.hosts) || k.own != c.own {
				t.Errorf("keys for %q beside %q, want %q beside %q", k.hosts, k.own, c.hosts, c.own)
			}
			text, err := os.ReadFile(filepath.Join(client.log, "said"))
			if err != nil {
				t.Fatal(err)
			}
			said := string(text)
			agent, _, _ := strings.Cut(strings.TrimPrefix(said, "agent "), "\n")
			want := map[bool]string{true: agent, false: "/run/own"}[c.env]
			if !strings.Contains(said, "\nforward "+c.forward+"\nenv "+want+"\n") {
				t.Errorf("ssh got\n%s", said)
			}
			if got := strings.Contains(said, ".pub ssh-ed25519 AAAA vault") && strings.Contains(said, "file ~/.ssh/id"); got != c.files {
				t.Errorf("ssh got\n%s", said)
			}
			// Nothing of it outlives the login.
			testwait.Until(t, patience, "the agent to go", func() bool { _, err := os.Stat(agent); return errors.Is(err, os.ErrNotExist) })
			if left, _ := filepath.Glob(filepath.Join(client.pool.dir, "*.pub")); len(left) != 0 {
				t.Errorf("left over: %q", left)
			}
		})
	}
}

func TestLoginWithoutFurtherKeys(t *testing.T) {
	c := newClient(t, nil)
	c.pool.AttachKeys(&oneKey{none: true})
	if err := c.connect("web1"); err != nil {
		t.Fatal(err)
	}
	calls, _ := filepath.Glob(filepath.Join(c.log, "call*"))
	for _, name := range calls {
		if text, _ := os.ReadFile(name); strings.Contains(string(text), "IdentityAgent") {
			t.Error("ssh gets another agent for no key")
		}
	}
}

func TestAgentRefusesOtherUsers(t *testing.T) {
	dir, err := os.MkdirTemp("", "qf")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	l, err := net.Listen("unix", filepath.Join(dir, "s"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	out, err := net.Dial("unix", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	in, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	if !sameUser(in, os.Getuid()) || sameUser(in, os.Getuid()+1) {
		t.Error("the user at the other end does not decide")
	}
}
