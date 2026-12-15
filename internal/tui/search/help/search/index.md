---
title: Finding files
order: 3
keywords: [find, search, fuzzy, name, ignored, hidden]
screens: [search]
---
# Finding by name

- {filter} in a folder finds files and folders below it. Results show while qfiles still reads, the best first.
- The letters of a word only need to come in their order: `cfg` finds `config.go`. Several words must all match, and a word with a `/` also names folders.
- {up} and {down} move in the results while you type. {next} goes to the list, where letters are keys again, and {search} goes back.
- {back} stops the reading of a large folder. What was found by then stays.

# Results

- {enter} opens the marked result in this tab and {tab.new} in a new one. {search.folder} shows it in its folder.
- {search.preview} shows or hides the preview. It needs a wide terminal.

# What is left out

- {search.hidden} takes entries whose name begins with a dot.
- {search.all} takes what Git ignores, as well as `.git`, `node_modules` and similar folders. Git has to be on the host for the first.
- Links show, but qfiles never follows them. It searches at most a million entries and says so when there are more.
