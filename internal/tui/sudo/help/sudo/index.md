---
title: sudo
order: 3
keywords: [sudo, root, password, rights, permission]
screens: [sudo, sudo/password]
---
# When qfiles asks

qfiles works with your own rights. Where they do not do, it offers to go on with sudo, on this device as on any other host. On Windows, administrator rights take its place, which have a page of their own. Reading that you did not ask for, such as a preview, never brings up the question.

- The question names the host and the path that was denied, and says how long sudo would stay open there: for this one operation, for some minutes or until qfiles ends.
- Where sudo wants a password, you type it hidden and {enter} sends it. After a wrong one the question comes again. Where sudo wants none, qfiles still asks whether to use it, and {confirm} says yes.
- {back} is a no. Nothing changes, and the operation fails for lack of rights.

# How long it holds

- The settings say how long sudo stays open on a host: for every operation, for some minutes or until qfiles ends. A change counts from the next question on.
- While sudo is open, qfiles reads and changes the files of that host with the rights of root, also in a folder that was closed to you. The header shows `sudo` with the time that is left. {sudo.end} ends sudo on the host of the tab, {sudo.end.all} on all hosts.
- Deleting and overwriting still ask first.

# What gets the rights

Only the file service of OpenSSH runs as root, never qfiles, a shell, git or a search. The password goes to sudo once and is not kept. The service is missing on some hosts: Debian and Ubuntu bring it with the package openssh-sftp-server, RHEL with openssh-server.
