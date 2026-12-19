---
title: Trash and undo
order: 3
keywords: [delete, trash, restore, undo, empty]
screens: [trash, trash/delete, folder/notrash, folder/undo]
---
# Deleting

- {delete} in a folder puts the selected or marked entries into the trash of the host they lie on. What your rights do not do for goes to the trash of root. On Windows no trash takes it, so qfiles asks before it deletes for good.
- An entry never leaves its file system for that. A trash that is a link or belongs to somebody else is not used.
- {delete} never asks while a trash takes the entries. Where none does, a question names them and says why: the trash there is foreign, its file system has none, the entry belongs to the trash itself, the disk is full, you may not create one, or the Recycle Bin of Windows is turned off or too small for it. `delete for good` deletes them and cannot be undone. `keep`, or {back}, leaves them.

# Bringing back

- {folder.undo} takes the last operation back: delete, rename, move, copy or create. qfiles looks first whether something has changed since, and then leaves everything as it is.
- It asks first and says what it undoes: {confirm} runs it as a job, {back} drops it. A delete goes back to where it came from, a move to where it was, a rename to its old name, and what a copy or create made goes to the trash. What was deleted for good or replaced does not come back, and the question counts it. Where the last operation deleted for good, nothing comes back, and qfiles says so.
- The area Trash lists the trash of the host your last tab was on, with where each entry came from. {trash.restore} puts the ticked entries back, and where a name is taken qfiles asks.
- The trash of root is in the list only while sudo is open.

# Emptying

- {trash.empty} deletes everything in the list for good, after a question. {delete} does that with the ticked or marked entries. The question names the entries and the host: {confirm} deletes them as a job, {back} keeps them, and nothing can bring them back.
- On Linux other programs share this trash. On macOS it is the one of the Finder, which does not know where qfiles took an entry from. On Windows it is the Recycle Bin of every drive, which the Explorer shows as well, with your own entries alone. Network shares and memory sticks have none.
