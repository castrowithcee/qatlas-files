---
title: Folders
order: 2
keywords: [git, clone, project, branch, pin, files, columns, sort, select, preview, host, path, permissions, owner, chmod, chown]
screens: [folder]
---
# Moving around

- {enter} or a second click opens the marked folder, or the marked file in the editor, and so does {edit} for a file. {folder.view} only shows the file, such as a log that grows.
- {folder.parent} goes to the folder above, and so does a click on the path.
- {folder.back} and {folder.forward} go through the folders you have seen.
- {folder.go} asks for a path. `host:/path` opens a folder on another host.
- {back} stops a folder that is still loading. Where entries are selected, it clears the selection first and goes back the next time.
- {reload} reads it again.

# What the list shows

- {search} filters the list by name.
- A click on a column title sorts by it. The line under the list shows the order and changes it with a click.
- {folder.options} opens all options of the view: what to sort by, the order, folders first, hidden entries and the columns. Each choice applies at once to this folder, and {back} closes the list.
- {folder.hidden} shows hidden entries at once. qfiles keeps all of this for the next start.
- An `r` before a name marks an entry that its permissions keep you from changing.
- A `⧵` in a name stands for a backslash.

# Projects and Git

- In a Git repository the branch stands beside the path, where a click opens the project, and a sign before a name shows its state: `M` changed, `+` new, `!` in conflict, `i` ignored. A folder shows the strongest state of what lies in it.
- {reload} asks Git again. qfiles uses the `git` of the host, writes nothing and runs no code from the repository, so files that a text filter such as Git LFS converts may show as changed.
- {folder.pin} pins the project of the folder under a name and lists the repositories in it. In a pinned project it removes the pin and leaves the files alone. `rename project` under {command} changes the name.
- qfiles offers once to pin a project it finds. The settings switch that off.

# Cloning a repository

- {folder.clone} clones a Git repository onto the host of this folder. Paste its URL: `https://`, `ssh://` or `user@host:path`.
- The folder comes from the settings and the name from the URL. Change both as you like; nothing that exists is replaced.
- The clone runs as a job in the background. Then it is pinned and opens in a new tab. A clone that is stopped leaves nothing behind.
- A password in the URL is used for this clone only. qfiles neither shows nor keeps it. Where Git has to ask for one, clone in a shell instead.
- Submodules are not fetched.

# Selecting

- {toggle} or a click on the box selects an entry. The selection stays when you go to another folder.
- {back} or a click on `clear selection` under the list clears the selection.
- {folder.range} starts a range at the marked entry, and once more ends it.
- The line under the list counts the selection with its size. The content of folders is not part of it.

# Creating and renaming

- {new} creates a file, {folder.new.folder} a folder and {folder.new.link} a symbolic link. A name such as `a/b` creates the folder `a` as well.
- {rename} renames the marked entry. The first typed text replaces the name up to its ending.
- Nothing that exists is ever replaced.

# Copying and moving

- {folder.copy.over} copies the selected entries to the other folder and {folder.move.over} moves them there. Without a selection that is the marked entry.
- {copy} remembers entries to copy and {folder.cut} to move. {folder.paste} then brings them into the folder you are in, also in another tab or on another host.
- {clone} duplicates the selected entries, or the marked one, in the same folder. The copy gets a number, such as `notes (2).txt`, and the mark.
- Where a name is taken, qfiles asks whether to skip the entry, to rename it, to replace what is there or to merge two folders.
- Links stay links. Rights and times stay as they are, the owner only where you may set it.
- Everything runs in the background. The area Jobs shows how far it is.

# Permissions and owner

- {folder.attributes} changes permissions, owner and group of the selected entries. The boxes and the octal value follow each other.
- Where the entries differ, the octal value shows a `?`. What you do not touch stays as it is.
- With the content of folders, folders and files have values of their own, and qfiles says how many entries it will change. Links stay out.
- qfiles warns before anything changes in a system folder such as `/etc`, also where a link leads there. You can turn the warning off for that folder until you quit.

# Two folders

- {folder.split} shows a second folder beside the first one. {next} or a click goes to the other.
- Each can lie on a host of its own. The other folder is where copies and moves go.
- {info} shows or hides the details of the marked entry with the start of its content. This needs a wide terminal.
