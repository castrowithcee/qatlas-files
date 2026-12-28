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
- The rights column shows the attributes as `R` (read-only), `H` (hidden) and `S` (system), with a `-` for each that is not set, then what you may do: read, modify, full or none. The owner column shows the owner by name. Both are read for the rows on the screen, so they fill in a moment. A `?` stands for rights that qfiles could not read. The preview adds the access list: who may or may not do what, and which entries come from the folder. {folder.attributes} changes all of it, as the page about permissions on Windows tells.
- A name that Windows does not allow, such as `CON` or one with a `:`, is refused with the reason, also while copying from another host.
- A file that another program keeps to itself cannot be opened or changed until that program closes it.
- Where your rights do not do, qfiles offers to go on with administrator rights. The page about them tells what to look at in the window of Windows.
- Commands run in PowerShell, as the page about the shell and commands tells. The state of Git comes from an installed Git for Windows.
- Files open in other programs, as the page about your own editor and open with tells.
