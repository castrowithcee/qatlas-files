package vault_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"slices"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// unlocked starts with an open vault on its page.
func unlocked(t *testing.T, width int) (*tuitest.Screen, *world) {
	t.Helper()
	v, _ := created(t)
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	s, w := startWorld(t, v, width)
	s.Command("vault")
	s.WaitFor("The vault is empty.")
	return s, w
}

func (w *world) keys(t *testing.T) []store.Key {
	t.Helper()
	known, _, err := w.files.Keys.Load()
	if err != nil {
		t.Fatal(err)
	}
	return known.Keys
}

func TestNewKey(t *testing.T) {
	s, w := unlocked(t, 120)
	s.Press("i")
	s.Has("No SSH key is marked.")
	s.Press("n", "enter")
	s.Has("A key needs a name.")
	s.Type("web key")
	s.Press("tab")
	s.Type("a/b")
	s.Press("enter")
	s.Has(`"a/b" is no host.`)
	for range 3 {
		s.Press("backspace")
	}
	s.Type("web1, web2")
	s.Press("enter")
	s.WaitFor("handed to the clipboard")
	s.Has("ssh-ed25519 ")
	if !strings.Contains(s.Raw, "\x1b]52;") {
		t.Errorf("the clipboard got %q", s.Raw)
	}
	s.Press("esc")
	s.WaitFor("web1, web2")
	got := w.keys(t)
	if len(got) != 1 || got[0].Name != "web key" || len(got[0].Hosts) != 2 {
		t.Fatalf("keys %+v", got)
	}

	s.Press("down", "h")
	s.Has("web1 web2")
	for range len("web1 web2") {
		s.Press("backspace")
	}
	s.Press("enter")
	s.WaitFor("every host")
	s.Press("i")
	s.Has("ssh-ed25519 ", "authorized_keys")
	s.Press("esc", "d", "y")
	s.WaitFor("The vault is empty.")
	if got := w.keys(t); len(got) != 0 {
		t.Errorf("keys %+v", got)
	}
}

func TestImportKey(t *testing.T) {
	s, w := unlocked(t, 120)
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "", []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(pem.EncodeToMemory(block))
	if err := w.device.Create(context.Background(), "/home/user/id_web", 0o600, strings.NewReader(text)); err != nil {
		t.Fatal(err)
	}
	file := func(name string) {
		s.Press("I")
		for range len("~/.ssh/") {
			s.Press("backspace")
		}
		s.Type(name)
		s.Press("enter")
	}
	file("~/none")
	s.Has("There is no such file.")
	file("id_web")
	s.Has("Passphrase of the key:")
	given := w.door.Watch()
	answer(s, "wrong")
	s.Has("That does not fit.")
	answer(s, "secret")
	s.WaitFor("handed to the clipboard")
	if !slices.Equal(given.Texts, []string{"wrong", "secret"}) {
		t.Errorf("got %q", given.Texts)
	}
	for i, b := range given.Bytes {
		if strings.Trim(string(b), "\x00") != "" {
			t.Errorf("%q stays in memory", given.Texts[i])
		}
	}
	s.Press("esc")
	s.WaitFor("every host")
	if got := w.keys(t); len(got) != 1 || got[0].Name != "id_web" {
		t.Errorf("keys %+v", got)
	}
	if _, err := w.device.Stat(context.Background(), "/home/user/id_web"); err != nil {
		t.Errorf("the file of the key: %v", err)
	}
	file("id_web")
	answer(s, "secret")
	s.Has("The vault has this key already.")
}

func TestGoldenKeyForms(t *testing.T) {
	s, _ := unlocked(t, 80)
	s.Press("n")
	s.Golden("key-new-80-en")
	s.Press("esc")
	s.Command("language")
	s.Press("I")
	s.Golden("key-import-80-de")
}
