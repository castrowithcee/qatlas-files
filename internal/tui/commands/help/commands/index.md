---
title: Shell and commands
order: 4
keywords: [shell, terminal, command, run, output, cd]
screens: [output]
---
# Shell

{shell} opens your shell in the shown folder, on the host of the tab. Leave it with `exit`, and qfiles is back as it was and reads the folder again.

# A command on the selection

{command.run} runs a command line in the shown folder and shows its output in a tab of its own.

- `{}` stands for the selected entries, or for the marked one where none is selected. Write it without quotes: every entry arrives as one argument, whatever its name holds. `\{}` stays as it is.
- The line runs through `sh`, so pipes and `&&` work. It cannot ask you anything, use {shell} for that.
- {back} stops the command, and {command.again} runs it once more. The last line shows the exit code.
- Commands run with the rights of the user who is logged in, never with those of sudo.

# Going to the last folder

Set up your shell once, as `qfiles help shell` describes. Then it goes to the last local folder when you quit. {quit.stay} quits without that.
