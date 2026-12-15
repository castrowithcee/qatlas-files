// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// cleanupTime is how long jobs may remove their unfinished files when qfiles quits.
const cleanupTime = 10 * time.Second

func main() {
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
	background := &jobs.Queue{}
	defer background.Close(cleanupTime)
	return tui.Run(os.Stdout, os.Environ(), tui.Options{
		Store: files,
		Root:  os.Geteuid() == 0,
		Newer: cli.NewerRelease(),
		Start: tui.Target{Host: host, Path: path},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}, Jobs: background}), jobstab.Area(background), settings.Area(files), vaulttab.New(secrets).Area},
	})
}

// connect reaches this device only, as long as qfiles has no way to others.
func connect(_ context.Context, host string) (fsys.FS, error) {
	if host != "" {
		return nil, fmt.Errorf("qfiles cannot reach %s: other hosts are not supported yet", host)
	}
	return local.New(), nil
}
