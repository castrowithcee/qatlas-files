package accounts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// listed starts with an account of s at server and asks for its repositories, page by page.
func listed(t *testing.T, s Service, answer http.HandlerFunc) (pages [][]Repo, err error) {
	t.Helper()
	server := httptest.NewServer(answer)
	defer server.Close()
	d := newDevice(t)
	d.create()
	a := d.accounts(nil)
	account, err := a.Add(store.Account{Service: string(s), Address: server.URL + "/git", Name: "mine"}, []byte(token))
	if err != nil {
		t.Fatal(err)
	}
	err = a.Repos(t.Context(), account, func(page []Repo) { pages = append(pages, page) })
	return pages, err
}

// reposOf plays the list of s with one answer for each page. The address of the next page leads elsewhere on purpose.
func reposOf(t *testing.T, s Service, want string, pages ...string) http.HandlerFunc {
	prefix := map[Service]string{GitHub: "/git/api/v3", GitLab: "/git/api/v4"}[s]
	if prefix == "" {
		prefix = "/git/api/v1"
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if signed(s, r) != token {
			t.Errorf("%s came without the token", r.URL)
		}
		if r.URL.Path == prefix+"/user" {
			fmt.Fprint(w, `{"id":7,"login":"me"}`)
			return
		}
		q := r.URL.Query()
		page, _ := strconv.Atoi(q.Get("page"))
		q.Del("page")
		if got := strings.TrimPrefix(r.URL.Path, prefix) + "?" + q.Encode(); got != want || page < 1 || page > len(pages) {
			t.Errorf("asked %s, page %d", got, page)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if page < len(pages) {
			w.Header().Set("Link", `<https://elsewhere.example/1>; rel="first", <https://elsewhere.example/2>; rel="next"`)
		}
		fmt.Fprint(w, pages[page-1])
	}
}

func TestReposOfEveryKindOfGitHost(t *testing.T) {
	const first = `{"full_name":"me/tool","description":" a\ttool\n","private":true,"fork":true,"archived":false,"pushed_at":"2026-05-17T12:00:00Z","updated_at":"2026-05-18T12:00:00Z",
		"ssh_url":"git@example.org:me/tool.git","clone_url":"https://x:secretword@example.org/me/tool.git"}`
	const second = `{"full_name":"team/site","description":null,"archived":true,"pushed_at":null,"updated_at":"2026-01-01T12:00:00Z","ssh_url":"ssh://git@example.org:2222/team/site.git","clone_url":"http://example.org/team/site.git"}`
	const lab1 = `{"path_with_namespace":"me/tool","description":"a tool","visibility":"internal","forked_from_project":{"id":1},"archived":false,"last_activity_at":"2026-05-17T12:00:00Z",
		"ssh_url_to_repo":"git@example.org:me/tool.git","http_url_to_repo":"https://example.org/me/tool.git"}`
	const lab2 = `{"path_with_namespace":"team/site","visibility":"public","archived":true,"last_activity_at":"2026-01-01T12:00:00Z","ssh_url_to_repo":"ssh://git@example.org:2222/team/site.git"}`
	gitea := []string{`{"ok":true,"data":[` + first + `]}`, `{"ok":true,"data":[` + first + "," + second + `]}`}
	const search = "/repos/search?limit=50&order=desc&sort=updated&uid=7"
	cases := map[Service]struct {
		asks  string
		pages []string
		day   int
	}{
		GitHub:   {"/user/repos?per_page=100&sort=pushed", []string{"[" + first + "]", "[" + first + "," + second + "]"}, 17},
		GitLab:   {"/projects?membership=true&order_by=last_activity_at&per_page=100", []string{"[" + lab1 + "]", "[" + lab1 + "," + lab2 + "]"}, 17},
		Gitea:    {search, gitea, 18},
		Forgejo:  {search, gitea, 18},
		Codeberg: {search, gitea, 18},
	}
	for _, s := range Services {
		c := cases[s]
		pages, err := listed(t, s, reposOf(t, s, c.asks, c.pages...))
		if err != nil || len(pages) != 2 || len(pages[0]) != 1 || len(pages[1]) != 1 {
			t.Errorf("%s: got %+v, %v", s, pages, err)
			continue
		}
		want := Repo{Name: "me/tool", About: "a tool", Private: true, Fork: true, Changed: time.Date(2026, 5, c.day, 12, 0, 0, 0, time.UTC),
			SSH: "git@example.org:me/tool.git", HTTPS: "https://example.org/me/tool.git"}
		if got := pages[0][0]; got != want {
			t.Errorf("%s: got %+v", s, got)
		}
		want = Repo{Name: "team/site", Archived: true, Changed: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC), SSH: "ssh://git@example.org:2222/team/site.git"}
		if got := pages[1][0]; got != want {
			t.Errorf("%s: got %+v", s, got)
		}
	}
}

func TestReposOfAnEmptyAccount(t *testing.T) {
	pages, err := listed(t, GitHub, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "[]") })
	if err != nil || len(pages) != 1 || len(pages[0]) != 0 {
		t.Errorf("got %+v, %v", pages, err)
	}
}

// TestReposEnd has a Git host that always names another page, and one that stops after the first.
func TestReposEnd(t *testing.T) {
	asked := 0
	next := func(w http.ResponseWriter) { w.Header().Set("Link", `<x>; rel="next"`) }
	if _, err := listed(t, GitHub, func(w http.ResponseWriter, _ *http.Request) { asked++; next(w); fmt.Fprint(w, "[]") }); !errors.Is(err, ErrMore) || asked != maxPages {
		t.Errorf("got %v after %d pages", err, asked)
	}
	for name, header := range map[string][2]string{"seconds": {"Retry-After", "120"}, "time": {"X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(2*time.Minute).Unix(), 10)},
		"time of GitLab": {"RateLimit-Reset", strconv.FormatInt(time.Now().Add(2*time.Minute).Unix(), 10)}} {
		pages, err := listed(t, GitHub, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("page") == "1" {
				next(w)
				fmt.Fprint(w, `[{"full_name":"me/tool"}]`)
				return
			}
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.Header().Set(header[0], header[1])
			w.WriteHeader(http.StatusForbidden)
		})
		if wait := Wait(err); !errors.Is(err, ErrBusy) || wait < time.Minute || wait > 2*time.Minute || len(pages) != 1 {
			t.Errorf("%s: got %+v, %v, wait %s", name, pages, err, wait)
		}
	}
	if Wait(ErrBusy) != 0 || Wait(nil) != 0 {
		t.Error("a wait nobody asked for")
	}
}

func TestReposNeedTheOpenVault(t *testing.T) {
	d := newDevice(t)
	d.create()
	a := d.accounts(carrier(func(*http.Request) (*http.Response, error) {
		t.Error("the Git host was asked")
		return nil, errors.New("no network")
	}))
	account, err := a.Add(store.Account{Service: string(GitHub), Address: GitHub.Address(), Name: "mine"}, []byte(token))
	if err != nil {
		t.Fatal(err)
	}
	d.vault.Lock()
	if err := a.Repos(t.Context(), account, nil); !errors.Is(err, vault.ErrLocked) {
		t.Errorf("got %v", err)
	}
}

func TestReposStop(t *testing.T) {
	d := newDevice(t)
	d.create()
	ctx, stop := context.WithCancel(t.Context())
	a := d.accounts(carrier(func(r *http.Request) (*http.Response, error) { stop(); return nil, r.Context().Err() }))
	account, err := a.Add(store.Account{Service: string(GitHub), Address: GitHub.Address(), Name: "mine"}, []byte(token))
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Repos(ctx, account, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}
