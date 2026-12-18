---
title: Folders
order: 2
keywords: [files, columns, sort, select, preview, host, path, hidden, dual, options, checksum, sha256]
screens: [folder, folder/dual, folder/sudo, folder/go, folder/view, folder/checksum]
---
# Moving around

- {enter} or a second click opens the marked folder, or the marked file in the editor, and so does {edit} for a file. {folder.view} only shows the file, such as a log that grows.
- {folder.parent} goes to the folder above, and so does a click on the path.
- {folder.back} and {folder.forward} go through the folders you have seen.
- {folder.go} asks for a path, see below.
- {back} stops a folder that is still loading. Where entries are selected, it clears the selection first and goes back the next time.
- {reload} reads it again.

# Go to path

- {folder.go} opens a form with the path of this folder. Type another one, such as `/etc`, a name below this folder or `host:/path` for a folder on another host. Folders are suggested as you type.
- {save} or the button opens it, and the form closes. {back} closes it and nothing changes.

# What the list shows

- {search} filters the list by name.
- A click on a column title sorts by it. The line under the list shows the order and changes it with a click.
- {folder.options} opens a list of all options of the view: what to sort by, the order, folders first, hidden entries and the columns. {enter} turns the marked option on or changes it, and it applies at once to this folder. {back} closes the list.
- {folder.hidden} shows hidden entries at once. qfiles keeps all of this for the next start.
- An `r` before a name marks an entry that its permissions keep you from changing.
- A `⧵` in a name stands for a backslash.

# Selecting

- {toggle} or a click on the box selects an entry. The selection stays when you go to another folder.
- {back} or a click on `clear selection` under the list clears the selection.
- {folder.range} starts a range at the marked entry, and once more ends it.
- The line under the list counts the selection with its size. The content of folders is not part of it.

# Two folders

- {folder.split} shows a second folder beside the first one. {next} or a click goes to the other.
- Each can lie on a host of its own. The other folder is where copies and moves go.
- {folder.compare} shows how the marked files of both folders differ, or two files you select in one folder.
- {info} shows or hides the details of the marked entry with the start of its content. This needs a wide terminal.

# Checksums

- `checksum` in the command search ({command}) computes the SHA-256 checksums of the selected files, or of the marked one. It runs in the background, and the area Jobs shows how far it is.
- A dialog then shows each name with its checksum. `copy` puts them on the clipboard: the checksum alone for one file, and for several the lines that `sha256sum -c` checks.
- On another host its own `sha256sum` or `shasum` does it, so that the files stay there. Where it has none or your rights do not do, qfiles reads the file itself.
- A file that changes meanwhile gets no checksum.
