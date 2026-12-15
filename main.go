// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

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
	return tui.Run(os.Stdout, os.Environ(), tui.Options{
		Store: files,
		Root:  os.Geteuid() == 0,
		Newer: cli.NewerRelease(),
		Start: tui.Target{Host: host, Path: path},
		Areas: []func(*tui.Shell) tui.Area{
			folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}}),
			viewer.Area(viewer.Options{Connect: connect}), settings.Area(files),
		},
	})
}

// connect reaches this device only, as long as qfiles has no way to others.
func connect(_ context.Context, host string) (fsys.FS, error) {
	if host != "" {
		return nil, fmt.Errorf("qfiles cannot reach %s: other hosts are not supported yet", host)
	}
	return local.New(), nil
}
