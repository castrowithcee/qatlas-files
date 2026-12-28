// Package releasefake serves the subset of the GitHub release API that the self-update reads and the downloads the
// installer takes, with releases signed by a test key. It is for tests and the scenario only and needs no network.
package releasefake

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/release/installer"
	"github.com/castrowithcee/qatlas-kit/release/releasetest"

	"github.com/castrowithcee/qatlas-files/internal/release"
)

// repoPath is the path of the repository below the server URL.
const repoPath = "/repos/" + release.Repository

// Release is one release to serve. Program is the content of the program.
type Release struct {
	Tag     string
	Program []byte
	// Everywhere offers it for every platform with releases, not only for this one.
	Everywhere bool
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type listed struct {
	TagName    string  `json:"tag_name"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

// Server is a running fake release server.
type Server struct {
	url       string
	downloads *releasetest.Server
	releases  []listed
	blobs     map[string][]byte
}

// fatal adapts the log to the testing.TB that the kit's test helpers take, for use outside a test.
type fatal struct{ testing.TB }

func (fatal) Cleanup(func())            {}
func (fatal) Helper()                   {}
func (fatal) Fatal(a ...any)            { log.Fatal(a...) }
func (fatal) Fatalf(f string, a ...any) { log.Fatalf(f, a...) }

// Outside returns a testing.TB that ends the process on a failure, for the scenario helper.
func Outside() testing.TB { return fatal{} }

// New starts a server with the releases, newest first as GitHub lists them. Each archive holds the program and, but for
// Windows, a manpage, and the installers trust signer. It stops when the test ends.
func New(t testing.TB, signer ssh.Signer, releases ...Release) *Server {
	t.Helper()
	s := &Server{blobs: map[string][]byte{}, downloads: releasetest.NewServer(t)}
	api := httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(api.Close)
	s.url = api.URL
	s.publish(t, signer, releases)
	for _, r := range slices.Backward(releases) {
		if !prerelease(r.Tag) {
			s.downloads.SetLatest(r.Tag)
		}
	}
	return s
}

// Offline is New without a network: the server answers only as an http.RoundTripper.
func Offline(t testing.TB, signer ssh.Signer, releases ...Release) *Server {
	t.Helper()
	s := &Server{url: "http://127.0.0.1", blobs: map[string][]byte{}}
	s.publish(t, signer, releases)
	return s
}

// RoundTrip implements http.RoundTripper.
func (s *Server) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	answer := httptest.NewRecorder()
	s.serve(answer, r)
	out := answer.Result()
	out.Request = r
	return out, nil
}

func prerelease(tag string) bool { return strings.Contains(tag, "-") }

func (s *Server) publish(t testing.TB, signer ssh.Signer, releases []Release) {
	t.Helper()
	for _, r := range releases {
		assets := build(t, signer, r)
		if s.downloads != nil {
			s.downloads.Publish(r.Tag, assets)
		}
		l := listed{TagName: r.Tag, Prerelease: prerelease(r.Tag)}
		for name, body := range assets {
			id := strconv.Itoa(len(s.blobs) + 1)
			l.Assets = append(l.Assets, asset{Name: name, URL: s.API() + "/releases/assets/" + id})
			s.blobs[id] = body
		}
		s.releases = append(s.releases, l)
	}
}

func build(t testing.TB, signer ssh.Signer, r Release) map[string][]byte {
	t.Helper()
	params := installer.Params{
		Program: release.Program, ReleasesURL: "https://github.com/" + release.Repository + "/releases",
		Namespace: release.Namespace, SignatureAsset: release.SignatureAsset, TrustedKeys: []ssh.PublicKey{signer.PublicKey()},
		Targets: []string{"linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64", "windows/amd64", "windows/arm64"},
		// As in release.json.
		PostInstall: []string{"update", release.LinksCommand},
	}
	assets := map[string][]byte{}
	for name, render := range map[string]func(installer.Params) ([]byte, error){"install.sh": installer.Shell, "install.ps1": installer.PowerShell} {
		script, err := render(params)
		if err != nil {
			t.Fatal(err)
		}
		assets[name] = script
	}
	for _, goos := range []string{"linux", "darwin", "windows"} {
		for _, goarch := range []string{"amd64", "arm64"} {
			if !r.Everywhere && (goos != runtime.GOOS || goarch != runtime.GOARCH) {
				continue
			}
			name := release.ArchiveNameFor(r.Tag, goos, goarch)
			files := []releasetest.File{{Name: "bin/" + release.Program, Body: r.Program}, {Name: release.ManEntry, Body: []byte(".TH QFILES 1 " + r.Tag + "\n")}}
			if goos == "windows" {
				files = []releasetest.File{{Name: "bin/" + release.Program + ".exe", Body: r.Program}}
			}
			assets[name] = releasetest.Archive(t, name, files...)
		}
	}
	return releasetest.Release(t, signer, release.Namespace, release.SignatureAsset, assets)
}

// API is the repository API base to give the self-update.
func (s *Server) API() string { return s.url + repoPath }

// Downloads is the releases URL to give the installer.
func (s *Server) Downloads() string { return s.downloads.URL }

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	path, _ := strings.CutPrefix(r.URL.Path, repoPath+"/releases")
	if path == "" {
		page := s.releases
		if r.URL.Query().Get("page") != "1" {
			page = []listed{}
		}
		_ = json.NewEncoder(w).Encode(page)
		return
	}
	if tag, ok := strings.CutPrefix(path, "/tags/"); ok {
		for _, x := range s.releases {
			if x.TagName == tag {
				_ = json.NewEncoder(w).Encode(x)
				return
			}
		}
	}
	if blob, ok := s.blobs[strings.TrimPrefix(path, "/assets/")]; ok {
		_, _ = w.Write(blob)
		return
	}
	http.NotFound(w, r)
}
