---
title: Your own editor and open with
order: 4
keywords: [external editor, EDITOR, VISUAL, micro, nano, vi, open with, program, copy, config]
screens: [editor/openwith, editor/stillopen, editor/notsaved]
---
# Your own editor

- **Standard editor** in the settings decides whether a file opens here or in your external editor. That is the command from the settings, else `VISUAL`, else `EDITOR`, else the first of micro, nano and vi.
- The editor works on a private copy on this device, also for a file on a host or one that needs sudo. qfiles writes the change back when the editor ends, asks for sudo where it has to, and never overwrites what something else has written meanwhile. Until then your changes are only in the copy.
- If saving fails, your text opens here as unsaved. If the editor ends with an error, such as after `:cq` in vim, the file stays as it was.
- No program runs with sudo. Only if you are logged in as root does your editor run as root too.
- The copy of a file that only root can read lies in memory. macOS has no folder for that, so such a file opens here. An editor qfiles does not know may keep a history of its own.
- An editor with a window of its own has to wait until you close the file, such as `code --wait`.

# On Windows

- Without a setting, `VISUAL` and `EDITOR`, your external editor is Notepad. A console editor takes the terminal, a program with its own window runs beside qfiles.
- The list also offers `Windows default program`, which opens the file as a double click does. qfiles cannot tell when you are done there, so it asks: save first, then `take over`. Files that Windows would run or install, such as `.exe`, `.bat`, `.ps1`, `.vbs`, `.lnk`, `.msi` or `.reg`, are refused.
- A command names an `.exe` or `.com` file, from `PATH` or with its full path, in double quotes where it has spaces: `"C:\Program Files\Notepad++\notepad++.exe" -multiInst`. `.cmd` and `.bat` files are refused, because they would read the file name as a command.
- The copy lies in your temporary folder, which only you and Windows can read. There is no folder in memory. Where a program still holds it, qfiles says so and tries to remove it again when it ends.
- Your editor may keep backups or a history of its own.

# The list of programs

{openwith} in a folder or the viewer lists what the file can open in: the editor of qfiles, your external editor and the programs from `config.yaml` that fit the name. {enter} opens it there.

# While a program has the file

- A program that ends at once, because another window shows the file, brings up the question `take over`. Save in that window first, then {confirm} reads the changes in. {back} removes the copy.
- If saving the changes fails, a question names the reason. `save again` tries once more, and {back} loses your changes. Where the file has changed meanwhile it offers `overwrite` instead.

# Programs from the settings file

A file up to 64 MiB opens in them, and qfiles writes the changes back in the same way.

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
- qfiles goes on beside a program with its own window.
