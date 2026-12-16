---
title: Finding files
order: 3
keywords: [find, search, fuzzy, name, ignored, hidden, text, content, grep, regular expression]
screens: [search, grep, grep/query]
---
# Finding by name

- {search.find} in a folder finds files and folders below it. Results show while qfiles still reads, the best first.
- The letters of a word only need to come in their order: `cfg` finds `config.go`. Several words must all match, and a word with a `/` also names folders.
- {up} and {down} move in the results while you type. {next} goes to the list, where letters are keys again, and {search} goes back.
- {back} stops the reading of a large folder. What was found by then stays.

# Results

- {enter} opens the marked result in this tab and {tab.new} in a new one. {search.folder} shows it in its folder.
- {info} shows or hides the preview. It needs a wide terminal.

# What is left out

- {search.hidden} takes entries whose name begins with a dot.
- {search.all} takes what Git ignores, as well as `.git`, `node_modules` and similar folders. Git has to be on the host for the first.
- Links show, but qfiles never follows them. It searches at most a million entries and says so when there are more.

# Finding text in files

- {search.content} in a folder opens a form and finds the text in the files below. Every line with a match shows under the name of its file.
- The form has the text, which must not be empty, the files to search in and three options: a regular expression, match case and whole words. The files take patterns: `*.conf *.yaml` takes those, `!old*` leaves files out, and a pattern with a `/` is for the path below the folder. A pattern that is invalid is refused under its field. {save} starts the search and {back} closes the form.
- {enter} opens the file in a new tab at the match. {search} changes the search, and {back} stops it. What was found by then stays.
- Files with other content than text are left out, as are lines of more than a megabyte. The search stops after 10,000 matches.

# What searches

- qfiles takes `rg` where the host has it, as the line under the text says. Without it, qfiles searches the files of this device itself, and on other hosts `grep` does. No file is copied to this device for a search.
- For plain text all three find the same, except that `grep` reads a file only up to a match in a line that is not UTF-8.
- Regular expressions differ. qfiles and `rg` know `\d` for a digit and `.*?` for the shortest match. `grep` follows the extended POSIX syntax: write `[0-9]` there, and expect the longest match. None of them looks over the end of a line. References such as `\1` work only with `grep`.
