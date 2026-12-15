---
title: Settings and files
order: 2
keywords: [settings, sudo, editor, theme, language, yaml]
screens: [settings]
---
# Settings

{settings} opens the settings and {save} saves them. The frame asks before it drops a change.

- **Keep sudo open:** ask for every operation, for some minutes or until qfiles ends.
- **Standard editor:** a command such as nano. Empty is the editor of qfiles.
- **Folder for clones:** where new clones of Git repositories go.
- **Vault (minutes):** how long without use until the vault locks.
- **Found projects:** whether qfiles offers once to pin a project it finds.
- **Language and theme:** kept for this device only.

# Files

The settings, favorites and pinned projects are YAML files you can edit, comment and synchronise yourself. qfiles keeps your comments. It never overwrites a change made outside, and it does not write a file it cannot read.

`qfiles help files` names all files.
