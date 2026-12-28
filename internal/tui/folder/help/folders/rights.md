---
title: Permissions and owner
order: 4
keywords: [permissions, owner, group, chmod, chown, octal, setuid, sticky]
screens: [folder/attributes, folder/below]
---
# Permissions and owner

- {folder.attributes} changes permissions, owner and group of the selected entries. The boxes and the octal value follow each other.
- Where the entries differ, the octal value shows a `?`. What you do not touch stays as it is.
- Links stay out.
- On this device with Windows the form is another one, see the page about permissions on Windows.

# The form

- The field `Content`, shown where folders are chosen, turns on the change for everything inside them. Then folders and files have their own values.
- The owner and the group take a name or a number and suggest the names of the host. Empty leaves them as they are. An unknown name or an octal value that is not three or four digits from 0 to 7 is refused under its field.
- `apply` or {save} starts the change as a job. Where nothing differs, qfiles says there is nothing to change.

# Everything inside

For the content of folders a second question first says how many folders and files will change, and that this cannot be undone. On Windows {folder.undo} takes it back.

- {confirm} applies it as a job.
- {back} changes nothing.
