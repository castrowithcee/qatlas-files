---
title: Comparing commits and branches
order: 4
keywords: [git, compare, diff, commits, branches, tags, merge base, swap]
screens: [range, range/branches]
---
# Two states

- {project.compare} in the history compares two commits. Tick them with {toggle}. The one lower in the list is the old side, and {project.swap} swaps the sides. With one commit ticked or marked, it is compared with the state that is checked out.
- {project.branches} lists the branches. {project.compare.branch} there compares the marked branch with the one that is checked out. {enter} still switches to it.
- The tab shows both sides at the top with their commits, the files that differ with the lines added and removed, and the comparison of the marked file as with a single commit. {enter} compares it in a tab of its own.

# Since the common base or the full difference

- Two branches show what the new side changed since their common base, which is how a pull request shows them. The command `merge base` switches to the full difference of both sides and back, and the top says which one holds.
- Two commits always show their full difference.
- Where the branches have no common ancestor, or the clone is shallow and lacks the history that would hold it, the top says so and shows the full difference.
- A branch that is gone, or a name that stands for no commit, shows its name in a message instead of the files. {reload} reads both sides again.
