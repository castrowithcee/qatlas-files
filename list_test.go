package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-kit/snippets"
	gossh "golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall/hostinstalltest"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/sshkeys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/hosts"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	trashtab "github.com/castrowithcee/qatlas-files/internal/tui/trash"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// screens are all screens of qfiles, the one list for every check that asks for each of them. TestScreenList fails for
// a dialog, a form, a list or a kind of tab that is missing here.
//
// A tab opens from a folder, as for a person, since what it leads to depends on that. Only a window starts with the
// tab under it, which saves time.
func screens() []screen {
	var out []screen
	for _, some := range [][]screen{frameScreens(), folderScreens(), fileScreens(), projectScreens(), pageScreens(), questionScreens()} {
		out = append(out, some...)
	}
	return out
}

func page(id string, world func(*world), keys ...string) screen {
	return screen{id: id, world: world, keys: keys}
}

func window(id string, world func(*world), keys ...string) screen {
	return screen{id: id, window: true, world: world, keys: keys}
}

func frameScreens() []screen {
	inEditor := func(w *world) { w.at(editor.Kind, work+"/notes.txt") }
	release := func(err error) func(*world) {
		return func(w *world) {
			w.opts.Update = func(context.Context) (tui.Release, error) {
				return tui.Release{Installed: "v1.0.0", Version: "v1.1.0", Others: 1, Install: func(context.Context) (error, error) { return nil, nil }}, err
			}
		}
	}
	versions := func(loses []tui.Unreadable) func(*world) {
		return func(w *world) {
			w.opts.ChangeVersion = func(context.Context) (tui.VersionList, error) {
				return tui.VersionList{Entries: []tui.VersionEntry{{Version: "v1.2.0-rc.1", Prerelease: true}, {Version: "v1.1.0", Installed: true}, {Version: "v1.0.0", Older: true}},
					Choose: func(_ context.Context, version string) (tui.Change, error) {
						return tui.Change{Installed: "v1.1.0", Version: version, Older: true, Others: 1, Loses: loses,
							Unreadable: []tui.Unreadable{{Format: "tabs.yaml", Holds: "the pinned tabs"}},
							Install:    func(context.Context) (error, error) { return nil, nil }}, nil
					}}, nil
			}
		}
	}
	return []screen{
		page("files", nil, "ctrl+]"),
		window("menu", nil, "m"), window("help", nil, "?"), window("actions", nil, "k"), window("commands", nil, ":"),
		window("contextmenu", nil, menu),
		window("tabs", nil, "t", "f3"),
		window("messages", brokenConfig, `"`),
		window("leave", inEditor, "'x", "ctrl+]"), window("quit", nil, "e", "'x", "ctrl+pgup", "q"),
		window("update", release(nil), "U"), window("update/done", release(nil), "U", "y"),
		window("update/failed", release(errors.New("the invented server is away")), "U"),
		window("update/versions", versions(nil), ":", "'change version", "enter"),
		window("update/change", versions(nil), ":", "'change version", "enter", "down", "down", "enter"),
		window("update/loses", versions([]tui.Unreadable{{Format: "tabs.yaml", Holds: "the pinned tabs"}}), ":", "'change version", "enter", "down", "down", "enter"),
	}
}

// brokenConfig makes qfiles warn at the start, so that the messages hold one.
func brokenConfig(w *world) {
	path := w.files.Config.Path()
	w.must(os.MkdirAll(filepath.Dir(path), 0o700))
	w.must(os.WriteFile(path, []byte("- broken\n"), 0o600))
}

// onWindows makes this device one with Windows, where the user has every right from the folder.
func onWindows(w *world) {
	w.device.Windows = true
	w.folder(w.device, "/C:", "/C:/work", "/C:/work/docs")
	w.write(w.device, "/C:/work/notes.txt", "notes\n")
	w.at("", "/C:/work/notes.txt")
}

func folderScreens() []screen {
	noTrash := func(w *world) { w.write(w.device, memfs.HomeDir+"/.local", "") }
	// Only a name that is wider than the terminal shows whether lines wrap.
	longName := func(w *world) {
		w.write(w.device, work+"/notes.txt of a journey that took longer than anyone thought", "")
	}
	notRenamed := func(w *world) {
		w.device.Before = func(_ context.Context, op fsys.Op, _ string) error {
			if op == fsys.OpRename {
				return fsys.ErrNoSpace
			}
			return nil
		}
	}
	packed := func(w *world) {
		var out bytes.Buffer
		to := zip.NewWriter(&out)
		for _, name := range []string{"docs/guide.txt", "readme"} {
			f, err := to.Create(name)
			w.must(err)
			_, err = f.Write([]byte("text\n"))
			w.must(err)
		}
		w.must(to.Close())
		w.write(w.device, plain+"/packed.zip", out.String())
		w.at("", plain+"/packed.zip/")
	}
	pinned := func(w *world) { w.must(projects.Pins{Files: w.files}.Pin(store.Place{Path: work}, "Work")) }
	marked := func(w *world) {
		w.must(w.files.Favorites.Update(func(f *store.Favorites) error {
			f.Favorites = []store.Favorite{{Location: store.Location{Path: plain}, Kind: store.Folder, Name: "Plain", Tags: []string{"old"}},
				{Location: store.Location{Path: work + "/gone"}, Kind: store.Folder, Name: "Gone"}}
			return nil
		}))
		var err error
		w.visits, err = history.Open(w.files.Local())
		w.must(err)
	}
	return []screen{
		page("folder", func(w *world) {
			w.must(w.files.FolderView.Update(func(v *store.FolderView) error { v.Preview = true; return nil }))
		}), page("folder/dual", nil, "D"), page("folder/inside", packed, "down"),
		window("folder/newfile", nil, "n"), window("folder/newfolder", nil, "N"), window("folder/link", nil, "l"), window("folder/rename", nil, "r"),
		page("rename", longName, "space", "down", "space", "r"), page("rename/find", longName, "space", "down", "space", "r", "ctrl+f", "'t"),
		window("rename/preview", nil, "space", "down", "space", "r", "'x", "ctrl+s"), window("rename/failed", notRenamed, "space", "down", "space", "r", "'x", "ctrl+s", "y"),
		window("folder/go", nil, "g"), window("folder/view", nil, "V"), window("folder/clone", nil, "@"), window("folder/repos", unlocked, "@"), window("folder/archive", nil, "M"),
		window("folder/pin", nil, "+"), window("folder/unpin", pinned, "+"),
		window("folder/attributes", nil, "a"), window("folder/security", onWindows, "a"), window("folder/losing", onWindows, "a", "pgdown", "enter", "down", "down", "down", "enter", "ctrl+s"),
		window("folder/checksum", nil, ":", "'checksum", "enter"), window("folder/below", nil, "home", "a", "space", "tab", "'root", "ctrl+s"),
		window("folder/conflict", nil, "c", "u", "up", "enter", "v"),
		window("folder/notrash", noTrash, "d"), window("folder/undo", nil, "d", "alt+z"),
		window("quick", marked, "o"), window("quick/remove", marked, "o", "ctrl+x"), window("quick/edit", marked, "o", "f7"),
		window("quick/gone", marked, "o", "down", "enter"), window("quick/favorite", nil, "*"),
	}
}

func fileScreens() []screen {
	open := func(kind tui.Kind) func(*world) { return func(w *world) { w.at(kind, work+"/notes.txt") } }
	program := func(script string) func(*world) {
		return func(w *world) {
			name := filepath.Join(w.dir, "program")
			w.must(os.WriteFile(name, []byte(script+"\n"), 0o600))
			w.must(w.files.Config.Update(func(c *store.Config) error {
				c.Programs = []store.Program{{Name: "Invented", Command: "/bin/sh " + name}}
				return nil
			}))
			w.refused = work + "/notes.txt"
		}
	}
	// Both folders have one file of the same size, so that there is content to compare.
	alike := func(w *world) { w.write(w.device, plain+"/ready.txt", "other\n") }
	// An unsaved change as an earlier qfiles would have left it.
	left := func(w *world) {
		earlier := recovery.New(filepath.Join(w.files.Local(), "unsaved"), w.secrets)
		for _, name := range []string{"notes.txt", "ready.txt"} {
			slot := earlier.Slot(name)
			w.must(slot.Keep(slot.Next(), recovery.Change{Path: work + "/" + name}, recovery.Content{Text: []byte("other text\n")}))
		}
		earlier.Close()
	}
	outside := func(id string, world func(*world)) screen {
		s := window(id, world, "j", "end", "enter")
		s.programs = true
		return s
	}
	return []screen{
		page("editor", nil, "e"), page("editor/find", nil, "e", "ctrl+f", "'line"),
		window("editor/newfile", nil, "f7"), window("editor/saveas", open(editor.Kind), "f6"),
		window("editor/conflict", open(editor.Kind), "f6", "ctrl+u", "'"+work+"/ready.txt", "enter"),
		window("editor/reload", open(editor.Kind), "'x", "f4", "/", "'load|laden", "enter", "enter"),
		window("editor/openwith", program("exit 0"), "j"), outside("editor/stillopen", program("exit 0")),
		outside("editor/notsaved", program(`printf '\377' >> "$1"`)),
		page("compare", nil, "space", "down", "space", "="), window("compare/search", nil, "space", "down", "space", "=", "/"),
		page("comparefolders", alike, "u", "space", "up", "space", "="),
		window("comparefolders/side", alike, "u", "space", "up", "space", "=", "down", "down", "down", "down", "down", "c"),
		page("usage", nil, "u", "end", "%"), page("usage/below", nil, "u", "end", "%", "down", "enter"),
		page("usage/closed", func(w *world) { w.at("", "/") }, "%"),
		page("viewer", nil, "W"), page("viewer/found", nil, "W", "/", "'line", "enter"),
		window("viewer/search", open(viewer.Kind), "/"), window("viewer/go", open(viewer.Kind), "g"),
		page("output", nil, "!", "'print", "enter"), page("output/running", nil, "!", "'wait", "enter"), window("output/run", nil, "!"),
		window("snippets", snippetsKept, "&"), window("snippets/save", nil, "!", "ctrl+s"),
		page("search", nil, "S", "'no"), page("grep", nil, "E", "'line", "enter"), window("grep/query", nil, "E"),
		page("unsaved", left),
		window("unsaved/compare", left, "v"), window("unsaved/discard", left, "d"),
	}
}

func projectScreens() []screen {
	with := func(change func(*programs)) func(*world) {
		return func(w *world) {
			w.at(project.Kind, work)
			if change != nil {
				change(w.programs)
			}
		}
	}
	plain := with(nil)
	refuses := func(command string) func(*world) { return with(func(p *programs) { p.refuses = command }) }
	noTrash := func(w *world) { plain(w); w.write(w.device, memfs.HomeDir+"/.local", "") }
	return []screen{
		page("blame", nil, ":", "'blame", "enter"), page("blame/older", nil, ":", "'blame", "enter", "b"),
		page("blame/found", nil, ":", "'blame", "enter", "/", "'line", "enter"), window("blame/search", nil, ":", "'blame", "enter", "/"),
		page("project", nil, "G"), page("project/file", nil, "G", "down"), page("project/commit", nil, "G", "K", "'  a message that is far too long for a narrow terminal"), page("diff", nil, "G", "down", "down", "enter"),
		page("history", nil, "G", "h"), page("history/commit", nil, "G", "h", "enter"), window("history/message", plain, "h", "enter", "i"),
		page("range", nil, "G", "h", "space", "down", "space", "="), page("range/branches", plain, "B", "down", "ctrl+r"),
		window("project/branches", plain, "B"), window("project/branch", plain, "n"),
		window("project/switch", refuses("checkout"), "B", "down", "enter"), window("project/refused", refuses("fetch"), "F"),
		window("project/discard", plain, "end", "d"), window("project/errors", noTrash, "end", "space", "up", "up", "space", "d", "y"),
		window("project/amend", plain, "A"),
		window("project/hooks", with(func(p *programs) { p.says = "the hook says hello" }), "K", "'x", "ctrl+s"),
		window("project/notcommitted", refuses("commit"), "K", "'x", "ctrl+s"),
	}
}

// snippetsKept puts a collection with two snippets beside the store of the world.
func snippetsKept(w *world) {
	file, err := w.opts.Store.Snippets()
	w.must(err)
	w.must(file.Apply(snippets.Add(snippets.Snippet{Name: "lines", Command: "wc -l {}"}), snippets.Add(snippets.Snippet{Name: "size", Command: "du -sh {}"})))
}

func pageScreens() []screen {
	ran := func(w *world) {
		title := func(name string) func() string { return func() string { return "Copy " + name } }
		w.background.Add(jobs.Spec{Title: title("broken"), Run: func(_ context.Context, p *jobs.Progress) error {
			p.Fail(work+"/broken", errors.New("the disk is full"))
			return nil
		}})
		w.background.Add(jobs.Spec{Title: title("slow"), Run: func(ctx context.Context, _ *jobs.Progress) error { <-ctx.Done(); return ctx.Err() }})
	}
	thrown := func(w *world) {
		bin, err := trash.Open(context.Background(), w.device, true)
		w.must(err)
		for _, name := range []string{"new.txt", "ready.txt"} {
			_, err := bin.Put(context.Background(), work+"/"+name)
			w.must(err)
		}
	}
	changed := func(w *world) {
		w.outside = func() {
			w.must(os.WriteFile(w.files.Config.Path(), []byte("version: 1\nclone_dir: ~/other\n"), 0o600))
		}
	}
	older := on(hosts.Kind, func(w *world) {
		w.must(hostinstalltest.Put(context.Background(), w.network.files["web"], "v0.1.0"))
	})
	return []screen{
		page("hosts", on(hosts.Kind, nil)), window("hosts/other", on(hosts.Kind, nil), "n"), page("hosts/installed", older, "I", "esc"),
		window("hosts/install", on(hosts.Kind, nil), "I"), window("hosts/path", on(hosts.Kind, nil), "I", "y"),
		window("hosts/remove", older, ":", "'remove qfiles", "enter"),
		page("jobs", on(jobstab.Kind, ran), "home"), window("jobs/output", on(jobstab.Kind, ran), "end", "enter"),
		page("trash", on(trashtab.Kind, thrown)), window("trash/delete", on(trashtab.Kind, thrown), "d"),
		page("settings", on(settings.Kind, nil)), page("settings/edited", on(settings.Kind, nil), "enter", "down", "enter", shrunk), window("settings/changed", on(settings.Kind, changed), "enter", "down", "enter", outside, "ctrl+s", shrunk),
		page("vault", on(vaulttab.Kind, nil)), page("vault/locked", on(vaulttab.Kind, locked)), page("vault/open", on(vaulttab.Kind, unlocked)),
		window("vault/passphrase", on(vaulttab.Kind, nil), "n"), window("vault/again", on(vaulttab.Kind, nil), "n", "'x", "enter"),
		window("vault/unlock", on(vaulttab.Kind, locked), "ctrl+l"), window("vault/current", on(vaulttab.Kind, unlocked), "p", "'x", "enter", "'x", "enter"),
		window("vault/renew", on(vaulttab.Kind, unlocked), "g"), window("vault/recovery", on(vaulttab.Kind, unlocked), "g", "y"),
		window("vault/delete", on(vaulttab.Kind, unlocked), "d"), window("vault/newkey", on(vaulttab.Kind, unlocked), "n"),
		window("vault/import", on(vaulttab.Kind, unlocked), "I"), window("vault/keysecret", on(vaulttab.Kind, unlocked), "I", "'id", "enter"),
		window("vault/need", nil, ":", "'add git account", "enter"), window("vault/account", on(vaulttab.Kind, unlocked), ":", "'add git account", "enter"),
		window("vault/token", on(vaulttab.Kind, unlocked), ":", "'add git account", "enter", "ctrl+s"),
		window("vault/asking", on(vaulttab.Kind, unlocked), ":", "'add git account", "enter", "ctrl+s", "'slow", "enter"),
		window("vault/wide", on(vaulttab.Kind, unlocked), ":", "'add git account", "enter", "ctrl+s", "'wide", "enter"),
		window("vault/accounts", on(vaulttab.Kind, unlocked), ":", "'check git account", "enter"),
		window("vault/forget", on(vaulttab.Kind, unlocked), ":", "'remove git account", "enter", "enter"),
		window("vault/public", on(vaulttab.Kind, unlocked), "i"), window("vault/hosts", on(vaulttab.Kind, unlocked), "h"),
	}
}

// questionScreens are the questions of a host.
func questionScreens() []screen {
	asks := func(kind ssh.QuestionKind, text string) func(*world) {
		return on(hosts.Kind, func(w *world) { w.network.questions = []ssh.Question{{Kind: kind, Text: text}} })
	}
	denied := func(password bool) func(*world) {
		return func(w *world) { w.at("", closed); w.sudo.password = password }
	}
	deniedByWindows := func(w *world) {
		onWindows(w)
		w.device.Before = func(_ context.Context, op fsys.Op, name string) error {
			if op == fsys.OpList && name == "/C:/work/docs" {
				return fsys.ErrPermission
			}
			return nil
		}
		w.at("", "/C:/work/docs")
	}
	return []screen{
		page("folder/sudo", nil, "g", "ctrl+u", "'"+closed, "enter", "y", "b"),
		window("sudo", denied(false)), window("sudo/password", denied(true)), window("sudo/windows", deniedByWindows),
		window("system", func(w *world) { w.at("", "/etc/motd") }, "n", "'x", "enter"),
		window("hosts/trust", asks(ssh.Trust, "The key is new.\nSHA256:invented\nContinue?"), "enter"),
		window("hosts/confirm", asks(ssh.Confirm, "Allow the use of the key?"), "enter"),
		window("hosts/notice", asks(ssh.Notice, "Touch the key."), "enter"),
		window("hosts/login", asks(ssh.Secret, "Password of user@web:"), "enter"),
	}
}

// on starts with a page instead of a folder.
func on(kind tui.Kind, change func(*world)) func(*world) {
	return func(w *world) {
		w.at(kind, "")
		if change != nil {
			change(w)
		}
	}
}

func (w *world) at(kind tui.Kind, name string) { w.opts.Start = tui.Target{Kind: kind, Path: name} }

// sshKey is an invented SSH key, the same each time, without and with a passphrase.
var sshKey = sync.OnceValue(func() (text struct{ plain, secret []byte }) {
	key := ed25519.NewKeyFromSeed(make([]byte, ed25519.SeedSize))
	plain, err := gossh.MarshalPrivateKey(key, "")
	if err != nil {
		panic(err)
	}
	secret, err := gossh.MarshalPrivateKeyWithPassphrase(key, "", []byte(passphrase))
	if err != nil {
		panic(err)
	}
	text.plain, text.secret = pem.EncodeToMemory(plain), pem.EncodeToMemory(secret)
	return text
})

func unlocked(w *world) {
	_, err := w.secrets.Create([]byte(passphrase))
	w.must(err)
	keys := sshkeys.New(w.secrets, w.files.Keys, func(context.Context) error { return nil })
	_, err = keys.Import("laptop", []string{"web"}, sshKey().plain, nil)
	w.must(err)
	_, err = accounts.New(w.secrets, w.files.Accounts, nil).Add(store.Account{Service: string(accounts.GitHub), Address: accounts.GitHub.Address(), Name: "mine"}, []byte("invented"))
	w.must(err)
	w.folder(w.device, memfs.HomeDir+"/.ssh")
	w.write(w.device, memfs.HomeDir+"/.ssh/id", string(sshKey().secret))
}

// gitHost is GitHub without a network. It never answers the token "slow", and any other one may write.
type gitHost struct{}

func (gitHost) RoundTrip(r *http.Request) (*http.Response, error) {
	if strings.HasSuffix(r.Header.Get("Authorization"), "slow") {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}
	answer := `{"login":"someone"}`
	if r.URL.Path == "/user/repos" {
		answer = `[{"full_name":"someone/tool","description":"A tool with more words than a narrow terminal has room for","private":true,"archived":true,"fork":true,
			"pushed_at":"2026-05-17T12:00:00Z","ssh_url":"git@example.com:someone/tool.git","clone_url":"https://example.com/someone/tool.git"},
			{"full_name":"someone/other","pushed_at":"2026-05-16T12:00:00Z","ssh_url":"git@example.com:someone/other.git","clone_url":"https://example.com/someone/other.git"}]`
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"X-Oauth-Scopes": {"repo"}}, Body: io.NopCloser(strings.NewReader(answer)), Request: r}, nil
}

func locked(w *world) {
	unlocked(w)
	w.secrets.Lock()
	if w.secrets.State() != vault.Locked {
		panic("the vault is open")
	}
}
