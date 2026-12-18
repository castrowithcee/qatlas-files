---
title: Comparing files
order: 4
keywords: [compare, diff, difference, two files, line endings, BOM, binary]
screens: [compare, compare/search]
---
# Two files side by side

- {folder.compare} in a folder compares two files and opens this tab. They may lie on different hosts. Nothing is changed.
- The two lines at the top name the files. Lines with `-` are only in the first one, lines with `+` only in the second one. In a wide terminal both stand beside each other.
- Equal lines that stand far from a difference are left out.
- The arrow keys, {page.up} and {page.down} move. {compare.next} and {compare.prev} go to the next and the previous difference.
- {reload} reads both files again. {back} stops a comparison that takes too long.

# What has no lines

- For files that are no text or larger than 8 MiB the tab says whether they are the same, and else the first byte that differs.
- The tab names it where line endings or a byte order mark at the start (BOM) differ. The lines are then compared without them.

# Searching

- {search} asks for a text in a form. {save} goes to its next match in the lines shown, and an empty text ends the search. Upper and lower case are the same. {back} closes the form.
- While a search is on, {compare.next} and {compare.prev} go through its matches. {back} ends the search.
