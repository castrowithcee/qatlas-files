---
title: Settings and files
order: 2
keywords: [settings, sudo, administrator rights, editor, theme, language, icons, pictures, mouse, right click, footer, update channel, release candidate, yaml]
screens: [settings, settings/edited, settings/changed]
---
# Settings

{save} saves the settings. While something is changed, buttons to save and to go back stand below the fields. When you leave this area with a change that is not saved, qfiles asks first: {confirm} drops it, {back} stays.

- **Keep sudo open,** on Windows **Administrator rights, sudo:** ask for every operation, for some minutes or until qfiles ends.
- **Standard editor:** whether a file opens in the editor of qfiles or in an external one.
- **External editor:** a command such as nano. Empty is `VISUAL`, `EDITOR` or the first of micro, nano and vi.
- **Folder for clones:** where new clones of Git repositories go.
- **Vault (minutes):** how long without use until the vault locks.
- **Found projects:** whether qfiles offers once to pin a project it finds.

These are kept for this device only and work as soon as they are saved:

- **Theme and language:** the colours, and English, German or the language of the system.
- **Icons:** symbols that every font has, the glyphs of a Nerd Font, or none.
- **Pictures:** whether icons show as pictures where the terminal can draw them. The tabs always show characters.
- **Mouse:** off leaves clicks and the selection of text to the terminal. Every action has a key as well.
- **Right click:** whether it opens the context menu of an entry. Turn it off where the terminal uses the right button itself: a click with `alt` and a long press still open the menu.
- **Footer:** whether the line of states at the bottom may take one or two lines.
- **Update channel:** stable, the default, or release candidates as well, which may contain errors. It counts from the next search for a new version. Going back to stable never installs an older version: the installed one stays until a newer stable release is out. `qfiles update --version` and `change version` do not depend on it.

# When the file changed meanwhile

If the settings file was changed outside qfiles after you opened this area, {save} does not overwrite it. A question offers to read it again: {confirm} drops what you entered here and shows the file as it is. {back} keeps your entries unsaved.

# Files

The settings, favorites and pinned projects are YAML files you can edit, comment and synchronise yourself. qfiles keeps your comments. It never overwrites a change made outside, and it does not write a file it cannot read.

`qfiles help files` names all files.
