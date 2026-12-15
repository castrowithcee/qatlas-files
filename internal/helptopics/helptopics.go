// Package helptopics holds the help topics that ship inside the binary.
package helptopics

import "github.com/castrowithcee/qatlas-kit/helptopics"

// All returns the topics in the order a newcomer reads them.
func All() []helptopics.Topic {
	return []helptopics.Topic{{
		Name:  "about",
		Short: "What qfiles is and what it is for",
		Text:  about,
	}, {
		Name:  "files",
		Short: "Where qfiles keeps its settings, favorites and projects",
		Text:  files,
	}}
}

const about = `qfiles is a file manager for the terminal. It brings files, an editor and Git
projects together on this machine and on hosts reached over SSH, with and
without sudo.

- qfiles: open the current folder
- qfiles <path>: open a folder or file on this machine
- qfiles <host>:<path>: open a place on a host, named as for ssh

A path named like a command needs a leading ./, and so does one with a colon
before its first slash.

The command line only starts qfiles and looks after the program itself. It has
no commands for files: use the tools of your shell for those.

More help:
- qfiles --help: all commands and help topics
- qfiles <command> --help: one command
- qfiles help <topic>: one help topic`

const files = `qfiles keeps its own files in ~/.qatlas/files, or in the folder named by
QFILES_DIR.

To edit and synchronise yourself:
- config.yaml: settings, also on the settings page of qfiles
- favorites.yaml: bookmarks with host, path, kind (folder or file), name, tags
- projects.yaml: pinned projects with host, path, name

For this device alone:
- local/: theme and language, history and data of the running program
- local/vault/: the encrypted vault, once you create one
- backups/: earlier versions of the files above

An entry without host is on this machine, and a path may begin with ~/. Comments
and unknown keys stay when qfiles changes a file. A file that qfiles cannot
read, or that a newer qfiles wrote, is never written: qfiles names the line and
starts with the defaults.

Example for favorites.yaml:

  version: 1
  favorites:
    - host: web1
      path: /etc/nginx
      kind: folder
      tags: [web]`
