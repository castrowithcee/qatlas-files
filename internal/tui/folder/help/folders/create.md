---
title: Creating, copying and moving
order: 3
keywords: [new, file, folder, link, symlink, rename, copy, cut, paste, move, duplicate, conflict, replace, merge, archive, pack, extract, unpack, unzip, zip, tar]
screens: [folder/newfile, folder/newfolder, folder/link, folder/rename, folder/conflict, folder/archive]
---
# Creating and renaming

- {new} creates a file, {folder.new.folder} a folder and {folder.new.link} a symbolic link. A name such as `a/b` creates the folder `a` as well.
- Nothing that exists is ever replaced.

# The forms

- {new}, {folder.new.folder} and {folder.new.link} ask for a name in a form. The button `create` or {save} makes it in this folder. The form says under the field when a name is reserved, too long, has a `/` in a wrong place or is taken.
- A link also asks for its target, relative to the folder of the link or from `/`. The marked entry is suggested.
- {rename} asks for the new name. The first typed text replaces the name up to its ending, and the same name changes nothing. With several selected entries it opens a list of their names.

# Copying and moving

- {folder.copy.over} copies the selected entries to the other folder and {folder.move.over} moves them there. Without a selection that is the marked entry.
- {copy} remembers entries to copy and {folder.cut} to move. {folder.paste} then brings them into the folder you are in, also in another tab or on another host.
- {clone} duplicates the selected entries, or the marked one, in the same folder. The copy gets a number, such as `notes (2).txt`, and the mark.
- Where a name is taken, qfiles asks, see below.
- Links stay links. Rights and times stay as they are, the owner only where you may set it.
- Everything runs in the background. The area Jobs shows how far it is.

# Packing an archive

- {folder.archive} packs the selected entries, or the marked one, into an archive in this folder. The form asks for a name and for the format: `.zip`, `.tar.gz` or `.tar.zst`. The format of the last time is chosen already, and the form says when the name is taken.
- Links stay links. Pipes, sockets and devices stay out, and the area Jobs names them.
- The archive appears only when it is complete. Where something cannot be read, there is none, and Jobs names what it was.
- Another host uses its own `zip` or `tar`. Where they are missing or your rights do not do, qfiles packs itself, also with sudo. Then the content goes over the connection.
- {folder.undo} puts the archive into the trash.

# Extracting an archive

- {folder.extract} unpacks the selected archives, or the marked one, each into a new folder beside it with its name. Where that name is taken, the folder gets a number. It knows `.zip`, `.tar`, `.tar.gz`, `.tgz`, `.tar.zst` and `.tzst`.
- The folder appears only when everything is in it. A damaged archive or one with a password leaves none, and Jobs names the reason.
- Nothing lands outside of the new folder. Entries that want to go elsewhere stay out, as do devices, pipes and sockets, and Jobs names them. No file keeps its old owner or the right to run as another user.
- Another host uses its own `unzip` or `tar`. Where they are missing, your rights do not do or an archive is unusual, qfiles unpacks itself. Then the content goes over the connection.
- {folder.undo} puts the folder into the trash.

# When a name is taken

Copying, moving and restoring stop at a name that is there and ask. The question shows the folder with the time and size of the old and the new entry.

- `skip` leaves this entry out and goes on with the rest.
- `rename` puts the new entry beside the old one under another name.
- `replace` is only for a file over a file. The old content is deleted for good.
- `merge` is only for a folder over a folder. It keeps what is there and adds the rest. Restoring from the trash never merges.
- A folder and a file cannot replace each other, so only `skip` and `rename` are offered.
- {forall} first, then an answer, makes that answer count for every further name of this job that is taken. {back} stops the job.
