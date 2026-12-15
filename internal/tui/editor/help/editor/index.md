---
title: Editor
order: 3
keywords: [edit, text, save, sudo, conflict, encoding, new file, undo, replace]
screens: [editor, unsaved]
---
# Writing

- Every letter is text here. Function keys and the buttons under the text reach everything else, {keys.f4} lists the actions and {help.f9} opens this page.
- {next} indents and {previous} takes an indent away, also for several selected lines. The indent follows the file.
- {editor.undo} takes a change back and {editor.redo} brings it again.
- Shift with the arrow keys or dragging with the mouse selects. {editor.copy} copies, {editor.cut} cuts, and your terminal pastes.
- {editor.find} searches. {editor.nextmatch} and {editor.prevmatch} go through the matches, {editor.replace} and {editor.replaceall} replace them. {back} ends the search.
- {tab.close} closes the tab and asks first when changes are unsaved.

# Saving

- {save} writes the text to its file. Owner, permissions and links stay. Line breaks, a byte order mark and a missing last line break stay as they are.
- Where you lack the right, qfiles asks for sudo. In a system folder such as `/etc` it warns first.
- {editor.saveas} writes to another file on the same host and goes on with that one.
- {editor.new}, here or in a folder, begins a new file. It exists once you save it.
- If saving fails, your text stays here as unsaved and the reason stands above it.

# When the file has changed

- qfiles never overwrites what something else has written meanwhile. It shows the lines that differ and asks: overwrite the file, reload it and lose your changes, or save under another name.
- Your answer counts for the file as you saw it. If it changes again, qfiles asks again.
- {reload} under {keys.f4} reads the file again at any time.

# What opens here

- The editor takes UTF-8 text up to 8 MiB. Anything else shows in the viewer, as bytes where it is no text.

# If qfiles breaks off

- qfiles keeps your unsaved changes on this device, at the latest two seconds after you type. When it ends without you, such as after a lost SSH session, the next start lists them. {unsaved} shows the list at any time.
- {unsaved.restore} opens the file with your text, {unsaved.compare} shows what differs from the file, and {delete} discards the text. Nothing goes away by itself.
- The text of a file that only root can read goes encrypted into the vault, also while that is locked. Restoring it opens the vault. Without a vault qfiles does not keep such a text and says so above it.
- Once you save or discard a change, its copy is gone.
