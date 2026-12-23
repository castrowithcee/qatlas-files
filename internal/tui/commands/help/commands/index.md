---
title: Shell and commands
order: 4
keywords: [shell, terminal, command, run, output, cd, snippets]
screens: [output, output/running, output/run]
---
# Shell

{shell} opens your shell in the shown folder, on the host of the tab. On a Windows device that is PowerShell 7, or Windows PowerShell where there is no newer one. Leave it with `exit`, and qfiles is back as it was and reads the folder again.

# A command on the selection

{command.run} asks for a command line. The question names the folder, and the selected entries where there are any. {enter} runs it and shows its output in a tab of its own. {back} closes the question. An empty line does nothing.

- `{}` stands for the selected entries, or for the marked one where none is selected. Write it without quotes: every entry arrives as one argument, whatever its name holds. `\{}` stays as it is.
- The line runs through `sh`, so pipes and `&&` work. It cannot ask you anything, use {shell} for that.
- While the command runs, {back} stops it. When it has ended, the last line shows the exit code and {command.again} runs it once more.
- Commands run with the rights of the user who is logged in, never with those of sudo or of an administrator.

# Commands on a Windows device

There the line runs through the same PowerShell as above, without your profile. On every other host it stays `sh`.

- `{}` hands over every entry as an argument of its own here as well. Many cmdlets take only one path that way. For several entries write `Write-Output {} | ForEach-Object { Get-Item -LiteralPath $_ }`.
- A cmdlet takes a path with `[` or `]` for a pattern that can mean other files. With such a name qfiles runs it only where the line says `-LiteralPath`, as in `Remove-Item -LiteralPath {}`.
- `cmd.exe` and its scripts, the `.cmd` and `.bat` files, would read a name with `&`, `^` or `%` as a part of the command. qfiles does not start them with one.
- Stopping a command ends every program it has started.
- Snippets marked for PowerShell run there, see below.
- Windows PowerShell and PowerShell before 7.3 would take a value with a quote, or one with a space and a backslash at its end, for several arguments of a program. qfiles does not start the program then.

# Snippets

A snippet is a command stored under a name, with tags and, if you like, a file name pattern. {command.snippets} lists the snippets, filters them as you type and runs the chosen one in the shown folder, on the host of the tab, just like {command.run}. The command search also finds each snippet by its name.

- Each snippet is written for one shell, chosen in the form: `sh` or PowerShell. On a Windows device, in its local folders, only PowerShell snippets appear, and they run in PowerShell. On other hosts and systems only the others appear. This goes for the list, the command search and the keys of snippets. Saving from {command.run} takes the shell of that folder.

- `{}` stands for the selected entries as above. A name in double braces in the command asks for a value before the run. A snippet that asks first shows the command with its values.
- A snippet with a pattern appears only where every selected entry matches it.
- To save one, press {save} in the question of {command.run}. A name in double braces outside quotes becomes a value to ask for, and inside quotes the form refuses it. A name that exists is replaced only after a question.
- A snippet can have a key of its own, given in the field of the form: a character or a function key that no action of qfiles has. In a folder, pressing it runs the snippet as choosing it in the list does, and {keys} and {command.snippets} show it. A key that is taken, reserved or unusable, or that another snippet holds, is named when qfiles starts or when you save, and that snippet stays in the list without it. Keys for other tools stay as they are.
- The snippets are in `~/.qatlas/snippets.yaml`, which the tools of the series share, or in the folder named by QFILES_DIR. A file that cannot be read or that a newer version wrote is never written.

# Going to the last folder

Set up your shell once, as `qfiles help shell` describes. Then it goes to the last local folder when you quit. {quit.stay} quits without that.
