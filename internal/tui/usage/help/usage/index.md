---
title: Disk usage
order: 5
keywords: [du, ncdu, size, space, room, full disk, folder size, largest, sudo, administrator, hard link]
screens: [usage, usage/below, usage/closed]
---
# What takes the room

- {usage.open} in a folder counts the marked folder with all that is below it, or the folder that shows where a file is marked. The largest entries come first, each with its share of the folder.
- The first line names the sum of this folder and what is free on its file system.
- {enter} or a second click goes into a folder, and {usage.parent} goes up again. Nothing is counted anew for that. {enter} on a file shows it in its folder, in a new tab.
- {reload} counts again. {back} stops a count that takes too long. What was found until then stays.
- {search} filters the list by name.

# What the sums mean

- qfiles counts the room in use, as `du` does. A file with holes takes less than its size, and a file with several names (hard links) counts once.
- Other file systems below the folder, such as `/proc` or a mounted disk, do not count, and links are not followed.
- On another host its own `du` counts. Where qfiles has to read the folders over the connection or with more rights than yours, it only learns the size of the files, and the tab says so.
- In very large folders the smallest entries stand together in one line as `smaller entries`.

# What cannot be read

- `not readable` marks a folder without permission. A sum with `≥` is then only the least.
- {usage.sudo} counts once more and asks for sudo, or on Windows for administrator rights, where your rights do not reach. On another host that takes longer.

# Deleting

- {toggle} selects entries. {delete} puts them into the trash, or the marked one, and takes them out of the sums.
- The room is free only once you empty the trash, see the area Trash.
- A folder can undo it with {folder.undo}.
