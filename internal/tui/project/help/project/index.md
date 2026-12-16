---
title: Projects and commits
order: 3
keywords: [git, project, changes, diff, compare, stage, unstage, commit, amend, hook, conflict, branch, switch, fetch, pull, push, remote, upstream]
screens: [project, diff]
---
# What the list shows

- {project} in a folder opens its project: the pinned one, or the one qfiles finds there.
- Every Git repository of the project stands with its branch. `↑` counts commits the remote lacks, and `↓` those that you lack.
- Below it are the files in conflict, staged, changed and new. A file can be staged and changed again after that.
- {reload} asks Git again. Looking runs no code from a repository.

# Comparing

- On a wide screen the marked file stands beside the list. {next} goes there and back.
- {enter} or a second click compares the file in a tab of its own. Where the tab has room, the two sides stand side by side.
- {edit} opens the file itself.

# Staging

- {project.stage} stages the marked file, or takes it back where it is staged. With ticked files it does that for all of these, and on a heading for everything below it. As long as one of them is not staged, it stages them all.
- {toggle} or a click on the box ticks a file.
- Staging a file in conflict says that the conflict is resolved.
- In a comparison, {toggle} or a click picks a line, and on the line with `@@` the whole part. {project.stage} then stages only these lines, or takes staged ones back. Without a pick that is the part under the mark. The file itself stays as it is.
- {delete} discards what is not staged in a file, after a question. What the file held goes to the trash of its host first.

# Branches

- {project.branches} lists the branches here and on the remote. {enter} switches to the marked one, and a remote branch gets one here that follows it.
- {new} makes a branch at the last commit and switches to it.
- Changed files come along. Where a switch would lose a change, Git refuses and names the files.

# Fetch, pull and push

- {project.fetch} gets what is new on all remotes and changes nothing of yours. {project.pull} brings it into your branch, and {project.push} brings your commits to the remote. The first push of a new branch makes it there too.
- All three run in the background. The area Jobs shows what Git says, and stops them.
- A pull follows the settings of Git. Where both sides have new commits and no setting says how to join them, nothing changes.
- A push never overwrites. Where the remote has commits you lack, qfiles offers to fetch them.
- Git uses the credentials it has on the host of the repository. qfiles neither asks for them nor keeps them. Where they are missing, it offers a shell in the repository.

# Committing

- {project.commit} asks for a message and {save} commits. {back} leaves the message for later.
- {project.amend} changes the last commit. qfiles warns where the remote has it already.
- Hooks and signatures work as in a shell, and what they say shows. Nobody can answer their questions here, so after a refusal qfiles offers a shell.
