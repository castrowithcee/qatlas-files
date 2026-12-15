package git

import (
	"errors"
	"net/url"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// Source is a checked URL to clone from.
type Source struct {
	// URL is what git gets and keeps. It never holds credentials.
	URL string
	// Name is the name git would give the folder.
	Name string
	// Login says that the URL named who logs in. URL lacks it then, also where it was only a name.
	Login bool
	// secret is who logs in where; nil where the URL names no password.
	secret *secret
}

// secret holds the credentials a URL named, for the one clone only.
type secret struct {
	// host is the scheme and the host they are for.
	host, user, password string
}

// WithLogin returns s with the credentials of o where s names none itself and both are for the same host.
func (s Source) WithLogin(o Source) Source {
	if s.secret == nil && o.secret != nil && strings.HasPrefix(s.URL, o.secret.host+"/") {
		s.secret = o.secret
	}
	return s
}

// The reasons ParseSource refuses a URL.
var (
	// ErrSource is a form qfiles does not clone from. Some forms of git start programs.
	ErrSource = errors.New("the URL must begin with https:// or ssh://, or read user@host:path")
	// ErrSourceExtra is a URL with a query or a fragment.
	ErrSourceExtra = errors.New("the URL must not hold ? or #")
	// ErrSourcePassword is a password ssh would not take.
	ErrSourcePassword = errors.New("ssh takes no password from a URL")
)

// shortForm is user@host:path, with an IPv6 address in brackets. Nothing in it can pass for an option.
var shortForm = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._+-]*@(\[[0-9A-Fa-f:.]+\]|[A-Za-z0-9_][A-Za-z0-9._-]*):([^-:].*)$`)

// hostName is the host of a URL, without its port.
var hostName = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9._-]*|[0-9A-Fa-f:.]+)$`)

// ParseSource checks typed. The errors never repeat it, since it may hold a password.
func ParseSource(typed string) (Source, error) {
	typed = strings.TrimSpace(typed)
	if strings.ContainsFunc(typed, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) {
		return Source{}, ErrSource
	}
	if m := shortForm.FindStringSubmatch(typed); m != nil && !strings.Contains(typed, "://") {
		return named(Source{URL: typed}, m[2])
	}
	u, err := url.Parse(typed)
	if err != nil || u.Opaque != "" || !hostName.MatchString(u.Hostname()) {
		return Source{}, ErrSource
	}
	if u.RawQuery != "" || u.ForceQuery || strings.Contains(typed, "#") {
		return Source{}, ErrSourceExtra
	}
	switch u.Scheme {
	case "https":
		return overHTTPS(u)
	case "ssh":
		return overSSH(u)
	}
	return Source{}, ErrSource
}

func overSSH(u *url.URL) (Source, error) {
	if _, has := u.User.Password(); has {
		return Source{}, ErrSourcePassword
	}
	if u.User != nil && !shortForm.MatchString(u.User.Username()+"@host:path") {
		return Source{}, ErrSource
	}
	return named(Source{URL: u.String()}, u.EscapedPath())
}

// overHTTPS takes out who logs in. A name without a password may be a token as well, so git does not get it either.
func overHTTPS(u *url.URL) (Source, error) {
	out := Source{Login: u.User != nil}
	user := u.User.Username()
	if password, has := u.User.Password(); has {
		if strings.ContainsFunc(user+password, unicode.IsControl) {
			return Source{}, ErrSource
		}
		out.secret = &secret{host: "https://" + u.Host, user: user, password: password}
	}
	u.User = nil
	out.URL = u.String()
	return named(out, u.EscapedPath())
}

// named finds the name for the folder in the path of the repository.
func named(s Source, at string) (Source, error) {
	at = strings.TrimSuffix(strings.TrimRight(at, "/"), "/.git")
	s.Name = strings.TrimSuffix(path.Base(at), ".git")
	if strings.Trim(at, "/") == "" {
		return Source{}, ErrSource
	}
	if s.Name == "." || s.Name == ".." || s.Name == "/" || s.Name == "~" {
		s.Name = ""
	}
	return s, nil
}

// hide takes the credentials out of text.
func (s *secret) hide(text string) string {
	if s == nil {
		return text
	}
	for _, one := range []string{s.password, url.QueryEscape(s.password), url.PathEscape(s.password)} {
		if one != "" {
			text = strings.ReplaceAll(text, one, "***")
		}
	}
	return text
}
