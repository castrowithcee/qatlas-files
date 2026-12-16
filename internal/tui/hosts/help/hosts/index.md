---
title: Remote hosts
order: 3
keywords: [ssh, host, connection, password, key]
screens: [hosts, hosts/other, hosts/trust, hosts/confirm, hosts/notice, hosts/login]
---
# Hosts

This area lists the hosts of your SSH configuration, also those of included files. {enter} opens the marked one in a new tab, {new} asks for any other, such as `user@host:port`: type it and {enter} opens it in a new tab, and {back} closes the question. A name that is no host is refused. At the start, `qfiles host:path` opens a place on a host.

qfiles connects with the `ssh` of this device, so your configuration, jump hosts, keys and agent work as usual. All tabs of a host share one connection.

# Questions

- What `ssh` asks appears as a dialog, and the dialog names the host it is about. Passwords go only to `ssh` and are not kept.
- A new host key asks whether to trust it. {confirm} lets `ssh` remember the key and connect, {back} refuses and nothing connects.
- A yes or no from `ssh`, such as allowing the use of a key, takes {confirm} for yes and {back} for no.
- A password or passphrase is typed hidden. {enter} hands it to `ssh`, {back} gives up the login. After a wrong one the dialog asks again.
- A notice says what `ssh` waits for, such as a touch on your security key. {back} closes it.
- A question that comes up while you type waits in the header until you press {answer}.
- For a new host, compare the fingerprint before you trust it. qfiles never connects to a host whose key has changed.

# Lost connections

The header says when the connection to the host of a tab is lost, and a click there opens this area. The tabs stay open and {reload} connects again, as does the next thing you do there.
