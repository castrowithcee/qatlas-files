---
title: Projects and changes
order: 3
keywords: [git, project, changes, diff, compare, stage, unstage, discard, conflict]
screens: [project, project/file, diff, project/discard, project/errors]
---
# What the list shows

- {project} in a folder opens its project: the pinned one, or the one qfiles finds there.
- Every Git repository of the project stands with its branch. `↑` counts commits the remote lacks, and `↓` those that you lack.
- Below it are the files in conflict, staged, changed and new. A file can be staged and changed again after that.
- {reload} asks Git again. Looking runs no code from a repository.

# Comparing

- On a wide screen the marked file stands beside the list. {next} goes there and back.
- {enter} or a double click compares the file in a tab of its own. Where the tab has room, the two sides stand side by side.
- {edit} opens the file itself.
- `blame` shows beside each line of the marked file the commit that last changed it. See the page on blame.

# Staging

- {project.stage} stages the marked file, or takes it back where it is staged. With ticked files it does that for all of these, and on a heading for everything below it. As long as one of them is not staged, it stages them all.
- {toggle} or a click on the box ticks a file.
- Staging a file in conflict says that the conflict is resolved.
- In a comparison, {toggle} or a click picks a line, and on the line with `@@` the whole part. {project.stage} then stages only these lines, or takes staged ones back. Without a pick that is the part under the mark. The file itself stays as it is.

# Discarding

- {delete} asks first, with the files named: {confirm} puts back what is not staged, {back} keeps everything. What the files hold now goes to the trash of their host, and a new file goes there as a whole. Staged files and conflicts stay as they are.
- If that works for only some of the files, a notice lists each file that failed with its reason. {back} closes it.
- Where the trash of the host does not take a file, nothing changes for it.
