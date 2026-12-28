package vault_test

import (
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// github answers as GitHub does: "good" only reads, "wide" may write, and any other token is wrong.
func github(asked *[]string) func(*http.Request) (*http.Response, error) {
	return func(r *http.Request) (*http.Response, error) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		*asked = append(*asked, r.URL.Host+" "+token)
		res := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"login":"octo"}`)), Request: r}
		switch token {
		case "good":
		case "wide":
			res.Header.Set("X-OAuth-Scopes", "repo, read:org")
		default:
			res.StatusCode = http.StatusUnauthorized
		}
		return res, nil
	}
}

func (w *world) known(t *testing.T) []store.Account {
	t.Helper()
	known, _, err := w.files.Accounts.Load()
	if err != nil {
		t.Fatal(err)
	}
	return known.Accounts
}

func TestAccountFromTheStart(t *testing.T) {
	v := secrets(t, filepath.Join(t.TempDir(), "vault"))
	s, w := startWorld(t, v, 120)
	var asked []string
	w.git = github(&asked)
	s.Command("check git account")
	s.Has("There is no Git account.")
	s.Press("esc")

	s.Command("add git account")
	s.Has("there is none. Create it now?")
	s.Press("y")
	answer(s, pass)
	answer(s, pass)
	s.Has("Write down the recovery key")
	s.Press("esc")
	s.Has("Git host", "GitHub", "https://github.com", "Metadata: read")
	s.Press("ctrl+s")
	s.Has("Token for github.com:", "Metadata: read")
	answer(s, "st4le")
	s.Has("does not accept this token")
	s.Lacks("st4le")
	answer(s, " good ") // as a paste brings it
	s.Has("The account is added.")
	if got := w.known(t); len(got) != 1 || got[0].Name != "github.com" || got[0].Service != "github" {
		t.Fatalf("accounts %+v", got)
	}
	if want := []string{"api.github.com st4le", "api.github.com good"}; !slices.Equal(asked, want) {
		t.Errorf("asked %q", asked)
	}

}

// withAccount starts with an account whose token is "good".
func withAccount(t *testing.T) (*tuitest.Screen, *world) {
	t.Helper()
	s, w := unlocked(t, 120)
	var asked []string
	w.git = github(&asked)
	s.Command("add git account")
	s.Press("ctrl+s")
	answer(s, "good")
	s.WaitFor("Tokens for Git hosts")
	return s, w
}

func TestLookAfterAnAccount(t *testing.T) {
	s, w := withAccount(t)
	v := w.vault
	s.Has("https://github.com")
	s.Lacks("good")
	s.Command("add git account")
	s.Press("ctrl+s")
	s.Has("There is an account called github.com already.")
	s.Press("esc")

	s.Command("renew git token")
	s.Press("enter")
	answer(s, "wide")
	s.Has("The token may do more than read.", "repo")
	s.Lacks("read:org")
	s.Press("esc")
	e, err := v.List()
	if err != nil || len(e) != 1 {
		t.Fatal(e, err)
	}
	holds := func(want string) {
		t.Helper()
		if got, err := v.Get(e[0].ID); err != nil || string(got.Data) != want {
			t.Errorf("the vault holds %q, %v", got.Data, err)
		}
	}
	holds("good")
	s.Command("renew git token")
	s.Press("enter")
	answer(s, "wide")
	s.Press("y")
	s.Has("The new token counts now.")
	holds("wide")
	v.Lock()
	s.Command("check git account")
	s.Press("enter")
	answer(s, pass)
	s.Has("the token works, for the user octo. It may do more than read: repo")

	s.Command("remove git account")
	s.Press("enter")
	s.Has("Remove the account github.com?")
	s.Press("y")
	s.WaitFor("The vault is empty.")
	if got := w.known(t); len(got) != 0 {
		t.Errorf("accounts %+v", got)
	}
}

func TestAccountOfAServerOfOnesOwn(t *testing.T) {
	s, w := unlocked(t, 120)
	var address string
	w.git = func(r *http.Request) (*http.Response, error) {
		address = r.URL.String()
		return &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}, Body: http.NoBody, Request: r}, nil
	}
	s.Command("add git account")
	s.Choose(3)
	s.Has("Forgejo", "read:repository")
	s.Lacks("https://")
	s.Press("tab")
	s.Type("http://git.example.org")
	s.Press("ctrl+s")
	s.Has("http is only for this device.")
	for range len("http://git.example.org") {
		s.Press("backspace")
	}
	s.Type("git.example.org/code")
	s.Press("tab")
	s.Type("work")
	s.Press("ctrl+s")
	answer(s, "good")
	// The form comes back as it was.
	s.Has("There is no such Git host at this address.", "git.example.org/code", "work", "Forgejo")
	if address != "https://git.example.org/code/api/v1/user" {
		t.Errorf("asked %s", address)
	}
	if got := w.known(t); len(got) != 0 {
		t.Errorf("accounts %+v", got)
	}
}

func TestDeletingATokenRemovesItsAccount(t *testing.T) {
	s, w := withAccount(t)
	s.Press("end", "d", "y")
	s.WaitFor("The vault is empty.")
	if got := w.known(t); len(got) != 0 {
		t.Errorf("accounts %+v", got)
	}
}

func TestStopAsking(t *testing.T) {
	v, _ := created(t)
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	_, w := startWorld(t, v, 120)
	w.git = func(r *http.Request) (*http.Response, error) { <-r.Context().Done(); return nil, r.Context().Err() }
	s := tuitest.NewAsync(t, tuitest.Plain, 120, 24, w.opts)
	s.WaitFor("Could not open this place")
	s.Command("add git account")
	s.WaitFor("Metadata: read")
	s.Press("ctrl+s")
	answer(s, "good")
	s.WaitFor("Asking github.com")
	s.Press("esc")
	s.WaitFor("Stopped. Nothing is kept.")
	if entries, err := v.List(); err != nil || len(entries) != 0 || v.State() != vault.Open {
		t.Errorf("entries %+v, %v", entries, err)
	}
}

func TestGoldenAccounts(t *testing.T) {
	s, w := unlocked(t, 80)
	var asked []string
	w.git = github(&asked)
	s.Command("add git account")
	s.Golden("account-80-en")
	s.Press("ctrl+s")
	s.Golden("token-80-en")
	answer(s, "wide")
	s.Golden("wide-80-en")
	s.Press("esc")
	s.Command("language")
	s.Command("add git account")
	s.Golden("account-80-de")
}

func TestTokenIsOverwritten(t *testing.T) {
	s, w := unlocked(t, 120)
	var asked []string
	w.git = github(&asked)
	var kept []byte
	s.Run(w.door.AskToken(store.Account{Service: "github", Address: "https://github.com", Name: "mine"}, func(token []byte) error {
		if kept = token; string(token) != "good" {
			t.Errorf("got %q", token)
		}
		return nil
	}))
	answer(s, "good")
	s.Has("The account is added.")
	if strings.Trim(string(kept), "\x00") != "" {
		t.Error("the token stays in memory")
	}
}
