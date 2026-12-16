---
title: Projects and cloning
order: 2
keywords: [git, clone, project, pin, unpin, repository, URL, submodule]
screens: [folder/pin, folder/unpin, folder/clone]
---
# Projects and Git

- In a Git repository the branch stands beside the path, where a click opens the project, and a sign before a name shows its state: `M` changed, `+` new, `!` in conflict, `i` ignored. A folder shows the strongest state of what lies in it.
- {reload} asks Git again. qfiles uses the `git` of the host, writes nothing and runs no code from the repository, so files that a text filter such as Git LFS converts may show as changed.
- qfiles offers once to pin a project it finds. The settings switch that off.

# Pinning

- {folder.pin} opens a form to pin the project of this folder. It shows the folder and the repositories found in it. Give the project a name and pin it with {save}.
- In a pinned project the same key asks whether to remove the pin: {confirm} does, {back} keeps it. The folder and everything in it stay.
- `rename project` under {command} opens the same form, to give the pinned project another name.

# Cloning a repository

- {folder.clone} clones a Git repository onto the host of this folder. Paste its URL: `https://`, `ssh://` or `user@host:path`.
- The form has the URL, the folder, the name and the host. The folder comes from the settings and the name from the URL. Change both as you like, nothing that exists is replaced. A URL on the clipboard is offered for the empty field.
- {save} or the button starts it. A URL that does not fit says why under the field.
- The clone runs as a job in the background. Then it is pinned and opens in a new tab. A clone that is stopped leaves nothing behind.
- A password in the URL is used for this clone only. qfiles neither shows nor keeps it. Where Git has to ask for one, clone in a shell instead.
- Submodules are not fetched.
