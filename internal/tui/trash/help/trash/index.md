---
title: Trash and undo
order: 3
keywords: [delete, trash, restore, undo, empty]
screens: [trash]
---
# Deleting

- {delete} in a folder puts the selected or marked entries into the trash of the host they lie on. What your rights do not do for goes to the trash of root.
- An entry never leaves its file system for that. Where there is no trash, qfiles says why and asks before it deletes for good.
- A trash that is a link or belongs to somebody else is not used.

# Bringing back

- {folder.undo} takes the last operation back: delete, rename, move, copy or create. qfiles looks first whether something has changed since, and then leaves everything as it is.
- The area Trash lists the trash of the host your last tab was on, with where each entry came from. {trash.restore} puts the ticked entries back, and where a name is taken qfiles asks.
- The trash of root is in the list only while sudo is open.

# Emptying

- {trash.empty} deletes everything in the list for good, after a question. {delete} does that with the ticked or marked entries.
- On Linux other programs share this trash. On macOS it is the one of the Finder, which does not know where qfiles took an entry from.
