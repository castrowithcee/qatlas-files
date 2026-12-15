// Command qfiles is a terminal file manager for local and remote hosts.
package main

import (
	"os"

	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	remote "github.com/castrowithcee/qatlas-files/internal/tui/hosts"
	"github.com/castrowithcee/qatlas-files/internal/tui/place"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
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
		Areas: []func(*tui.Shell) tui.Area{place.Area, remote.Area(hosts), settings.Area(files)},
	})
}
