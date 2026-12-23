---
title: Administrator rights on Windows
order: 4
keywords: [Windows, administrator, admin, standard account, password, UAC, User Account Control, elevated, rights, permission, Program Files, SSH]
screens: [sudo/windows]
---
# When qfiles asks

On this device with Windows, administrator rights take the place of sudo. qfiles works with your own rights first. Where they do not do, such as in `C:\Program Files`, it offers to go on with administrator rights. Reading that you did not ask for, such as a preview, never brings up the question.

- The question names the path that was denied and says how long the rights would stay open. {confirm} goes on, and {back} is a no: nothing changes, and the operation fails for lack of rights.
- After your yes, Windows opens a window of its own and asks once more. If you are an administrator, it mostly wants a yes and no password. Otherwise it wants an administrator account, see below. Until you answer there, the header says `answer the window of Windows`, and you can go on working in qfiles.
- If you do not see that window, look for a blinking shield in the taskbar. It closes by itself after a while, which counts as a no.

# The window of Windows

Windows tells you there which program wants these rights. Look at it before you agree:

- The program is `qfiles.exe`. The publisher is unknown as long as the file has no signature for Windows.
- The details show the path of the program. It has to be the place where you installed qfiles. Name and path do not prove that nobody has changed the file: whoever may write to that folder can put another program there.
- Agree only if you have just asked qfiles for something yourself. If the window comes up without that, refuse it: it is not from qfiles, whatever name it shows.

# With another account

If your account is no administrator, the window wants the name and password of an account that is one. Only Windows asks for them, there and nowhere else: qfiles never does, and never gets to know them. With administrator protection on, Windows takes an account of its own for these rights, also where you are an administrator.

- All that qfiles does with these rights then runs under the other account. What it makes belongs to that account or to the administrators, and Windows writes down that account if it logs such things.
- Whoever gives an administrator account here trusts your account and the file of qfiles with all files of this device, as long as the rights hold. The usual folder of qfiles belongs to your account, and every program under it can change the file. A folder that only administrators can write to is safer.
- How long the rights hold, what the header shows and how you end them stays the same.

# How long it holds

- The settings say how long the rights stay open: for every operation, for some minutes or until qfiles ends. A change counts from the next question on.
- While they are open, the header shows `administrator rights` with the time that is left, and qfiles uses them wherever your own do not do. {sudo.end} ends them, and so does {sudo.end.all}. An operation that runs still finishes, and a new one asks again.
- Deleting with these rights never uses the Recycle Bin. qfiles says so, and deletes for good only after you agree.

# What gets the rights

A second process of qfiles without a window, which only reads and changes files for the qfiles that started it, and ends with it. No editor, no command and no search ever gets these rights.

A harmful program that already runs under your account, or without administrator rights under the other one, cannot simply join in. Under your account it can control qfiles and so get at these rights once you have agreed. qfiles cannot keep it from that. The same goes for sudo on other systems.

# When it does not work

- **The other account cannot open qfiles:** this happens if `qfiles.exe` lies on a drive in the network. Install it on a drive of this device.
- **A drive that only you have connected:** the process with administrator rights does not see it, such as a drive in the network with a letter of its own, and qfiles then says that the entry is missing.
- **Windows gives no administrator rights:** the account that agreed has none, or a policy of this device forbids to ask. Talk to whoever manages it.
- **A session over SSH on this device:** Windows cannot show its window there, and qfiles says so. If the session has all rights already, it needs no window.
- **qfiles was started as administrator:** it never asks, and the header says `You are administrator`. Everything in it then has these rights, so start it this way only if you have to.
