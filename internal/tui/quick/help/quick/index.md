---
title: Quick access
order: 2
keywords: [favorite, bookmark, project, host, recent, tag]
screens: [quick, quick/favorite, quick/edit, quick/remove, quick/gone]
---
# Opening a place

{quick} lists your favorites, pinned projects, visited folders and the hosts of your SSH configuration. Type a part of a name, path, host or tag, then {enter} opens the entry in this tab and {quick.newtab} in a new one.

The list comes from this device alone. qfiles connects to a host only when you open something there.

# Keeping the list

- Visited folders stand in order of how often and how recently you were there.

# Favorites

- {quick.bookmark} opens a form for the marked entry or the shown folder. Pick the place where several fit, give a name (empty takes the name of the file or folder) and tags, which are words to find it by, parted by spaces. {save} makes it a favorite, or changes the one that is there.
- {quick.edit} opens the same form for the name and tags of the marked favorite and returns to the list. Only favorites have a name and tags to change.

# Removing

- {quick.remove} asks first and names the place: {confirm} takes the entry out of the list, {back} keeps it. This works for a favorite, a project or a visited folder. Files and folders stay, and hosts come from your SSH configuration and stay in the list.
- When a place no longer exists, a question offers to remove its entries. {confirm} removes them, `keep` leaves them in the list.
