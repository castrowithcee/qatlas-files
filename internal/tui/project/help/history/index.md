---
title: History
order: 3
keywords: [git, history, log, commits, author, message]
screens: [history, history/commit, history/message]
---
# The commits of a repository

- {project.history} in a project lists the commits of the marked repository, the newest first. Branches and tags stand in front of the message.
- Older commits load as the mark comes near the end of the list. {search} looks through those that are loaded.
- {reload} reads the list again.
- {toggle} ticks a commit, and {project.compare} compares two ticked ones, or one with the current state. See the page on comparing commits and branches.

# One commit

- {enter} or a second click shows a commit with its message and the files it changes. {info} shows the whole message in a notice, which {back} closes.
- On a wide screen the marked file stands beside the list, and {next} goes there and back. {enter} compares it in a tab of its own.
- A merge is compared with the branch it went into.
- {back} goes back to the list.
