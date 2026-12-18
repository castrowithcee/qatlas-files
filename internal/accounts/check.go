package accounts

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/castrowithcee/qatlas-kit/httpx"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// The reasons why a Git host does not answer as it should; test for them with errors.Is.
var (
	// ErrToken means that the token is wrong, has expired or was revoked.
	ErrToken = errors.New("the Git host does not accept the token")
	// ErrRights means that the token may not even do what qfiles needs.
	ErrRights = errors.New("the token may not read enough")
	// ErrAddress means that no such Git host is at the address.
	ErrAddress = errors.New("there is no such Git host at this address")
	// ErrCertificate means that this device does not trust the certificate of the Git host.
	ErrCertificate = errors.New("this device does not trust the certificate of the Git host")
	// ErrBusy means that the Git host takes no more requests for now.
	ErrBusy = errors.New("the Git host takes no more requests for now")
	// ErrAway means that the Git host cannot be reached or has trouble itself.
	ErrAway = errors.New("the Git host cannot be reached")
)

// Found is what a Git host says about a token.
type Found struct {
	// User is who the token belongs to.
	User string
	// Extra are the rights that go beyond reading. Without one the token only reads, or the Git host does not tell.
	Extra []string
}

const (
	// maxAnswer is far more than any answer to Check takes.
	maxAnswer = 1 << 20
	// maxWord and maxExtra bound what the interface shows of an answer.
	maxWord  = 60
	maxExtra = 8
)

// Trim returns token without the blanks around it, as part of the same bytes.
func Trim(token []byte) []byte { return bytes.TrimSpace(token) }

// Try asks the Git host of account who token belongs to and what it may do. It keeps nothing.
func (a *Accounts) Try(ctx context.Context, account store.Account, token []byte) (Found, error) {
	// Anything else is no token, and no header can carry it.
	if len(token) == 0 || bytes.ContainsFunc(token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return Found{}, ErrToken
	}
	s := Service(account.Service)
	var user struct{ Login, Username string }
	header, err := a.get(ctx, account, token, "/user", maxAnswer, &user)
	if err != nil {
		return Found{}, err
	}
	found := Found{User: plain(user.Login)}
	if s == GitLab {
		found.User = plain(user.Username)
	}
	if found.User == "" {
		return Found{}, ErrAddress
	}
	rights, err := a.rights(ctx, account, token, header)
	if err != nil {
		return Found{}, err
	}
	for _, r := range rights {
		if r = plain(r); r != "" && !s.onlyReads(r) && len(found.Extra) < maxExtra {
			found.Extra = append(found.Extra, r)
		}
	}
	return found, nil
}

// Check is Try with the token in the vault, which has to be open.
func (a *Accounts) Check(ctx context.Context, account store.Account) (Found, error) {
	token, err := a.token(account)
	if err != nil {
		return Found{}, err
	}
	defer clear(token)
	return a.Try(ctx, account, token)
}

// token is that of account in the vault. The caller overwrites it.
func (a *Accounts) token(account store.Account) ([]byte, error) {
	e, err := a.vault.Get(account.ID)
	if err != nil {
		return nil, err
	}
	// The ID comes from a file that can be edited, and nothing but a token may go to a Git host.
	if e.Kind != vault.GitToken {
		clear(e.Data)
		return nil, vault.ErrNotFound
	}
	return e.Data, nil
}

// rights returns what the Git host tells about the rights of the token, nil where it tells nothing. header is that of
// the answer about the user.
func (a *Accounts) rights(ctx context.Context, account store.Account, token []byte, header http.Header) ([]string, error) {
	switch Service(account.Service) {
	case GitHub:
		// Only a classic token has scopes.
		return strings.Split(header.Get("X-OAuth-Scopes"), ","), nil
	case GitLab:
		var self struct{ Scopes []string }
		_, err := a.get(ctx, account, token, "/personal_access_tokens/self", maxAnswer, &self)
		return self.Scopes, unlessSilent(err)
	}
	// Gitea and Forgejo list no rights. A right qfiles does not ask for shows in an answer it needs, and newer versions
	// name all rights of the token where they refuse.
	var answer json.RawMessage
	_, err := a.get(ctx, account, token, "/notifications/new", maxAnswer, &answer)
	var no *refusal
	switch {
	case err == nil:
		return []string{"notification"}, nil
	case errors.As(err, &no):
		_, scopes, _ := strings.Cut(no.said, "token scope=")
		return strings.Split(scopes, ","), nil
	}
	return nil, unlessSilent(err)
}

// unlessSilent drops an err that only means that a Git host does not tell the rights.
func unlessSilent(err error) error {
	if errors.Is(err, ErrRights) || errors.Is(err, ErrAddress) || errors.Is(err, ErrToken) {
		return nil
	}
	return err
}

// refusal is ErrRights with the words of the Git host, which are foreign text.
type refusal struct{ said string }

func (*refusal) Error() string        { return ErrRights.Error() }
func (*refusal) Is(target error) bool { return target == ErrRights }

// get reads path of the API of account into out, limit bytes at most.
func (a *Accounts) get(ctx context.Context, account store.Account, token []byte, path string, limit int64, out any) (http.Header, error) {
	s := Service(account.Service)
	// The file with the accounts can be edited, so its addresses are checked again.
	address, err := ParseAddress(account.Address)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.api(address)+path, nil)
	if err != nil {
		return nil, ErrNoAddress
	}
	req.Header.Set("User-Agent", "qfiles")
	s.sign(req.Header, token)
	res, err := a.client.Do(req)
	if err != nil {
		return nil, unreached(ctx, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNoContent {
		return nil, refused(res)
	}
	if res.StatusCode == http.StatusNoContent {
		return res.Header, nil
	}
	if err := httpx.ReadJSON("ask", "the Git host", res.Body, limit, out); err != nil {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		return nil, ErrAddress
	}
	return res.Header, nil
}

// unreached says why there is no answer.
func unreached(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	var untrusted *tls.CertificateVerificationError
	var authority x509.UnknownAuthorityError
	var name x509.HostnameError
	var invalid x509.CertificateInvalidError
	if errors.As(err, &untrusted) || errors.As(err, &authority) || errors.As(err, &name) || errors.As(err, &invalid) {
		return ErrCertificate
	}
	var lookup *net.DNSError
	if errors.As(err, &lookup) && lookup.IsNotFound {
		return ErrAddress
	}
	return ErrAway
}

// refused says what an answer without success means.
func refused(res *http.Response) error {
	switch code := res.StatusCode; {
	case code == http.StatusUnauthorized:
		return ErrToken
	case code == http.StatusTooManyRequests || code == http.StatusForbidden && (res.Header.Get("X-RateLimit-Remaining") == "0" || res.Header.Get("Retry-After") != ""):
		return &busy{pause(res.Header, time.Now())}
	case code == http.StatusForbidden:
		var said struct{ Message string }
		body, _ := io.ReadAll(io.LimitReader(res.Body, httpx.ErrorBodyLimit))
		_ = json.Unmarshal(body, &said)
		return &refusal{said.Message}
	case code >= http.StatusInternalServerError:
		return fmt.Errorf("%w: status %d", ErrAway, code)
	}
	return ErrAddress
}

// busy is ErrBusy with the time the Git host asks to wait, 0 where it names none.
type busy struct{ wait time.Duration }

func (*busy) Error() string        { return ErrBusy.Error() }
func (*busy) Is(target error) bool { return target == ErrBusy }

// Wait is how long the Git host asks to wait after err, 0 where it says nothing.
func Wait(err error) time.Duration {
	var b *busy
	if errors.As(err, &b) {
		return b.wait
	}
	return 0
}

// pause reads how long to wait: as seconds, or as the time of day GitHub and GitLab name.
func pause(h http.Header, now time.Time) time.Duration {
	if seconds, err := strconv.ParseInt(h.Get("Retry-After"), 10, 32); err == nil {
		return max(time.Duration(seconds)*time.Second, 0)
	}
	reset, err := strconv.ParseInt(cmp.Or(h.Get("X-RateLimit-Reset"), h.Get("RateLimit-Reset")), 10, 64)
	if err != nil {
		return 0
	}
	return max(time.Unix(reset, 0).Sub(now), 0)
}

// plain makes a short line of foreign text.
func plain(text string) string { return short(text, maxWord) }

func short(text string, limit int) string {
	text = strings.TrimSpace(strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return -1
		}
		return r
	}, text))
	if r := []rune(text); len(r) > limit {
		return string(r[:limit]) + "…"
	}
	return text
}
