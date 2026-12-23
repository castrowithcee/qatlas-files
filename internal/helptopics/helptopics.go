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
		Short: "Where qfiles keeps its settings, favorites, projects and pinned tabs",
		Text:  files,
	}, {
		Name:  "shell",
		Short: "How your shell goes to the last folder when qfiles ends",
		Text:  shell,
	}, {
		Name:  "snippets",
		Short: "How you run a stored command from your shell, with qfiles snip or qsn",
		Text:  snippets,
	}}
}

const about = `qfiles is a file manager for the terminal. It brings files, an editor and Git
projects together on this machine and on hosts reached over SSH, with and
without sudo.

- qfiles: open the current folder
- qfiles <path>: open a folder or file on this machine
- qfiles <host>:<path>: open a place on a host, named as for ssh

A path named like a command needs a leading ./, and so does one with a colon
before its first slash. On Windows, C:\Users and \\server\share are places on this
machine.

Tabs you have pinned open with every start, left of the place you asked for. Pin
the active tab with the command "pin tab", which : finds.

The command line only starts qfiles, runs a snippet (qfiles snip) and looks after
the program itself. It has no commands for files: use the tools of your shell for
those.

More help:
- qfiles --help: all commands and help topics
- qfiles <command> --help: one command
- qfiles help <topic>: one help topic`

const files = `qfiles keeps its own files in ~/.qatlas/files, or in the folder named by
QFILES_DIR. On Windows ~ is your user folder, such as C:\Users\me.

Snippets, the stored commands that & lists, are in ~/.qatlas/snippets.yaml,
which the tools of the series share, or in the folder of QFILES_DIR.

To edit and synchronise yourself:
- config.yaml: settings, also on the settings page of qfiles
- favorites.yaml: bookmarks with host, path, kind (folder or file), name, tags
- projects.yaml: pinned projects with host, path, name
- tabs.yaml: pinned tabs with host, path, kind (folder, viewer, editor, project
  or history), from left to right

For this device alone:
- local/: theme and language, Git accounts without their tokens, history and
  data of the running program
- local/vault/: the encrypted vault, once you create one
- backups/: earlier versions of the files above

An entry without host is on this machine, and a path may begin with ~/. Comments
and unknown keys stay when qfiles changes a file. A file that qfiles cannot
read, or that a newer qfiles wrote, is never written: qfiles names the line and
starts with the defaults.

The program itself is elsewhere, on Windows in %LOCALAPPDATA%\Programs\qfiles\bin
unless you chose another folder. Windows keeps a program while it runs, so what
an update replaces stays there with .old in its name until the next start of
qfiles or of qfiles update.

Example for favorites.yaml:

  version: 1
  favorites:
    - host: web1
      path: /etc/nginx
      kind: folder
      tags: [web]`

const shell = `A program cannot change the folder of the shell that started it. With a small
function your shell goes to the local folder that was open last when you quit
qfiles.

Add the line for your shell to its configuration:
- bash, in ~/.bashrc: eval "$(qfiles shell-init bash)"
- zsh, in ~/.zshrc: eval "$(qfiles shell-init zsh)"
- fish, in ~/.config/fish/config.fish: qfiles shell-init fish | source
- PowerShell 7 or Windows PowerShell 5.1, in the file named by $PROFILE:
  qfiles shell-init powershell | Out-String | Invoke-Expression
  Windows PowerShell loads that file only where scripts may run, for example
  after Set-ExecutionPolicy -Scope CurrentUser RemoteSigned.

cmd.exe has no functions, so there is nothing for it.

Open a new shell and start qfiles as before. Quit with Q instead of q to stay
in the folder you came from.`

const snippets = `qfiles snip [words...] opens a list of your snippets under the input line of the
shell. It shows all of them, or those that the words filter, and typing filters
on. The screen above stays as it is.

Enter takes a snippet and asks for its values. The finished command then stands
there to read and edit, and a second Enter runs it in the current folder, with
your terminal. It runs with sh, on Windows with PowerShell without your profile.
The command stays above its output, and qfiles snip ends with the exit code of
the command. Esc or Ctrl+C leaves without running anything and ends with 0.

The list holds the snippets for that shell: on Windows those marked for
PowerShell, elsewhere all others. Windows PowerShell and PowerShell before 7.3
would take a value with a quote for several arguments of a program, so such a
line does not run there.

Nothing runs that you have not seen whole, so a snippet that asks first does not
ask here. There is no selection of files: {} stands for nothing, and the pattern
of a snippet does not filter.

A program named qsn or qsnip does the same as qfiles snip, with the same
arguments. A folder named snip opens with qfiles ./snip.

The collection is the one that & lists in qfiles, see qfiles help files.`
