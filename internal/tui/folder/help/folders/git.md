---
title: Projects and cloning
order: 2
keywords: [git, clone, project, pin, unpin, repository, URL, submodule, GitHub, GitLab, Gitea, Forgejo, Codeberg, SSH key, HTTPS]
screens: [folder/pin, folder/unpin, folder/clone, folder/repos]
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

- {folder.clone} clones a Git repository onto the host of this folder. With an account at a Git host it shows your repositories, see below. Else it asks for a URL: `https://`, `ssh://` or `user@host:path`.
- The form has the URL, the folder, the name and the host. The folder comes from the settings and the name from the URL. Change both as you like, nothing that exists is replaced. A URL on the clipboard is offered for the empty field.
- {save} or the button starts it. A URL that does not fit says why under the field.
- The clone runs as a job in the background. Then it is pinned and opens in a new tab. A clone that is stopped leaves nothing behind.
- A password in the URL is used for this clone only. qfiles neither shows nor keeps it. Where Git has to ask for one, clone in a shell instead.
- Submodules are not fetched.

# Repositories of your accounts

- The list holds the repositories of all your accounts at GitHub, GitLab, Codeberg, Forgejo and Gitea, also those of your organisations and groups, the last changed first. Type to filter it, {enter} takes the marked one and {back} closes the list.
- A locked vault shows no repositories. The entry for that opens it. Without an account, {folder.clone.repos} in the form leads to adding one.
- The state names what is private, a fork or archived. `cloned` stands at a repository that this host has already: among the projects pinned there, or up to two levels below the folder for clones.
- `Enter a URL` or a pasted URL leads to the form. There {folder.clone.repos} leads back to the list.
- The form comes filled in. `Over` switches between SSH and HTTPS, and the last choice stays.
- A Git host that cannot be reached is named above the list, and the others go on. After too many requests it tells how long to wait. The entry in its group asks again.

# When the login fails

- The token of an account only fetches the list. It never goes to a host or to Git. The host of the folder clones with its own login.
- For SSH, make a key on that host with `ssh-keygen` and add the content of its `.pub` file to the SSH keys of your account at the Git host. Run `ssh -T -l git github.com` there once, with the name of your Git host, to confirm that the host may trust it and to test the key.
- For HTTPS, Git on that host needs a credential helper that knows the login.
