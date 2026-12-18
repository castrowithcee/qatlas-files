package accounts

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const pass = "correct horse"

var token = rand.Text()

// device is an open vault and an index in a folder of the test.
type device struct {
	*testing.T
	dir   string
	vault *vault.Vault
	files *store.Store
}

func newDevice(t *testing.T) *device {
	t.Helper()
	d := &device{T: t, dir: t.TempDir()}
	var err error
	if d.files, err = store.Open(d.dir); err != nil {
		t.Fatal(err)
	}
	d.vault, err = vault.New(vault.Options{Dir: filepath.Join(d.files.Local(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.vault.Lock)
	return d
}

func (d *device) create() {
	d.Helper()
	if _, err := d.vault.Create([]byte(pass)); err != nil {
		d.Fatal(err)
	}
}

func (d *device) accounts(web http.RoundTripper) *Accounts {
	return New(d.vault, d.files.Accounts, web)
}

// signed is the token in a request as each kind of Git host expects it.
func signed(s Service, r *http.Request) string {
	if s == GitLab {
		return r.Header.Get("PRIVATE-TOKEN")
	}
	_, text, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	return text
}

// api plays the API of a server of one's own below /git. It knows token alone.
func api(s Service, answers map[string]string) http.HandlerFunc {
	prefix := map[Service]string{GitHub: "/git/api/v3", GitLab: "/git/api/v4"}[s]
	if prefix == "" {
		prefix = "/git/api/v1"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		path, below := strings.CutPrefix(r.URL.Path, prefix)
		answer, ok := answers[path]
		switch {
		case !below || r.Method != http.MethodGet:
			w.WriteHeader(http.StatusNotFound)
		case signed(s, r) != token:
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprintf(w, `{"message":"bad token %s"}`, signed(s, r))
		case !ok:
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, answers["refuse"])
		default:
			w.Header().Set("X-OAuth-Scopes", answers["scopes"])
			fmt.Fprint(w, answer)
		}
	}
}

func TestEveryKindOfGitHost(t *testing.T) {
	const login, gitlab = `{"login":"me","username":"other"}`, `{"username":"me"}`
	cases := []struct {
		name    string
		service Service
		answers map[string]string
		extra   string
	}{
		{"github classic", GitHub, map[string]string{"/user": login, "scopes": "read:org, user:email"}, ""},
		{"github wide", GitHub, map[string]string{"/user": login, "scopes": "repo, read:org, workflow"}, "repo workflow"},
		{"github fine-grained", GitHub, map[string]string{"/user": login}, ""},
		{"gitlab", GitLab, map[string]string{"/user": gitlab, "/personal_access_tokens/self": `{"scopes":["read_api","read_user"]}`}, ""},
		{"gitlab wide", GitLab, map[string]string{"/user": gitlab, "/personal_access_tokens/self": `{"scopes":["api","read_api"]}`}, "api"},
		{"gitlab silent", GitLab, map[string]string{"/user": gitlab}, ""},
		{"gitea", Gitea, map[string]string{"/user": login, "refuse": `{"message":"required=[read:notification], token scope=public-only,read:user,read:repository"}`}, ""},
		{"gitea wide", Gitea, map[string]string{"/user": login, "refuse": `{"message":"required=[read:notification], token scope=read:user,write:repository"}`}, "write:repository"},
		{"gitea all", Gitea, map[string]string{"/user": login, "/notifications/new": `{"new":0}`}, "notification"},
		{"forgejo", Forgejo, map[string]string{"/user": login, "refuse": `{"message":"no"}`}, ""},
		{"codeberg", Codeberg, map[string]string{"/user": login, "refuse": "no JSON"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server := httptest.NewTLSServer(api(c.service, c.answers))
			defer server.Close()
			account := store.Account{Service: string(c.service), Address: server.URL + "/git", Name: "mine"}
			d := newDevice(t)
			d.create()
			a := d.accounts(server.Client().Transport)
			found, err := a.Try(t.Context(), account, []byte(token))
			if err != nil || found.User != "me" || strings.Join(found.Extra, " ") != c.extra {
				t.Errorf("got %+v, %v", found, err)
			}
			_, err = a.Try(t.Context(), account, []byte("another"))
			if !errors.Is(err, ErrToken) || strings.Contains(err.Error(), "another") {
				t.Errorf("a wrong token gives %v", err)
			}

			kept, err := a.Add(account, []byte(token))
			if err != nil {
				t.Fatal(err)
			}
			if found, err := a.Check(t.Context(), kept); err != nil || found.User != "me" {
				t.Errorf("the kept token gives %+v, %v", found, err)
			}
			if err := a.Renew(kept, []byte("expired")); err != nil {
				t.Fatal(err)
			}
			if _, err := a.Check(t.Context(), kept); !errors.Is(err, ErrToken) {
				t.Errorf("an expired token gives %v", err)
			}
		})
	}
}

// TestPublicGitHosts looks at where a request of a preset address goes.
func TestPublicGitHosts(t *testing.T) {
	want := map[string]Service{"https://api.github.com/user": GitHub, "https://gitlab.com/api/v4/user": GitLab, "https://codeberg.org/api/v1/user": Codeberg}
	for address, s := range want {
		var asked string
		a := newDevice(t).accounts(carrier(func(r *http.Request) (*http.Response, error) {
			asked = r.URL.String()
			return nil, errors.New("no network")
		}))
		if _, err := a.Try(t.Context(), store.Account{Service: string(s), Address: s.Address()}, []byte(token)); !errors.Is(err, ErrAway) || asked != address {
			t.Errorf("%s: asked %s, %v", s, asked, err)
		}
	}
	if got := GitHub.api("https://company.ghe.com"); got != "https://api.company.ghe.com" {
		t.Errorf("got %s", got)
	}
}

type carrier func(*http.Request) (*http.Response, error)

func (c carrier) RoundTrip(r *http.Request) (*http.Response, error) { return c(r) }

func TestProblems(t *testing.T) {
	status := func(code int, header ...string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			for i := 0; i < len(header); i += 2 {
				w.Header().Set(header[i], header[i+1])
			}
			w.WriteHeader(code)
			fmt.Fprint(w, "<html>"+token+"</html>")
		}
	}
	cases := map[string]struct {
		answer http.HandlerFunc
		want   error
	}{
		"web page":          {status(http.StatusOK), ErrAddress},
		"not found":         {status(http.StatusNotFound), ErrAddress},
		"forbidden":         {status(http.StatusForbidden), ErrRights},
		"busy":              {status(http.StatusTooManyRequests), ErrBusy},
		"busy as GitHub is": {status(http.StatusForbidden, "X-RateLimit-Remaining", "0"), ErrBusy},
		"broken":            {status(http.StatusBadGateway), ErrAway},
		"nobody":            {func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{}`) }, ErrAddress},
		"endless": {func(w http.ResponseWriter, _ *http.Request) {
			fmt.Fprint(w, `{"login":"`)
			for range 3 {
				_, _ = w.Write(bytes.Repeat([]byte("x"), maxAnswer/2))
			}
		}, ErrAddress},
	}
	for name, c := range cases {
		server := httptest.NewServer(c.answer)
		_, err := newDevice(t).accounts(nil).Try(t.Context(), store.Account{Service: string(Gitea), Address: server.URL}, []byte(token))
		server.Close()
		if !errors.Is(err, c.want) || strings.Contains(err.Error(), token) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}

	server := httptest.NewTLSServer(api(Gitea, nil))
	server.Config.ErrorLog = nil
	defer server.Close()
	a := newDevice(t).accounts(nil)
	if _, err := a.Try(t.Context(), store.Account{Service: string(Gitea), Address: server.URL + "/git"}, []byte(token)); !errors.Is(err, ErrCertificate) {
		t.Errorf("an unknown certificate gives %v", err)
	}
	for _, bad := range []string{"", "two words", "line\nbreak", "ümlaut"} {
		if _, err := a.Try(t.Context(), store.Account{Service: string(Gitea), Address: server.URL}, []byte(bad)); !errors.Is(err, ErrToken) {
			t.Errorf("%q gives %v", bad, err)
		}
	}
	if _, err := a.Try(t.Context(), store.Account{Service: string(Gitea), Address: "http://git.example.org"}, []byte(token)); !errors.Is(err, ErrPlain) {
		t.Errorf("an edited file with http gives %v", err)
	}
}

func TestStop(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	a := newDevice(t).accounts(carrier(func(r *http.Request) (*http.Response, error) {
		cancel()
		<-r.Context().Done()
		return nil, r.Context().Err()
	}))
	if _, err := a.Try(ctx, store.Account{Service: string(GitHub), Address: GitHub.Address()}, []byte(token)); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

// TestTokenStaysWithItsAddress sends the program to another address with every kind of redirect.
func TestTokenStaysWithItsAddress(t *testing.T) {
	asked := 0
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { asked++ }))
	defer other.Close()
	for _, code := range []int{301, 302, 303, 307, 308} {
		server := httptest.NewServer(http.RedirectHandler(other.URL, code))
		_, err := newDevice(t).accounts(nil).Try(t.Context(), store.Account{Service: string(Gitea), Address: server.URL}, []byte(token))
		server.Close()
		if !errors.Is(err, ErrAddress) {
			t.Errorf("%d: got %v", code, err)
		}
	}
	if asked > 0 {
		t.Errorf("the other address was asked %d times", asked)
	}
}

func TestForeignTextIsShort(t *testing.T) {
	server := httptest.NewServer(api(GitHub, map[string]string{"/user": `{"login":"a\u001b[31mb\nc` + strings.Repeat("x", 500) + `"}`, "scopes": strings.Repeat("w,", 100)}))
	defer server.Close()
	found, err := newDevice(t).accounts(nil).Try(t.Context(), store.Account{Service: string(GitHub), Address: server.URL + "/git"}, []byte(token))
	if err != nil || len(found.User) > maxWord+len("…") || !strings.HasPrefix(found.User, "a[31mbcx") || len(found.Extra) != maxExtra {
		t.Errorf("got %+v, %v", found, err)
	}
}

// noFileHoldsTheToken reads every file qfiles has written.
func (d *device) noFileHoldsTheToken() {
	d.Helper()
	seen := 0
	err := filepath.WalkDir(d.dir, func(name string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		seen++
		b, err := os.ReadFile(name)
		if bytes.Contains(b, []byte(token)) {
			d.Errorf("%s holds the token", name)
		}
		return err
	})
	if err != nil || seen < 3 {
		d.Errorf("%d files, %v", seen, err)
	}
}

// TestTokenIsInTheVaultAlone goes through the life of two accounts.
func TestTokenIsInTheVaultAlone(t *testing.T) {
	d := newDevice(t)
	a := d.accounts(nil)
	mine := store.Account{Service: string(GitHub), Address: GitHub.Address(), Name: "mine"}
	d.create()
	first, err := a.Add(mine, []byte(token))
	if err != nil {
		t.Fatal(err)
	}
	d.vault.Lock()
	// A locked vault takes a token, but gives none.
	mine.Name = "second"
	second, err := a.Add(mine, []byte(token))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Check(t.Context(), first); !errors.Is(err, vault.ErrLocked) {
		t.Errorf("a locked vault: %v", err)
	}
	if err := a.Delete(first.ID); !errors.Is(err, vault.ErrLocked) {
		t.Errorf("a locked vault: %v", err)
	}
	if got, err := a.List(); err != nil || !slices.Equal(got, []store.Account{first, second}) {
		t.Errorf("got %+v, %v", got, err)
	}
	d.noFileHoldsTheToken()
	if err := d.vault.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	if err := a.Delete(first.ID); err != nil {
		t.Fatal(err)
	}
	entries, err := d.vault.List()
	left, _ := a.List()
	if err != nil || len(entries) != 1 || entries[0].ID != second.ID || !slices.Equal(left, []store.Account{second}) {
		t.Errorf("left %+v and %+v, %v", entries, left, err)
	}
}

func TestParseAddress(t *testing.T) {
	for text, want := range map[string]string{
		" github.com ": "https://github.com", "https://Git.Example.org/": "https://git.example.org", "git.example.org:8443/gitea/": "https://git.example.org:8443/gitea",
		"http://localhost:3000": "http://localhost:3000", "http://127.0.0.1/x": "http://127.0.0.1/x", "http://[::1]:3000": "http://[::1]:3000",
	} {
		got, err := ParseAddress(text)
		if err != nil || got != want {
			t.Errorf("%q gives %q, %v", text, got, err)
		}
		if again, err := ParseAddress(got); err != nil || again != got {
			t.Errorf("%q does not stay: %q, %v", got, again, err)
		}
	}
	for text, want := range map[string]error{
		"": ErrNoAddress, "https://": ErrNoAddress, "https://me:pw@" + "git.example.org": ErrNoAddress, "git.example.org?x=1": ErrNoAddress, "git.example.org#x": ErrNoAddress,
		"ssh://git.example.org": ErrNoAddress, "two words": ErrNoAddress, "http://git.example.org": ErrPlain, "http://localhost.example.org": ErrPlain, "http://10.0.0.1": ErrPlain,
	} {
		if got, err := ParseAddress(text); !errors.Is(err, want) {
			t.Errorf("%q gives %q, %v", text, got, err)
		}
	}
	if _, err := url.Parse(HostOf("https://git.example.org:8443/x")); err != nil || HostOf("https://git.example.org:8443/x") != "git.example.org:8443" {
		t.Error("the host of an address is wrong")
	}
}

func TestAddRefuses(t *testing.T) {
	d := newDevice(t)
	a := d.accounts(nil)
	mine := store.Account{Service: string(GitHub), Address: GitHub.Address(), Name: "mine"}
	if _, err := a.Add(mine, []byte(token)); !errors.Is(err, vault.ErrAbsent) {
		t.Errorf("without a vault: %v", err)
	}
	d.create()
	if _, err := a.Add(mine, []byte(token)); err != nil {
		t.Fatal(err)
	}
	mine.Name = "Mine"
	if _, err := a.Add(mine, []byte(token)); !errors.Is(err, ErrKnown) {
		t.Errorf("a second account of the same name: %v", err)
	}
}

func TestOnlyATokenLeavesTheVault(t *testing.T) {
	d := newDevice(t)
	d.create()
	id, err := d.vault.Put(vault.Entry{Kind: vault.SSHKey, Name: "key", Data: []byte(token)})
	if err != nil {
		t.Fatal(err)
	}
	a := d.accounts(carrier(func(*http.Request) (*http.Response, error) {
		t.Error("the Git host was asked")
		return nil, errors.New("no network")
	}))
	if _, err := a.Check(t.Context(), store.Account{ID: id, Service: string(GitHub), Address: GitHub.Address(), Name: "mine"}); !errors.Is(err, vault.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}
