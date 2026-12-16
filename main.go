// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/guard"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	guardtab "github.com/castrowithcee/qatlas-files/internal/tui/guard"
	remote "github.com/castrowithcee/qatlas-files/internal/tui/hosts"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/quick"
	searchtab "github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	sudotab "github.com/castrowithcee/qatlas-files/internal/tui/sudo"
	trashtab "github.com/castrowithcee/qatlas-files/internal/tui/trash"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// cleanupTime is how long jobs may remove their unfinished files when qfiles quits.
const cleanupTime = 10 * time.Second

func main() {
	if ssh.Helping() {
		os.Exit(ssh.Help(os.Args[1:], os.Stdout))
	}
	var open cli.Open
	if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd())) {
		open = openTUI
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, open))
}

func openTUI(host, path string) error {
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
	return tui.Run(os.Stdout, os.Environ(), tui.Options{
		Store: files,
		Root:  os.Geteuid() == 0,
		Newer: cli.NewerRelease(), Update: update(),
		Start: tui.Target{Host: host, Path: path},
		Leave: leave(),
		Areas: areas(parts{files, secrets, unsaved, copies, hosts, rights, visits, background}),
	})
}

// parts are what the areas of the interface share.
type parts struct {
	files   *store.Store
	secrets *vault.Vault
	unsaved *recovery.Store
	copies  *external.Copies
	hosts   *ssh.Pool
	rights  *sudo.Keeper
	// visits is nil where the history cannot be read.
	visits     *history.History
	background *jobs.Queue
}

// areas are all areas of the interface, the first one with the kind of tab it starts with.
func areas(p parts) []func(*tui.Shell) tui.Area {
	places := quick.New(quick.Options{Files: p.files, History: p.visits, Hosts: p.hosts.Hosts})
	system := guard.New()
	reach := connect(p.hosts, p.rights, system)
	door := vaulttab.New(p.secrets, p.files.Keys, local.New())
	p.hosts.AttachKeys(door.Keys())
	pins := projects.Pins{Files: p.files}
	return []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: reach, View: p.files.FolderView, Projects: pins, Visit: places.Visit, Missing: places.Missing, Journal: &fileops.Journal{}, Jobs: p.background, Project: project.ActOpen}),
		commands.Area(commands.Options{Connect: reach, Shell: shell(p.hosts)}),
		places.Area, viewer.Area(viewer.Options{Connect: reach}),
		project.Area(project.Options{Connect: reach, Jobs: p.background, Projects: pins, File: editor.Kind, Shell: commands.ActShell}),
		searchtab.Area(searchtab.Options{Connect: reach, Folder: folder.Kind, File: editor.Kind}),
		// From here on the order is that of the navigation.
		remote.Area(p.hosts), jobstab.Area(p.background),
		trashtab.Area(trashtab.Options{Connect: reach, Jobs: p.background, Root: func(host string) bool { return p.rights.State(host).Open }}),
		editor.Area(editor.Options{Connect: reach, Folder: folder.Kind, Unsaved: p.unsaved, Unlock: door.Need, Copies: p.copies, Config: p.files.Config}),
		door.Area, settings.Area(p.files), sudotab.Area(p.rights), guardtab.Area(system),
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
func shell(hosts *ssh.Pool) func(context.Context, string, string) (tea.ExecCommand, error) {
	return func(ctx context.Context, host, dir string) (tea.ExecCommand, error) {
		if host == "" {
			return local.Shell(dir), nil
		}
		return hosts.Host(host).Shell(ctx, dir)
	}
}

// connect returns the access to a host, the same one for every tab.
func connect(hosts *ssh.Pool, rights *sudo.Keeper, system *guard.Keeper) func(context.Context, string) (fsys.FS, error) {
	var mu sync.Mutex
	known := map[string]fsys.FS{"": system.FS("", rights.FS("", local.New(), sudo.Device{}))}
	return func(ctx context.Context, host string) (fsys.FS, error) {
		if host != "" {
			if err := hosts.Connect(ctx, host); err != nil {
				return nil, err
			}
		}
		mu.Lock()
		defer mu.Unlock()
		if known[host] == nil {
			h := hosts.Host(host)
			known[host] = system.FS(host, rights.FS(host, sftp.New(h), h))
		}
		return known[host], nil
	}
}
