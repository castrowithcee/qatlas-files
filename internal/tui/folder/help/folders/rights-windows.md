---
title: Permissions on Windows
order: 5
keywords: [Windows, permissions, owner, access list, ACL, inheritance, read-only, hidden, system, full access, deny, icacls]
screens: [folder/security, folder/losing]
---
# Permissions on Windows

Windows keeps an owner, attributes and an access list for each entry, in place of the permissions of Unix. {folder.attributes} shows and changes them for the selected entries. Links stay out.

- Where the chosen entries differ, the form says so. What you do not touch stays as it is.
- The preview shows the same list without the form.

# Owner and attributes

- `Attributes` are read-only, hidden and system.
- `Owner` takes the name of an account, such as `PC\me`, `me` or `BUILTIN\Users`, and suggests some. Empty leaves the owner as it is. A name that Windows does not know is refused under its field.
- `Content`, shown where folders are chosen, changes everything in the folders in the same way.

# The access list

Each entry allows or denies something to an account. What is denied counts before what is allowed.

- `read` is to read, to run programs and to enter folders. `modify` adds writing and deleting. `full` adds changing these rights and the owner.
- `Entry` is one that the file or folder has of its own. Choose another level, allow or deny, or `remove`. The line below it shows what it is now.
- `Inherited` comes from the folder around it and cannot change here. Change it in that folder, or turn the inheritance off.
- `special` stands for finer rights than these levels, or for an entry with a condition. It stays exactly as it is until you choose something else for this very entry.
- `only some` stands behind an entry that not all chosen ones have. If you choose a level for it, all of them get it.
- In a folder an entry also counts for everything inside, unless something else stands behind it.

# Inheritance

- `on` takes the entries of the folder around it over, now and later.
- `off, keep entries` takes nothing over any more and makes the inherited entries own ones, which you can then change.
- `off, drop entries` takes nothing over any more and leaves only the own entries.
- What lies in a folder and takes over from it follows a change of the folder by itself, also without `Content`. With `Content`, turning it off is only for the chosen entries themselves, and turning it on is for everything inside too.

# A new entry

`Account` takes one name or several with a `;` between them. They all get the rights of the field below it. A change of several entries at once is one job.

# Before it starts

- {save} or `apply` starts the change as a job. With `Content` a question first says how many folders and files that are.
- Where you would lose the right to read entries, to change them or to give out their rights, a question of its own says how many and which is the first. {back} changes nothing.
- {folder.undo} takes the whole change back. Where you have lost your access, Windows may refuse that.
