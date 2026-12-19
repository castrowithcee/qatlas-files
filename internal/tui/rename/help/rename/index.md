---
title: Renaming several entries
order: 4
keywords: [rename, names, list, series, number, swap, replace, regular expression, undo]
screens: [rename, rename/find, rename/preview, rename/failed]
---
# One name in each line

- Select several entries in a folder and press {rename}. This tab opens with their names, one in each line.
- Change the names as text. Everything from the editor works, also {editor.find} with {editor.replace}, {editor.replaceall} and regular expressions ({editor.regexp}).
- Each line belongs to one entry, so keep their number and order. The line at the top shows the folder of the entry and the name it had.
- Where the entries lie in several folders, the folder stands beside each name. It cannot be changed, and each entry stays in its folder.
- A character that no line can hold, such as a line break, shows as `_`. Such a name stays as it is while you leave its line alone.

# Check and preview

- {save} checks all names. Above the list stands each line with a name that is missing, not allowed, there twice or taken. Nothing happens until all of them are right.
- Then a preview shows the old and the new name of every entry that changes. {confirm} renames them, {back} leads back to the list.
- Entries can swap their names or pass them on in a row, such as `a` to `b` and `b` to `a`.

# When something goes wrong

- Nothing is ever replaced. An entry that something else has changed since the list opened keeps its name.
- A dialog names the entries that kept their names with the reason, and those that are renamed. The area Jobs can try the rest again.
- A swap needs an interim name for a moment. If the host is lost just then, the dialog names it. Trying again or undoing gives the entry a proper name.
- {folder.undo} in the folder brings all old names back at once.
