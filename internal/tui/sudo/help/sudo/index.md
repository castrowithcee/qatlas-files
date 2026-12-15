---
title: sudo
order: 3
keywords: [sudo, root, password, rights, permission]
---
# When qfiles asks

qfiles works with your own rights. Where they do not do, it offers to go on with sudo, on this device as on any other host. Reading that you did not ask for, such as a preview, never brings up the question.

- Type your password for that host. Where sudo wants none, qfiles still asks whether to use it.
- A no changes nothing. The operation then fails for lack of rights.

# How long it holds

- The settings say how long sudo stays open on a host: for every operation, for some minutes or until qfiles ends. A change counts from the next question on.
- The header shows the time that is left. {sudo.end} ends sudo on the host of the tab, {sudo.end.all} on all hosts.
- Deleting and overwriting still ask first.

# What gets the rights

Only the file service of OpenSSH runs as root, never qfiles, a shell, git or a search. The password goes to sudo once and is not kept. The service is missing on some hosts: Debian and Ubuntu bring it with the package openssh-sftp-server, RHEL with openssh-server.
