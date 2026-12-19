---
title: Actions and help
order: 3
keywords: [actions, commands, keys, help, footer, mouse, clipboard, theme, language, answer]
screens: [commands, actions, help]
---
# Every action has a name

Most actions have a key, and all of them can be clicked or found by name.

- {command} opens a line to search all actions by name. Type a part of the name and {enter} runs the marked one.
- {keys} lists the actions of the screen you are on with their keys and a sentence each. Search it, and {enter} runs the marked one. While you type text, {keys.f4} does the same.
- In a dialog or a form the list holds the answers and fields of that window. {back} closes it, and everything you typed stays.

# The footer

The footer names the main actions for what is marked, and then the keys that work everywhere. Click one to run it. Everything else is under {keys}.

# This help

- {help} opens the page for the screen you are on, also from a dialog or a form, where {help.f9} works while you type. Closing it brings you back with every input kept.
- Search for a word to find it in all pages, and {back} closes the help.

# The top line

It stays empty beside the name until something needs you: open rights of sudo or of an administrator, a login as root, jobs that run or failed, a lost connection, a newer release or a question that came up while you were typing. A click leads to the page or the action for it, and {answer} shows the waiting question.

# Screen

- Search for `theme` or `language` under {command} to change them. Both are kept for this device.
- Drag over text to copy it. Inside tmux, copying needs `set-clipboard on` or `allow-passthrough on`.
