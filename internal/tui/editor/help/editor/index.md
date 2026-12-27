---
title: Editor
order: 3
keywords: [edit, text, save, sudo, conflict, encoding, new file, undo, replace, save as, reload]
screens: [editor, editor/find, editor/newfile, editor/saveas, editor/conflict, editor/reload]
---
# Writing

- Every letter is text here. Function keys and the action bar at the top reach the rest, {keys.f4} lists the actions and {help.f9} opens this page.
- {next} indents and {previous} takes an indent away, also for several selected lines. The indent follows the file.
- {editor.undo} takes a change back and {editor.redo} brings it again.
- Shift with the arrow keys or dragging with the mouse selects. {editor.selectall} selects everything, {editor.copy} copies, {editor.cut} cuts, `ctrl+v` inserts what was copied last, and your terminal pastes its clipboard.
- {editor.find} searches. {editor.nextmatch} and {editor.prevmatch} go through the matches, {editor.replace} and {editor.replaceall} replace them. {back} ends the search.
- {tab.close} closes the tab and asks first when changes are unsaved.

# Saving

- {save} writes the text to its file. Owner, permissions and links stay. Line breaks, a byte order mark and a missing last line break stay as they are.
- Where you lack the right, qfiles asks for sudo, or on Windows for administrator rights. In a system folder such as `/etc` it warns first.
- If saving fails, your text stays here as unsaved and the reason stands above it.

# Save as and new file

- {editor.saveas} asks for a path on the same host and saves the text there. The form suggests files as you type and refuses a folder, a name without a file and a file that another tab edits. `Save` or {save} goes on with the new file.
- A file that is there already is not replaced unnoticed: qfiles first shows what differs and asks, see below.
- {editor.new}, here or in a folder, asks for a path in the same way. `Start` opens an empty text, and a file that is there opens as it is. The new file exists once you save it.

# When the file has changed

- qfiles never overwrites what something else has written meanwhile. It shows the lines that differ, `-` only in the file and `+` only in your text, and asks.
- `overwrite` replaces the file with your text. `reload, lose mine` reads the file again and drops your changes. `save as` writes to another name.
- `reload, lose mine` is only offered for the file of this tab, and only while it is text the editor can take. Where the file is gone, `make it again` creates it with you as the owner. Where it is too large by now or no regular file, qfiles cannot compare it and only `save as` is left.
- Your answer counts for the file as you saw it. If it changes again, qfiles asks again.

# Reload

{reload} under {keys.f4} reads the file again. Where you have unsaved changes it asks first: {confirm} drops them and reads the file, {back} keeps them.

# What opens here

The editor takes UTF-8 text up to 8 MiB. Anything else shows in the viewer, as bytes where it is no text.
