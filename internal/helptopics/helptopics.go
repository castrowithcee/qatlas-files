// Package helptopics holds the help topics that ship inside the binary.
package helptopics

import "github.com/castrowithcee/qatlas-kit/helptopics"

// All returns the topics in the order a newcomer reads them.
func All() []helptopics.Topic {
	return []helptopics.Topic{{
		Name:  "about",
		Short: "What qfiles is and what it is for",
		Text:  about,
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
