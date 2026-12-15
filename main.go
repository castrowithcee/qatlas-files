// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	remote "github.com/castrowithcee/qatlas-files/internal/tui/hosts"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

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
	secrets, err := vault.New(vault.Options{Dir: filepath.Join(files.Local(), "vault"), Idle: func() time.Duration {
		// Without a readable file these are the defaults.
		config, _, _ := files.Config.Load()
		return config.VaultIdle()
	}})
	if err != nil {
		return err
	}
	defer secrets.Lock()
	hosts, err := ssh.NewPool()
	if err != nil {
		return err
	}
	defer hosts.Close()
	return tui.Run(os.Stdout, os.Environ(), tui.Options{
		Store: files,
		Root:  os.Geteuid() == 0,
		Newer: cli.NewerRelease(),
		Start: tui.Target{Host: host, Path: path},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect(hosts), View: files.FolderView, Projects: projects.Pins{Files: files}, Journal: &fileops.Journal{}}),
			commands.Area(commands.Options{Connect: connect(hosts), Shell: shell(hosts)}), remote.Area(hosts), settings.Area(files), vaulttab.New(secrets).Area},
	})
}

// shell returns the shell of the user in a folder of a host.
func shell(hosts *ssh.Pool) func(context.Context, string, string) (tea.ExecCommand, error) {
	return func(ctx context.Context, host, dir string) (tea.ExecCommand, error) {
		if host == "" {
			return local.Shell(dir), nil
		}
		return nil, fmt.Errorf("qfiles cannot open a shell on %s yet", host)
	}
}

// connect returns the access to a host. Others than this device show no files yet.
func connect(hosts *ssh.Pool) func(context.Context, string) (fsys.FS, error) {
	return func(ctx context.Context, host string) (fsys.FS, error) {
		if host == "" {
			return local.New(), nil
		}
		if err := hosts.Connect(ctx, host); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("connected to %s, but qfiles cannot show the files there yet", host)
	}
}
