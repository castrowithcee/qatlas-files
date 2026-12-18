package accounts

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// Service is a kind of Git host.
type Service string

// The kinds of Git hosts.
const (
	GitHub   Service = "github"
	GitLab   Service = "gitlab"
	Gitea    Service = "gitea"
	Forgejo  Service = "forgejo"
	Codeberg Service = "codeberg"
)

// Services are all kinds in the order the interface shows them.
var Services = []Service{GitHub, GitLab, Codeberg, Forgejo, Gitea}

// Title is the name of s, the same in every language.
func (s Service) Title() string {
	return map[Service]string{GitHub: "GitHub", GitLab: "GitLab", Gitea: "Gitea", Forgejo: "Forgejo", Codeberg: "Codeberg"}[s]
}

// Address is where s is for most people, empty for one that everybody runs on their own.
func (s Service) Address() string {
	return map[Service]string{GitHub: "https://github.com", GitLab: "https://gitlab.com", Codeberg: "https://codeberg.org"}[s]
}

// The reasons why an address is none; test for them with errors.Is.
var (
	ErrNoAddress = errors.New("this is no address of a Git host")
	// ErrPlain means that a token would go over the network unencrypted.
	ErrPlain = errors.New("http is only for this device")
)

// ParseAddress reads the address of a Git host as a person types it, with or without https://, and returns it as
// store.Account keeps it.
func ParseAddress(text string) (string, error) {
	text = strings.TrimSpace(text)
	if !strings.Contains(text, "://") {
		text = "https://" + text
	}
	u, err := url.Parse(text)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		strings.ContainsAny(u.Hostname(), " %") {
		return "", ErrNoAddress
	}
	switch u.Scheme {
	case "https":
	case "http":
		if ip := net.ParseIP(u.Hostname()); !strings.EqualFold(u.Hostname(), "localhost") && (ip == nil || !ip.IsLoopback()) {
			return "", ErrPlain
		}
	default:
		return "", ErrNoAddress
	}
	u.Host = strings.ToLower(u.Host)
	return strings.TrimRight((&url.URL{Scheme: u.Scheme, Host: u.Host}).String()+u.EscapedPath(), "/"), nil
}

// HostOf is the host in an address, with its port.
func HostOf(address string) string {
	if u, err := url.Parse(address); err == nil {
		return u.Host
	}
	return address
}

// api is the address of the API of s at address. GitHub has it beside the pages only on a server of one's own.
func (s Service) api(address string) string {
	switch s {
	case GitHub:
		if host := HostOf(address); host == "github.com" || strings.HasSuffix(host, ".ghe.com") {
			return "https://api." + host
		}
		return address + "/api/v3"
	case GitLab:
		return address + "/api/v4"
	}
	return address + "/api/v1"
}

// sign puts token into the header of a request. net/http takes nothing but a string, so this one copy stays until Go
// frees it.
func (s Service) sign(h http.Header, token []byte) {
	switch s {
	case GitHub:
		h.Set("Authorization", "Bearer "+string(token))
		h.Set("Accept", "application/vnd.github+json")
		h.Set("X-GitHub-Api-Version", "2022-11-28")
	case GitLab:
		h.Set("PRIVATE-TOKEN", string(token))
	default:
		h.Set("Authorization", "token "+string(token))
	}
}

// onlyReads reports whether a right of a token is none but to read.
func (s Service) onlyReads(right string) bool {
	switch s {
	case GitHub:
		return strings.HasPrefix(right, "read:") || right == "user:email"
	case GitLab:
		return strings.HasPrefix(right, "read_") || right == "openid" || right == "profile" || right == "email"
	}
	return strings.HasPrefix(right, "read:") || right == "public-only"
}
