---
title: Blame, the commit of each line
order: 5
keywords: [git, blame, annotate, author, commit, line, history, rename]
screens: [blame, blame/older, blame/found, blame/search]
---
# Opening it

- The command `blame` opens a tab for the marked file in a folder or a project, and for the file in the viewer. It has no key of its own.
- Each line shows the short ID of the commit that last changed it, its author and its date, then the line number and the line in the colours of its language. Lines in a row from one commit show the commit once. A line that is not committed yet says so.
- A narrow terminal leaves out the author first and then the date.
- Looking changes nothing, and nothing the repository configures runs. Control characters in names and text show as text such as `\x1b`.

# Reading it

- The arrow keys, {page.up}, {page.down}, {first} and {last} move the mark. `←` and `→` move the text sideways.
- {enter} shows the commit of the marked line with its message and its changes, in the history of the repository. {back} there returns to the list of commits.
- {project.blame.back} shows the file as it was before the commit of the marked line, under the name it had then, so a rename is followed. {project.blame.forward} goes back to the newer version, and so does {back} once nothing else is left to stop.
- The marked line cannot go back where it is not committed yet, where it comes from the first version of the file, or where a shallow clone has no older commit. A message names the reason.
- {search} asks for a text and goes to the first line with a match. {project.blame.next} and {project.blame.prev} go to the next and the previous one. Upper and lower case are the same. {back} ends the search.
- {reload} reads the file and the commits again.

# Large files and missing commits

- The lines show at once, and the commits follow as soon as Git has found them. {back} stops that. The lines stay, and {reload} loads the commits again.
- Only the first 20000 lines of a file are shown, and a note at the top says so.
- A message instead of lines says that the file is not in a Git repository, that Git does not have it in this version, that it is binary or empty, or that the repository has no commit yet.
