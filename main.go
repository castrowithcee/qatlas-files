// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/archives"
	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/admin"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/guard"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/compare"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	guardtab "github.com/castrowithcee/qatlas-files/internal/tui/guard"
	remote "github.com/castrowithcee/qatlas-files/internal/tui/hosts"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/quick"
	"github.com/castrowithcee/qatlas-files/internal/tui/rename"
	searchtab "github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	sudotab "github.com/castrowithcee/qatlas-files/internal/tui/sudo"
	trashtab "github.com/castrowithcee/qatlas-files/internal/tui/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui/usage"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// cleanupTime is how long jobs may remove their unfinished files when qfiles quits.
const cleanupTime = 10 * time.Second

func main() {
	// The process with administrator rights on Windows never comes here, see package admin.
	if ssh.Helping() {
		os.Exit(ssh.Help(os.Args[1:], os.Stdout))
	}
	var open cli.Open
	var pick cli.Pick
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		open, pick = openTUI, pickSnippet
	}
	os.Exit(cli.Run(cli.Args(os.Args[0], os.Args[1:]), os.Stdout, os.Stderr, open, pick))
}

func pickSnippet(all []snippets.Snippet, loadErr error, filter string) (string, bool, error) {
	return commands.Pick(os.Stdin, os.Stdout, os.Environ(), all, loadErr, filter)
}

func openTUI(host, path string) error {
	admin.Guard()
	dir, err := store.Dir()
	if err != nil {
		return err
	}
	files, err := store.Open(dir)
	if err != nil {
		return err
	}
	secrets, err := openVault(files)
	if err != nil {
		return err
	}
	defer secrets.Lock()
	unsaved := recovery.New(filepath.Join(files.Local(), "unsaved"), secrets)
	defer unsaved.Close()
	copies := &external.Copies{}
	defer copies.Close()
	hosts, err := ssh.NewPool()
	if err != nil {
		return err
	}
	defer hosts.Close()
	rights := sudo.New(func() time.Duration {
		config, _, _ := files.Config.Load()
		return time.Duration(config.Sudo)
	})
	defer rights.Close()
	visits, err := history.Open(files.Local())
	if err != nil {
		// qfiles works without its history, but a person should know why the list of visited folders stays empty.
		fmt.Fprintln(os.Stderr, "qfiles: "+err.Error())
	} else {
		defer visits.Close()
	}
	background := &jobs.Queue{}
	defer background.Close(cleanupTime)
	newer := cli.NewerRelease()
	device, root := local.New(), sudo.Starter(sudo.Device{})
	if device.Can(fsys.WindowsNames) {
		root = sudo.Window{}
	}
	return tui.Run(os.Stdout, os.Environ(), tui.Options{
		Store: files,
		Root:  os.Geteuid() == 0, Admin: errors.Is(admin.Available(), admin.ErrElevated),
		Newer: newer, Version: cli.Version(), Update: update(), ChangeVersion: changeVersion(),
		Start: tui.Target{Host: host, Path: path},
		Leave: leave(),
		Areas: areas(parts{files: files, secrets: secrets, unsaved: unsaved, copies: copies, device: device, root: root, hosts: connections{hosts},
			rights: rights, visits: visits, background: background, announce: newer != nil,
			releases: hostinstall.Source{Version: cli.Version(), API: release.API(), Keys: release.TrustedKeys()}}),
	})
}

// parts are what the areas of the interface share.
type parts struct {
	files   *store.Store
	secrets *vault.Vault
	unsaved *recovery.Store
	copies  *external.Copies
	// device reaches the files of this device, and root gets more rights on it.
	device fsys.FS
	root   sudo.Starter
	hosts  pool
	rights *sudo.Keeper
	// web carries requests to Git hosts; nil is the transport of Go.
	web http.RoundTripper
	// visits is nil where the history cannot be read.
	visits     *history.History
	background *jobs.Queue
	// releases are what can be installed on a host. The list of hosts names a newer one by itself with announce.
	releases hostinstall.Source
	announce bool
}

// pool holds the connections to remote hosts.
type pool interface {
	remote.Connections
	AttachKeys(ssh.Keys)
	Connect(ctx context.Context, host string) error
	// Reach returns the way to the files of a connected host, and what starts sudo there.
	Reach(host string) (fsys.FS, sudo.Starter)
	// Session is another value after each new connection to host.
	Session(host string) any
	Shell(ctx context.Context, host, dir string) (tea.ExecCommand, error)
	Program(ctx context.Context, host, path string) (tea.ExecCommand, error)
}

// connections are the hosts ssh reaches.
type connections struct{ *ssh.Pool }

func (c connections) Reach(host string) (fsys.FS, sudo.Starter) {
	h := c.Host(host)
	return sftp.New(h), h
}

func (c connections) Shell(ctx context.Context, host, dir string) (tea.ExecCommand, error) {
	return c.Host(host).Shell(ctx, dir)
}

func (c connections) Program(ctx context.Context, host, path string) (tea.ExecCommand, error) {
	return c.Host(host).Program(ctx, path)
}

// areas are all areas of the interface, the first one with the kind of tab it starts with.
func areas(p parts) []func(*tui.Shell) tui.Area {
	places := quick.New(quick.Options{Files: p.files, History: p.visits, Hosts: p.hosts.Hosts})
	system := guard.New()
	reach := connect(p, system)
	shelf, journal := &folder.Shelf{}, &fileops.Journal{}
	comparisons := compare.New(reach, shelf)
	names := rename.New(rename.Options{Connect: reach, Journal: journal, Jobs: p.background})
	door := vaulttab.New(p.secrets, p.files.Keys, accounts.New(p.secrets, p.files.Accounts, p.web), p.device)
	p.hosts.AttachKeys(door.Keys())
	pins := projects.Pins{Files: p.files}
	return []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: reach, View: p.files.FolderView, Projects: pins, Visit: places.Visits(history.Folder, ""), Missing: places.Missing, Journal: journal, Jobs: p.background, Compare: comparisons.Files, CompareFolders: comparisons.Folders, Rename: names.Open, Shelf: shelf, Project: project.ActOpen, Programs: &archives.Programs{Session: p.hosts.Session}, Accounts: door}),
		commands.Area(commands.Options{Connect: reach, Shell: shell(p.hosts),
			Snippets: p.files.Snippets, Draft: p.files.SnippetDraft, Forget: p.files.Forget}),
		places.Area, viewer.Area(viewer.Options{Connect: reach, Visit: places.Visits(history.File, viewer.Kind), Missing: places.Missing}), comparisons.Area, names.Area,
		usage.Area(usage.Options{Connect: reach, Journal: journal, Jobs: p.background}),
		project.Area(project.Options{Connect: reach, Visit: places.Visits(history.Project, project.Kind), Missing: places.Missing, Jobs: p.background, Projects: pins, File: editor.Kind, Shell: commands.ActShell}),
		searchtab.Area(searchtab.Options{Connect: reach, Folder: folder.Kind, File: editor.Kind}),
		// From here on the order is that of the navigation.
		remote.Area(remote.Options{Connections: p.hosts, Connect: reach, Releases: p.releases, Announce: p.announce, Jobs: p.background, Program: p.hosts.Program}),
		jobstab.Area(p.background),
		trashtab.Area(trashtab.Options{Connect: reach, Jobs: p.background, Root: func(host string) bool { return p.rights.State(host).Open }}),
		editor.Area(editor.Options{Connect: reach, Visit: places.Visits(history.File, editor.Kind), Missing: places.Missing, Folder: folder.Kind, Unsaved: p.unsaved, Unlock: door.Need, Copies: p.copies, Config: p.files.Config}),
		door.Area, settings.Area(p.files, p.device.Can(fsys.WindowsNames)), sudotab.Area(p.rights), guardtab.Area(system),
	}
}

func openVault(files *store.Store) (*vault.Vault, error) {
	return vault.New(vault.Options{Dir: filepath.Join(files.Local(), "vault"), Idle: func() time.Duration {
		// Without a readable file these are the defaults.
		config, _, _ := files.Config.Load()
		return config.VaultIdle()
	}})
}

// update hands the self-update of the command line to the interface.
func update() func(context.Context) (tui.Release, error) {
	find := cli.Update()
	if find == nil {
		return nil
	}
	return func(ctx context.Context) (tui.Release, error) {
		r, err := find(ctx)
		return tui.Release(r), err
	}
}

// leave tells the function of shell-init where to go. It is nil where that function did not start qfiles.
func leave() func(string) {
	file := os.Getenv(cli.LastFolderEnv)
	if file == "" {
		return nil
	}
	return func(dir string) {
		// The function made the file; without it there is nobody to tell.
		f, err := os.OpenFile(file, os.O_WRONLY|os.O_TRUNC, 0)
		if err == nil {
			_, err = f.WriteString(dir)
			err = errors.Join(err, f.Close())
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "qfiles: "+err.Error())
		}
	}
}

// shell returns the shell of the user in a folder of a host.
func shell(hosts pool) func(context.Context, string, string) (tea.ExecCommand, error) {
	return func(ctx context.Context, host, dir string) (tea.ExecCommand, error) {
		if host == "" {
			own, err := local.Shell(dir)
			if err != nil {
				return nil, err
			}
			return own, nil
		}
		return hosts.Shell(ctx, host, dir)
	}
}

// connect returns the access to a host, the same one for every tab.
func connect(p parts, system *guard.Keeper) func(context.Context, string) (fsys.FS, error) {
	var mu sync.Mutex
	known := map[string]fsys.FS{"": archive.New(system.FS("", p.rights.FS("", p.device, p.root)))}
	return func(ctx context.Context, host string) (fsys.FS, error) {
		if host != "" {
			if err := p.hosts.Connect(ctx, host); err != nil {
				return nil, err
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if known[host] == nil {
			files, root := p.hosts.Reach(host)
			known[host] = archive.New(system.FS(host, p.rights.FS(host, files, root)))
		}
		return known[host], nil
	}
}
