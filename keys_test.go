package main

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/compare"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/rename"
	searchtab "github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/usage"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// startAll starts the interface with all its areas in an empty folder. Everything lies in folders of the test.
func startAll(t *testing.T, width, height int) (*tuitest.Screen, *tui.Shell) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	files := tuitest.Store(t, filepath.Join(home, "qfiles"))
	secrets, err := openVault(files)
	if err != nil {
		t.Fatal(err)
	}
	hosts, err := ssh.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	unsaved, copies, background := recovery.New(filepath.Join(files.Local(), "unsaved"), secrets), &external.Copies{}, &jobs.Queue{}
	rights := sudo.New(func() time.Duration { return 0 })
	t.Cleanup(func() {
		background.Close(time.Second)
		rights.Close()
		hosts.Close()
		copies.Close()
		unsaved.Close()
		secrets.Lock()
	})
	var shell *tui.Shell
	all := areas(parts{files: files, secrets: secrets, unsaved: unsaved, copies: copies, device: local.New(), root: sudo.Device{},
		hosts: connections{hosts}, rights: rights, background: background})
	first := all[0]
	all[0] = func(s *tui.Shell) tui.Area { shell = s; return first(s) }
	return tuitest.New(t, tuitest.Plain, width, height, tui.Options{Store: files, Start: tui.Target{Path: fsys.ParsePath(t.TempDir())}, Areas: all}), shell
}

// sameMeaning names the actions that mean the same in different tabs.
var sameMeaning = [][]kit.ActionID{
	{"folder.forward", "viewer.next", "output.next", "compare.next", "project.blame.next"}, {"viewer.prev", "output.prev", "compare.prev", "project.blame.prev"}, {"folder.go", "viewer.go"}, {"folder.parent", "usage.parent"},
	{"viewer.follow", "output.follow"}, {"folder.compare", "compare.contents", "project.compare"}, {"viewer.wrap", "output.wrap"}, {"folder.hidden", "search.hidden"},
	{"folder.back", "project.blame.back"},
}

func TestOneMeaningForEachCharacter(t *testing.T) {
	_, shell := startAll(t, 100, 30)
	tabs := []tui.Kind{folder.Kind, viewer.Kind, editor.Kind, commands.Kind, searchtab.Kind, searchtab.ContentKind, project.Kind, project.KindDiff, project.KindHistory, project.KindBlame, project.KindRange, compare.Kind, compare.KindFolders, rename.Kind, usage.Kind}
	meanings := map[string]map[kit.ActionID]bool{}
	for _, a := range shell.Keys("").Actions() {
		if a.Level == kit.LevelConfirm || a.Level == kit.LevelHelp ||
			len(a.Pages) > 0 && !slices.ContainsFunc(tabs, func(k tui.Kind) bool { return slices.Contains(a.Pages, string(k)) }) {
			continue
		}
		id := a.ID
		for _, group := range sameMeaning {
			if slices.Contains(group, id) {
				id = group[0]
			}
		}
		for _, key := range a.DefaultKeys {
			if utf8.RuneCountInString(key) != 1 {
				continue
			}
			if meanings[key] == nil {
				meanings[key] = map[kit.ActionID]bool{}
			}
			meanings[key][id] = true
		}
	}
	for key, actions := range meanings {
		if len(actions) > 1 {
			t.Errorf("%q means %v", key, slices.Sorted(maps.Keys(actions)))
		}
	}
	if len(meanings) < 40 {
		t.Errorf("only %d characters have an action", len(meanings))
	}
}
