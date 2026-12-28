---
title: Branches and remotes
order: 5
keywords: [git, branch, switch, new branch, fetch, pull, push, remote, upstream, credentials]
screens: [project/branches, project/branch, project/switch, project/refused]
---
# Branches

- {project.branches} lists the branches here and on the remote. {enter} switches to the marked one, and a remote branch gets one here that follows it. {back} closes the list. A click switches at once, so here only a right click or a click with `alt` opens the context menu, not a long press.
- {project.compare.branch} compares the marked branch with the one that is checked out. See the page on comparing commits and branches.
- {new} asks for a name. {enter} makes the branch at the last commit and switches to it.
- Changed files come along. Where a switch would lose a change, Git refuses, and a notice names the files and what Git said. {back} closes it.

# Fetch, pull and push

- {project.fetch} gets what is new on all remotes and changes nothing of yours. {project.pull} brings it into your branch, and {project.push} brings your commits to the remote. The first push of a new branch makes it there too.
- All three run in the background. The area Jobs shows what Git says, and stops them.
- A pull follows the settings of Git. Where both sides have new commits and no setting says how to join them, nothing changes.
- A push never overwrites.

# When Git refuses

A question names the repository and what Git said. It shows only while the tab is in front.

- After a push the remote refused because it has commits you lack, `fetch` gets them. Then pull and push again.
- Otherwise `open shell` opens a shell in the repository. Git uses the credentials it has on the host, qfiles neither asks for them nor keeps them, and in a shell Git can ask.
- `back` closes the question and leaves everything as it is.
