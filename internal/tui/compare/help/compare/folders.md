---
title: Comparing folders
order: 2
keywords: [compare, folders, trees, difference, missing, backup, deployment, checksum, sync, filter]
screens: [comparefolders, comparefolders/side]
---
# Two folders with all that is below them

- {folder.compare} in a folder compares two selected folders, or the two shown side by side where nothing is selected. They may lie on different hosts. Nothing is changed.
- The two lines at the top name the left and the right folder.
- `only left` and `only right` are entries the other side does not have. A folder in there stands for all it holds.
- `different` entries have another size, kind or content, or are links to another target. qfiles does not follow links.
- `not compared` is what could not be read, such as a folder without permission. It never counts as the same.
- Rights and owner are no difference. {info} shows them for the marked entry on both sides.
- Names that differ only in upper and lower case are entries of their own.

# First quickly, then the content

- At first qfiles compares only kind, size and date. Files of the same size with another date are `maybe different` then, and those with the same date count as the same. The line over the list says so.
- {compare.contents} compares the checksums of all files of the same size. After that every `same` and `different` rests on the content. On another host its own program computes them where there is one.
- {back} stops either of them. What was found until then stays, and {compare.contents} goes on with the rest. {reload} starts again from the beginning.

# The list

- {filter} or a click shows another group: all differences, one kind of them, or what is the same. Each group has its count.
- {enter} on a file that differs shows its lines in a tab of its own. On any other entry it opens the folder the entry lies in.
- {search} filters the list by name.

# Taking entries over

- {toggle} selects entries. {copy} holds them, and {folder.paste} in a folder puts them there, as always.
- Where both sides have what you selected, a list asks from which side to copy. Choose one and press {enter}. {back} copies nothing.
- Entries that are only left and others that are only right do not go together.
