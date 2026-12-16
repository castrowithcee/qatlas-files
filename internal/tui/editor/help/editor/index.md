---
title: Editor
order: 3
keywords: [edit, text, save, sudo, conflict, encoding, new file, undo, replace, external editor, EDITOR, VISUAL, micro, nano, vi, open with, program]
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

# Your own editor

- **Standard editor** in the settings decides whether a file opens here or in your external editor. That is the command from the settings, else `VISUAL`, else `EDITOR`, else the first of micro, nano and vi.
- The editor works on a private copy on this device, also for a file on a host or one that needs sudo. qfiles writes the change back when the editor ends, asks for sudo where it has to, and never overwrites what something else has written meanwhile. Until then your changes are only in the copy.
- If saving fails, your text opens here as unsaved. If the editor ends with an error, such as after `:cq` in vim, the file stays as it was.
- No program runs with sudo. Only if you are logged in as root does your editor run as root too.
- The copy of a file that only root can read lies in memory. macOS has no folder for that, so such a file opens here. An editor qfiles does not know may keep a history of its own.
- An editor with a window of its own has to wait until you close the file, such as `code --wait`.

# Open with

- {openwith} in a folder or the viewer offers both editors and the programs from `config.yaml`, up to 64 MiB for each file. qfiles writes their changes back in the same way.

```yaml
open_with:
  - name: GIMP
    command: gimp -n
    files: ["*.png", "*.jpg"]
  - name: less
    command: less
    terminal: true
    view_only: true
```

- `files` are patterns for the name; without them the program is offered for every file. `terminal` is for a program that runs in the terminal, and `view_only` for one that only shows the file, so nothing is written back.
- qfiles splits the command at spaces and starts it without a shell. The path of the copy follows it.
- qfiles goes on beside a program with its own window. If that ends at once because another window shows the file, qfiles asks when you are done.

# If qfiles breaks off

- qfiles keeps your unsaved changes on this device, at the latest two seconds after you type. When it ends without you, such as after a lost SSH session, the next start lists them. The area Unsaved shows the list at any time.
- {unsaved.restore} opens the file with your text, {unsaved.compare} shows what differs from the file, and {delete} discards the text. Nothing goes away by itself.
- The text of a file that only root can read goes encrypted into the vault, also while that is locked. Restoring it opens the vault. Without a vault qfiles does not keep such a text and says so above it.
- Once you save or discard a change, its copy is gone.
