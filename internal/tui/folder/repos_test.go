package folder_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const vaultPass = "correct horse"

// gitHosts answer requests by the name of the host. Without an entry a host cannot be reached.
type gitHosts map[string]func(*http.Request) (int, http.Header, string)

func (g gitHosts) RoundTrip(r *http.Request) (*http.Response, error) {
	answer := g[r.URL.Host]
	if answer == nil {
		return nil, errors.New("no network")
	}
	code, header, body := answer(r)
	return &http.Response{StatusCode: code, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// says always answers with body.
func says(body string) func(*http.Request) (int, http.Header, string) {
	return func(*http.Request) (int, http.Header, string) { return http.StatusOK, http.Header{}, body }
}

// ran are the commands of every host, with all their arguments and input.
type ran struct{ lines []string }

// record notes what f runs. A git that clones makes a file, and the search for clones finds origins.
func (r *ran) record(f *memfs.FS, origins ...string) {
	before := f.Command
	f.Command = func(ctx context.Context, cmd fsys.Command) (int, error) {
		line := strings.Join(cmd.Args, " ")
		if cmd.Stdin != nil {
			in, _ := io.ReadAll(cmd.Stdin)
			line += "\n" + string(in)
		}
		r.lines = append(r.lines, line)
		switch {
		case strings.Contains(line, "--get-regexp"):
			for _, o := range origins {
				fmt.Fprintf(cmd.Stdout, "remote.origin.url %s\n", o)
			}
			return 0, nil
		case slices.Contains(cmd.Args, "clone"):
			return 0, f.Create(ctx, path.Join(cmd.Args[len(cmd.Args)-1], "README"), 0o644, strings.NewReader("x"))
		}
		return before(ctx, cmd)
	}
}

// cloned are the URLs git has cloned.
func (r *ran) cloned() (urls []string) {
	for _, line := range r.lines {
		if _, rest, ok := strings.Cut(line, " clone --progress -- "); ok {
			url, _, _ := strings.Cut(rest, " ")
			urls = append(urls, url)
		}
	}
	return urls
}

type reposWorld struct {
	screen
	vault *vault.Vault
	token string
}

// startRepos starts with an account at each of hosts, all with the same token, and the open vault.
func startRepos(t *testing.T, h hosts, web gitHosts, width int, at tui.Target, names ...string) reposWorld {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	v, err := vault.New(vault.Options{Dir: filepath.Join(files.Local(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	must(t, err)
	t.Cleanup(v.Lock)
	_, err = v.Create([]byte(vaultPass))
	must(t, err)
	known, token := accounts.New(v, files.Accounts, web), rand.Text()
	for _, name := range names {
		service, _, _ := strings.Cut(name, ".")
		_, err := known.Add(store.Account{Service: service, Address: "https://" + name, Name: name}, []byte(token))
		must(t, err)
	}
	door, queue := vaulttab.New(v, files.Keys, known, h[""]), &jobs.Queue{}
	journal := &fileops.Journal{}
	s := tuitest.New(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: at, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: h.connect, View: files.FolderView, Projects: projects.Pins{Files: files}, Journal: journal, Jobs: queue, Accounts: door}),
		jobstab.Area(queue), door.Area}})
	return reposWorld{screen{s, files, journal}, v, token}
}

// listed is one of GitHub in the answer.
func listed(name, changed, more string) string {
	return fmt.Sprintf(`{"full_name":%q,"pushed_at":"%sT12:00:00Z","ssh_url":"git@example.com:%s.git","clone_url":"https://example.com/%s.git"%s}`, name, changed, name, name, more)
}

var threeRepos = "[" + strings.Join([]string{
	listed("me/tool", "2026-05-17", `,"description":"A small\ntool","private":true`),
	listed("team/site", "2026-04-02", `,"description":"The web site","fork":true`),
	listed("me/old", "2020-01-01", `,"archived":true`)}, ",") + "]"

func TestCloneFromTheList(t *testing.T) {
	device, web, log := host(t), host(t), &ran{}
	log.record(device)
	log.record(web, "https://example.com/team/site")
	s := startRepos(t, hosts{"": device, "web1": web}, gitHosts{"api.github.com": says(threeRepos)}, 120, tui.Target{Host: "web1", Path: "/srv/data"}, "github.com")
	s.Press("@")
	s.WaitFor("me/tool")
	s.Has("Enter a URL", "github.com", "private", "2026-05-17", "A small tool", "cloned, public, fork", "public, archived")
	if text := s.Text(); strings.Index(text, "me/tool") > strings.Index(text, "team/site") {
		t.Errorf("the last changed is not first:\n%s", text)
	}
	s.Type("site")
	s.Lacks("me/tool")
	s.Press("enter")
	s.Has("git@example.com:team/site.git", "SSH", "web1", "~/repos")
	// The way changes the URL, and the next clone begins with it.
	s.Press("tab")
	s.Choose(1)
	s.Has("https://example.com/team/site.git")
	s.Press("ctrl+s")
	s.WaitFor("README")
	s.Press("@")
	s.WaitFor("me/tool")
	s.Type("me/tool")
	s.Press("enter")
	s.Has("https://example.com/me/tool.git")
	s.Press("esc")
	if got := log.cloned(); !slices.Equal(got, []string{"https://example.com/team/site.git"}) {
		t.Errorf("cloned %q", got)
	}
	for _, line := range log.lines {
		if strings.Contains(line, s.token) {
			t.Errorf("a command holds the token: %s", line)
		}
	}
	if pinned, _, _ := s.files.Projects.Load(); len(pinned.Projects) != 1 || pinned.Projects[0].Host != "web1" {
		t.Errorf("pinned is %+v", pinned)
	}
}

func TestAccountsDoNotWaitForEachOther(t *testing.T) {
	limit := func(*http.Request) (int, http.Header, string) {
		return http.StatusTooManyRequests, http.Header{"Retry-After": {"90"}}, ""
	}
	web := gitHosts{"api.github.com": says(threeRepos), "gitlab.example.org": limit, "gitea.example.org": says(`{"id":7,"data":[]}`)}
	s := startRepos(t, hosts{"": host(t)}, web, 120, data, "codeberg.org", "gitlab.example.org", "gitea.example.org", "github.com")
	s.Press("@")
	s.WaitFor("me/tool")
	s.Has("codeberg.org: The Git host cannot be reached.", "gitlab.example.org: The Git host takes no more requests for", "Try again in 2 min.", "No repositories")
	s.Lacks("Asking the Git hosts")
	web["codeberg.org"] = says(`{"id":7,"data":[{"full_name":"me/late","ssh_url":"git@example.com:me/late.git"}]}`)
	s.Press("down", "down", "enter")
	s.WaitFor("me/late")
	s.Lacks("cannot be reached")
}

func TestListWithLockedVault(t *testing.T) {
	s := startRepos(t, hosts{"": host(t)}, gitHosts{"api.github.com": says(threeRepos)}, 120, data, "github.com")
	s.vault.Lock()
	s.Press("@")
	s.Has("> ", "Open the vault")
	s.Lacks("me/tool")
	s.Press("enter", "esc")
	s.Has("Open the vault")
	s.Press("enter")
	s.Type(vaultPass)
	s.Press("enter")
	s.WaitFor("me/tool")
	s.Lacks("Open the vault")
	s.Type("site")
	s.Press("enter")
	s.Has("git@example.com:team/site.git")
}

func TestURLBesideTheList(t *testing.T) {
	device, log := host(t), &ran{}
	log.record(device)
	s := startRepos(t, hosts{"": device}, gitHosts{"api.github.com": says(threeRepos)}, 120, data, "github.com")
	s.Press("@")
	s.WaitFor("me/tool")
	s.Send(tea.PasteMsg{Content: "site"})
	s.Lacks("me/tool")
	s.Send(tea.PasteMsg{Content: "https://me:secretword@example.com/other.git\n"})
	s.Has("https://example.com/other.git", "Into folder")
	s.Lacks("secretword", "HTTPS")
	s.Press("ctrl+r")
	s.WaitFor("me/tool")
	s.Type("url")
	s.Press("enter")
	s.Has("Into folder")
	s.Type("git@example.com:mine.git")
	s.Press("enter")
	s.WaitFor("README")
	if got := log.cloned(); !slices.Equal(got, []string{"git@example.com:mine.git"}) {
		t.Errorf("cloned %q", got)
	}
}

func TestListWithoutAnAccount(t *testing.T) {
	s := startRepos(t, hosts{"": host(t)}, nil, 120, data)
	s.Press("@")
	s.Has("Into folder")
	s.Press("ctrl+r")
	s.Has("Enter a URL", "Add a Git account")
	s.Press("down", "enter")
	s.Has("Git host", "GitHub", "Metadata: read")
}

// TestRefusedURL has one repository without a URL qfiles clones from, and one whose URL names someone who logs in.
func TestRefusedURL(t *testing.T) {
	s := startRepos(t, hosts{"": host(t)}, gitHosts{"api.github.com": says(`[{"full_name":"a/bad","ssh_url":"ext::sh -c id","clone_url":"--upload-pack=id"},
		{"full_name":"a/half","ssh_url":"-oProxyCommand=id","clone_url":"https://me:secretword@example.com/a/half.git"}]`)}, 120, data, "github.com")
	s.Press("@")
	s.WaitFor("a/bad")
	s.Type("a/bad")
	s.Press("enter")
	s.Has("a/bad has no URL that qfiles clones from.")
	for range "a/bad" {
		s.Press("backspace")
	}
	s.Type("half")
	s.Press("enter")
	s.Has("https://example.com/a/half.git")
	s.Lacks("secretword", "SSH")
}

func TestGoldenRepos(t *testing.T) {
	for _, width := range []int{60, 80, 120} {
		device := host(t)
		(&ran{}).record(device, "git@example.com:me/tool.git")
		s := startRepos(t, hosts{"": device}, gitHosts{"api.github.com": says(threeRepos)}, width, data, "github.com", "codeberg.org")
		s.Press("@")
		s.WaitFor("me/tool")
		s.Golden(fmt.Sprintf("repos-%d-en", width))
		if width == 80 {
			s.Type("me/tool")
			s.Press("enter")
			s.Golden("clone-repo-80-en")
			s.Press("esc")
			s.Command("language")
			s.Press("@")
			s.WaitFor("me/tool")
			s.Golden("repos-80-de")
		}
	}
}
