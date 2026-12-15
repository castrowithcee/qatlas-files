// Package releasefake serves the subset of the GitHub release API that the self-update reads and the downloads the
// installer takes, with releases signed by a test key. It is for tests and the scenario only and needs no network.
package releasefake

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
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

// Release is one release to serve. Program is the content of the program for this platform.
type Release struct {
	Tag     string
	Program []byte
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
	api       *httptest.Server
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

// New starts a server with the releases, newest first as GitHub lists them. Each archive holds the program and a
// manpage, and install.sh trusts signer. It stops when the test ends.
func New(t testing.TB, signer ssh.Signer, releases ...Release) *Server {
	t.Helper()
	s := &Server{blobs: map[string][]byte{}, downloads: releasetest.NewServer(t)}
	s.api = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.api.Close)
	for _, r := range releases {
		assets := build(t, signer, r)
		s.downloads.Publish(r.Tag, assets)
		l := listed{TagName: r.Tag, Prerelease: strings.Contains(r.Tag, "-")}
		for name, body := range assets {
			id := strconv.Itoa(len(s.blobs) + 1)
			l.Assets = append(l.Assets, asset{Name: name, URL: s.API() + "/releases/assets/" + id})
			s.blobs[id] = body
		}
		s.releases = append(s.releases, l)
	}
	return s
}

func build(t testing.TB, signer ssh.Signer, r Release) map[string][]byte {
	t.Helper()
	script, err := installer.Shell(installer.Params{
		Program: release.Program, ReleasesURL: "https://github.com/" + release.Repository + "/releases",
		Namespace: release.Namespace, SignatureAsset: release.SignatureAsset, TrustedKeys: []ssh.PublicKey{signer.PublicKey()},
		Targets: []string{"linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64"},
	})
	if err != nil {
		t.Fatal(err)
	}
	name := release.ArchiveName(r.Tag)
	archive := releasetest.Archive(t, name, releasetest.File{Name: "bin/" + release.Program, Body: r.Program},
		releasetest.File{Name: release.ManEntry, Body: []byte(".TH QFILES 1 " + r.Tag + "\n")})
	return releasetest.Release(t, signer, release.Namespace, release.SignatureAsset,
		map[string][]byte{name: archive, "install.sh": script})
}

// API is the repository API base to give the self-update.
func (s *Server) API() string { return s.api.URL + repoPath }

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
