package accounts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Repo is a repository an account may read. Its texts come from the Git host.
type Repo struct {
	// Name is the name with that of its owner, such as group/tool.
	Name, About             string
	Private, Archived, Fork bool
	Changed                 time.Time
	// SSH and HTTPS are its URLs as git.ParseSource returns them, each empty where that refuses it.
	SSH, HTTPS string
}

// ErrMore means that an account has more repositories than Repos asks for.
var ErrMore = errors.New("there are more repositories")

const (
	// maxPages bounds the pages of an account, so that no Git host keeps qfiles asking for ever.
	maxPages = 200
	// maxPage is far more than a page of repositories takes.
	maxPage  = 16 << 20
	maxAbout = 200
	maxName  = 400
)

// repoAnswer is a repository in the words of GitHub, Gitea and Forgejo first, then in those of GitLab.
type repoAnswer struct {
	Name          string `json:"full_name"`
	About         string `json:"description"`
	Private, Fork bool
	Archived      bool
	Pushed        *time.Time `json:"pushed_at"`
	Updated       time.Time  `json:"updated_at"`
	SSH           string     `json:"ssh_url"`
	HTTPS         string     `json:"clone_url"`

	Path       string         `json:"path_with_namespace"`
	Visibility string         `json:"visibility"`
	Source     map[string]any `json:"forked_from_project"`
	Active     time.Time      `json:"last_activity_at"`
	LabSSH     string         `json:"ssh_url_to_repo"`
	LabHTTPS   string         `json:"http_url_to_repo"`
}

func (r repoAnswer) repo(s Service) Repo {
	out := Repo{Name: r.Name, About: r.About, Private: r.Private, Archived: r.Archived, Fork: r.Fork, Changed: r.Updated, SSH: address(r.SSH), HTTPS: address(r.HTTPS)}
	switch {
	case s == GitLab:
		out = Repo{Name: r.Path, About: r.About, Private: r.Visibility != "public", Archived: r.Archived, Fork: r.Source != nil, Changed: r.Active,
			SSH: address(r.LabSSH), HTTPS: address(r.LabHTTPS)}
	case s == GitHub && r.Pushed != nil:
		out.Changed = *r.Pushed
	}
	out.Name, out.About = short(out.Name, maxName), short(strings.Join(strings.Fields(out.About), " "), maxAbout)
	return out
}

// address checks a URL of an answer as if someone had typed it. Credentials in it are dropped.
func address(url string) string {
	s, err := git.ParseSource(url)
	if err != nil {
		return ""
	}
	return s.URL
}

// Repos asks for the repositories account may read, those of its organisations and groups too, with the last changed
// first. It hands each page to each as soon as it is there. The vault has to be open.
func (a *Accounts) Repos(ctx context.Context, account store.Account, each func([]Repo)) error {
	token, err := a.token(account)
	if err != nil {
		return err
	}
	defer clear(token)
	s := Service(account.Service)
	path, err := a.repoPath(ctx, account, token)
	if err != nil {
		return err
	}
	// A repository that changes meanwhile comes again on a later page.
	seen := map[string]bool{}
	for page := 1; page <= maxPages; page++ {
		found, more, err := a.repoPage(ctx, account, token, fmt.Sprintf("%s&page=%d", path, page))
		if err != nil {
			return err
		}
		var repos []Repo
		for _, one := range found {
			if r := one.repo(s); r.Name != "" && !seen[r.Name] {
				seen[r.Name] = true
				repos = append(repos, r)
			}
		}
		each(repos)
		if !more {
			return nil
		}
	}
	return ErrMore
}

// repoPath is the question for the repositories, without the number of the page.
func (a *Accounts) repoPath(ctx context.Context, account store.Account, token []byte) (string, error) {
	switch Service(account.Service) {
	case GitHub:
		return "/user/repos?sort=pushed&per_page=100", nil
	case GitLab:
		return "/projects?membership=true&order_by=last_activity_at&per_page=100", nil
	}
	// Only the search of Gitea and Forgejo sorts, and it wants the number of the user.
	var user struct{ ID int64 }
	if _, err := a.get(ctx, account, token, "/user", maxAnswer, &user); err != nil {
		return "", err
	}
	if user.ID <= 0 {
		return "", ErrAddress
	}
	return fmt.Sprintf("/repos/search?uid=%d&sort=updated&order=desc&limit=50", user.ID), nil
}

// repoPage reads one page and reports whether another follows.
func (a *Accounts) repoPage(ctx context.Context, account store.Account, token []byte, path string) (found []repoAnswer, more bool, err error) {
	var header http.Header
	if s := Service(account.Service); s == GitHub || s == GitLab {
		header, err = a.get(ctx, account, token, path, maxPage, &found)
	} else {
		var result struct{ Data []repoAnswer }
		header, err = a.get(ctx, account, token, path, maxPage, &result)
		found = result.Data
	}
	// The address of the next page stays unused, since the token goes to that of the account alone.
	return found, strings.Contains(strings.Join(header.Values("Link"), ","), `rel="next"`), err
}
