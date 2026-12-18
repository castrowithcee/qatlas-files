---
title: Quick access
order: 2
keywords: [favorite, bookmark, project, host, recent, history, file, tag]
screens: [quick, quick/favorite, quick/edit, quick/remove, quick/gone]
---
# Opening a place

{quick} lists your favorites, pinned projects, visited places and the hosts of your SSH configuration. Type a part of a name, path, host or tag, then {enter} opens the entry in this tab and {quick.newtab} in a new one.

The list comes from this device alone. qfiles connects to a host only when you open something there.

# Keeping the list

- The group Visited holds the folders, files and projects you opened, in order of how often and how recently. A sign before the name tells them apart, and files and projects also have a word you can search for, `file` or `project`.
- A visited place opens as it did last: a file you viewed in the viewer, one you edited in the editor, a project with its changes. Files you opened in another program open as your standard editor is set.
- All windows of qfiles share this list. It is only on this device and only for you, and it keeps places and times, never content. The preview does not count as a visit.

# Favorites

- {quick.bookmark} opens a form for the marked entry or the shown folder. Pick the place where several fit, give a name (empty takes the name of the file or folder) and tags, which are words to find it by, parted by spaces. {save} makes it a favorite, or changes the one that is there.
- {quick.edit} opens the same form for the name and tags of the marked favorite and returns to the list. Only favorites have a name and tags to change.

# Removing

- {quick.remove} asks first and names the place: {confirm} takes the entry out of the list, {back} keeps it. This works for a favorite, a project or a visited place. Files and folders stay, and hosts come from your SSH configuration and stay in the list.
- When a place you open no longer exists, a question offers to remove its entries. {confirm} removes them, `keep` leaves them in the list.
