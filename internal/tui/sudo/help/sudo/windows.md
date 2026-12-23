---
title: Administrator rights on Windows
order: 4
keywords: [Windows, administrator, admin, UAC, User Account Control, elevated, rights, permission, Program Files, SSH]
screens: [sudo/windows]
---
# When qfiles asks

On this device with Windows, administrator rights take the place of sudo. qfiles works with your own rights first. Where they do not do, such as in `C:\Program Files`, it offers to go on with administrator rights. Reading that you did not ask for, such as a preview, never brings up the question.

- The question names the path that was denied and says how long the rights would stay open. {confirm} goes on, and {back} is a no: nothing changes, and the operation fails for lack of rights.
- After your yes, Windows opens a window of its own and asks once more. It mostly wants a yes and no password. Until you answer there, the header says `answer the window of Windows`, and you can go on working in qfiles.
- If you do not see that window, look for a blinking shield in the taskbar. It closes by itself after a while, which counts as a no.

# The window of Windows

Windows tells you there which program wants these rights. Look at it before you agree:

- The program is `qfiles.exe`. The publisher is unknown as long as the file has no signature for Windows.
- The details show the path of the program. It has to be the place where you installed qfiles.
- Agree only if you have just asked qfiles for something yourself. If the window comes up without that, refuse it: it is not from qfiles, whatever name it shows.

# How long it holds

- The settings say how long the rights stay open: for every operation, for some minutes or until qfiles ends. A change counts from the next question on.
- While they are open, the header shows `administrator rights` with the time that is left, and qfiles uses them wherever your own do not do. {sudo.end} ends them, and so does {sudo.end.all}. An operation that runs still finishes, and a new one asks again.
- Deleting with these rights never uses the Recycle Bin. qfiles says so, and deletes for good only after you agree.

# What gets the rights

A second process of qfiles without a window, which only reads and changes files for the qfiles that started it, and ends with it. No editor, no command and no search ever gets these rights.

A harmful program that already runs under your account can control qfiles and so get at these rights once you have agreed. qfiles cannot keep it from that. The same goes for sudo on other systems.

# When it does not work

- **Your account is no administrator:** qfiles names this as the reason and does not ask. Agreeing with the password of another account does not help, since qfiles takes only the rights of your own.
- **A session over SSH on this device:** Windows cannot show its window there, and qfiles says so. If the session has all rights already, it needs no window.
- **qfiles was started as administrator:** it never asks, and the header says `You are administrator`. Everything in it then has these rights, so start it this way only if you have to.
