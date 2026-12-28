---
title: Remote hosts
order: 3
keywords: [ssh, host, connection, password, key, install, update, start, remove]
screens: [hosts, hosts/other, hosts/trust, hosts/confirm, hosts/notice, hosts/login, hosts/installed, hosts/install, hosts/path, hosts/remove]
---
# Hosts

This area lists the hosts of your SSH configuration, also those of included files. {enter} opens the marked one in a new tab, {new} asks for any other, such as `user@host:port`: type it and {enter} opens it in a new tab, and {back} closes the question. A name that is no host is refused. At the start, `qfiles host:path` opens a place on a host.

qfiles connects with the `ssh` of this device, so your configuration, jump hosts, keys and agent work as usual. All tabs of a host share one connection.

On Windows `ssh` cannot share one, so qfiles logs in several times and keeps those logins open. With a password the host asks more often, with a key it does not: use one in the vault or in the `ssh-agent` of Windows. With a password, the names of owners and the state of Git in folders show only after a command you have run there. If `ssh` is missing, install the optional feature OpenSSH Client in the settings of Windows, under Optional features.

# qfiles on a host

On a host you often log in to, qfiles can be installed itself. For connected hosts the list shows the version there and whether a newer one is out.

- {hosts.install} installs the newest release on the marked host, or updates it. Before that a dialog names the host, the place and both versions: {confirm} agrees, {back} leaves the host as it is. This device loads and verifies the release, so the host needs no internet.
- A new installation goes to `~/.local/bin`, and an existing one is updated where it lies. In a folder of the system qfiles asks for that and for `sudo` as usual. If anything fails, the version from before stays. The transfer is a job and can be cancelled in the area Jobs.
- If the shell there does not find qfiles, a notice shows the line for its start file, and {back} closes it. qfiles changes no such file.
- {hosts.start} starts qfiles on the host in this terminal. When you quit it, you are back here.
- `remove qfiles` in the command search ({command}) removes the program, its short commands and its manpage after a question: {confirm} removes them, {back} keeps them. Settings and data in `~/.qatlas/files/` stay.
- Another program with the name `qfiles` and one from a package of the host are left alone. A development build of qfiles has no release to install.

# Questions

- What `ssh` asks appears as a dialog, and the dialog names the host it is about. Passwords go only to `ssh` and are not kept.
- A new host key asks whether to trust it. {confirm} lets `ssh` remember the key and connect, {back} refuses and nothing connects.
- A yes or no from `ssh`, such as allowing the use of a key, takes {confirm} for yes and {back} for no.
- A password or passphrase is typed hidden. {enter} hands it to `ssh`, {back} gives up the login. After a wrong one the dialog asks again.
- A notice says what `ssh` waits for, such as a touch on your security key. {back} closes it.
- On Windows, a shell and a qfiles on a host log in themselves. `ssh` then asks right in the terminal.
- A question that comes up while you type waits in the header until you press {answer}.
- For a new host, compare the fingerprint before you trust it. qfiles never connects to a host whose key has changed.

# Lost connections

The header says when the connection to the host of a tab is lost, and a click there opens this area. The tabs stay open and {reload} connects again, as does the next thing you do there.
