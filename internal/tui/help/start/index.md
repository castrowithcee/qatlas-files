---
title: Tabs and actions
order: 1
keywords: [areas, navigation, menu, tabs, commands, mouse, clipboard]
---
# Areas

The line at the top names the areas: files, hosts, jobs, the trash, unsaved changes, the vault and the settings.

- A click opens an area, and so does {menu} with a letter for each.
- {back} leads back to where you came from.
- Your tabs stay open meanwhile, with everything in them.

# Tabs

The area Files has tabs for folders, files, projects, searches and output. Every tab shows one place on one host. The header names the kind and the host of the active tab, and a mark on the tab stands for unsaved changes.

- {tab.new} opens the marked entry, or the current place once more, in a new tab.
- {tab.prev} and {tab.next} switch tabs, {tab.move.left} and {tab.move.right} move the tab. {tab.list} lists all of them.
- {tab.close} closes the tab. Unsaved changes are never dropped without a question.

# Actions

Every action has a key, a place to click and a name.

- {command} searches all actions by name and runs one.
- {keys} lists the actions of this screen with their keys. While you type text, {keys.f4} does the same.
- The footer names the keys that work right now. Click one to run it.

# Screen

- Search for `theme` or `language` under {command} to change them. Both are kept for this device.
- Drag over text to copy it. Inside tmux, copying needs `set-clipboard on` or `allow-passthrough on`.
- {update} looks for a newer release of qfiles and installs it after a question. You go on working meanwhile, and the new version runs from the next start on.
- {quit} quits.
