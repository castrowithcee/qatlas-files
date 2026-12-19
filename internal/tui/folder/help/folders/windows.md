---
title: Drives on Windows
order: 6
keywords: [Windows, drive, share, network, hidden, read-only]
---
# Paths

- Paths look as they do everywhere on Windows, such as `C:\Users\me`. {folder.go} also takes `C:/Users/me`.
- {folder.parent} at the top of a drive shows all drives, and {enter} opens the marked one.
- A shared folder of the network opens with {folder.go} and its path, such as `\\server\share`. It does not show among the drives.

# What differs

- Entries that Windows hides count as hidden, as do those whose name begins with a dot. An `r` before a name marks a read-only file.
- A name that Windows does not allow, such as `CON` or one with a `:`, is refused with the reason, also while copying from another host.
- A file that another program keeps to itself cannot be opened or changed until that program closes it.
- Some things qfiles cannot do on a Windows device yet, only on other hosts: the Recycle Bin, permissions and owners, the rights of an administrator, the shell, commands and Git. They say so.
