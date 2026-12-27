package vault_test

import (
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/vault"
)

func TestContextMenu(t *testing.T) {
	s, w := unlocked(t, 120)
	for _, name := range []string{"first", "other"} {
		if _, err := w.door.Keys().Generate(name, nil); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.vault.Put(vault.Entry{Kind: vault.GitToken, Name: "forge"}); err != nil {
		t.Fatal(err)
	}
	s.WaitFor("forge")
	s.Press("R")
	s.WaitFor("other")
	s.RightClick("SSH keys")
	if got := s.MenuNames(); got != nil {
		t.Errorf("a heading has the menu %q", got)
	}
	s.RightClick("forge")
	if got := s.MenuNames(); !slices.Equal(got, []string{"delete"}) {
		t.Errorf("the menu of a token holds %q", got)
	}
	s.Press("esc")
	s.RightClick("other")
	if got := s.MenuNames(); !slices.Equal(got, []string{"delete", "public key", "hosts of key"}) {
		t.Errorf("the menu of a key holds %q", got)
	}
	s.Press("d")
	s.Has("Delete other from the vault?")
	s.Press("y")
	s.WaitFor("The entry is deleted.")
	if got := w.keys(t); len(got) != 1 || got[0].Name != "first" {
		t.Errorf("keys %+v", got)
	}
}
