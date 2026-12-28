// Package store keeps the files of qfiles on this device: config.yaml, favorites.yaml, projects.yaml and tabs.yaml,
// which a person may edit and synchronise, and the folder local, which belongs to this device alone. No secret belongs in
// any of them.
package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/configfile"
)

// DirEnv names the variable that moves the folder.
const DirEnv = "QFILES_DIR"

// ignore keeps what belongs to one device out of a Git repository made of the folder.
const ignore = "# Written once by qfiles; change it as you like.\n/local/\n/backups/\n*.lock\n"

// Dir is the folder of qfiles on this device. It may not exist yet.
func Dir() (string, error) {
	if dir := os.Getenv(DirEnv); dir != "" {
		return filepath.Abs(dir)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".qatlas", "files"), nil
}

// Store is the folder with its files. Every read goes to the disk, so a change by hand or by another qfiles counts
// at once.
type Store struct {
	Config    *File[Config]
	Favorites *File[Favorites]
	Projects  *File[Projects]
	// Tabs are the pinned tabs.
	Tabs       *File[Tabs]
	Appearance *File[Appearance]
	// FolderView is how folders show.
	FolderView *File[FolderView]
	// Suggested are the projects qfiles has offered to pin.
	Suggested *File[Projects]
	// Keys are the SSH keys in the vault of this device.
	Keys *File[Keys]
	// Accounts are the accounts at Git hosts whose tokens are in the vault of this device.
	Accounts *File[Accounts]
	// Updates is what this device remembers about updates.
	Updates *File[Updates]
	dir     string
}

// Open prepares the folder dir, private to the user. It reads none of the files.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(LocalDir(dir), 0o700); err != nil {
		return nil, err
	}
	if err := configfile.WriteNewPrivateFile(filepath.Join(dir, ".gitignore"), []byte(ignore)); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	s := &Store{dir: dir}
	var errs [10]error
	s.Config, errs[0] = newFile(filepath.Join(dir, "config.yaml"), configFormat)
	s.Favorites, errs[1] = newFile(filepath.Join(dir, "favorites.yaml"), favoritesFormat)
	s.Projects, errs[2] = newFile(filepath.Join(dir, "projects.yaml"), projectsFormat)
	s.Appearance, errs[3] = newFile(filepath.Join(LocalDir(dir), "tui.yaml"), appearanceFormat)
	s.FolderView, errs[4] = newFile(filepath.Join(LocalDir(dir), "folders.yaml"), folderViewFormat)
	s.Suggested, errs[5] = newFile(filepath.Join(LocalDir(dir), "suggested.yaml"), projectsFormat)
	s.Keys, errs[6] = newFile(filepath.Join(LocalDir(dir), "keys.yaml"), keysFormat)
	s.Accounts, errs[7] = newFile(filepath.Join(LocalDir(dir), "accounts.yaml"), accountsFormat)
	s.Tabs, errs[8] = newFile(filepath.Join(dir, "tabs.yaml"), tabsFormat)
	s.Updates, errs[9] = newFile(filepath.Join(LocalDir(dir), "updates.yaml"), updatesFormat)
	return s, errors.Join(errs[:]...)
}

// Check reads every file and returns what is wrong with each.
func (s *Store) Check() []error {
	var out []error
	add := func(err error) {
		if err != nil {
			out = append(out, err)
		}
	}
	_, _, err := s.Config.Load()
	add(err)
	_, _, err = s.Favorites.Load()
	add(err)
	_, _, err = s.Projects.Load()
	add(err)
	_, _, err = s.Tabs.Load()
	add(err)
	_, _, err = s.Appearance.Load()
	add(err)
	_, _, err = s.FolderView.Load()
	add(err)
	_, _, err = s.Suggested.Load()
	add(err)
	_, _, err = s.Keys.Load()
	add(err)
	_, _, err = s.Accounts.Load()
	add(err)
	_, _, err = s.Updates.Load()
	add(err)
	return out
}

// Local is the folder for what belongs to this device alone: the appearance, the history and data of the runtime.
func (s *Store) Local() string { return LocalDir(s.dir) }

// LocalDir is Store.Local of the folder dir.
func LocalDir(dir string) string { return filepath.Join(dir, "local") }
