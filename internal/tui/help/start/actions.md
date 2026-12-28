---
title: Actions and help
order: 3
keywords: [actions, commands, keys, help, footer, mouse, right click, context menu, clipboard, theme, language, answer]
screens: [commands, actions, help, contextmenu]
---
# Every action has a name

Most actions have a key, and all of them can be clicked or found by name.

- {command} opens a line to search all actions by name. Type a part of the name and {enter} runs the marked one.
- {keys} lists the actions of the screen you are on with their keys and a sentence each. Search it, and {enter} runs the marked one. While you type text, {keys.f4} does the same.
- In a dialog or a form the list holds the answers and fields of that window. {back} closes it, and everything you typed stays.

# The action bar

The actions of the page stand in one bar under the header, the most important first and without their keys. A click runs one. What does not fit is in the list that {keys} opens. The footer at the bottom only shows states, such as the position in a list.

# Mouse and keys

- A click marks a line, a double click opens it like {enter}. Where a line can do nothing but open, one click is enough.
- {save} saves, `f2` renames and {delete} deletes.
- In the editor and in input fields, `ctrl+a` selects everything, `ctrl+c` copies, `ctrl+x` cuts, `ctrl+v` pastes, `ctrl+z` undoes and `ctrl+y` redoes. `ctrl+c` quits only outside of them.
- In dialogs and forms the answers stand at the lower right, the most important last.
- What just happened shows in a small card that goes by itself, see the page about messages.

# Context menu

- A click with the right button on an entry of a list, a click with `alt` or a long press marks the entry and opens a small menu with what can be done with it now. Each action stands there with its key and also in the list that {keys} opens. An entry nothing can be done with has no menu.
- On an entry that is selected, the menu is for the whole selection. On any other one it clears the selection and is for that entry alone.
- {up} and {down} move in the menu and {enter} runs the marked action, and so do a click and the key of the action. {back} or a click beside the menu closes it.
- An action asks the same as by its key. If the entry or the selection changes while the menu is open, nothing is done.
- Some terminals use the right button themselves. **Right click** in the settings turns it off here, and the two other ways stay.

# This help

- {help} opens the page for the screen you are on, also from a dialog or a form, where {help.f9} works while you type. Closing it brings you back with every input kept.
- Search for a word to find it in all pages, and {back} closes the help.

# The header

Beside the name stands the running version. When there is a newer release, `Update` with the old and the new version stands there instead, and a click on it starts the update. Further right the header shows what needs you: open rights of sudo or of an administrator, a login as root, jobs that run or failed, a lost connection, the number of messages or a question that came up while you were typing. A click leads to the page or the action for it, and {answer} shows the waiting question.

# Screen

- Search for `theme` or `language` under {command} to change them. Both are kept for this device.
- Drag over text to copy it. Inside tmux, copying needs `set-clipboard on` or `allow-passthrough on`.
