---
title: Remote hosts
order: 3
keywords: [ssh, host, connection, password, key]
screens: [hosts]
---
# Hosts

This area lists the hosts of your SSH configuration, also those of included files. {enter} opens the marked one in a new tab, {new} any other, such as `user@host:port`. At the start, `qfiles host:path` opens a place on a host.

qfiles connects with the `ssh` of this device, so your configuration, jump hosts, keys and agent work as usual. All tabs of a host share one connection.

# Questions

- What `ssh` asks appears as a dialog. Passwords go only to `ssh` and are not kept.
- A question that comes up while you type waits in the header until you press {answer}.
- For a new host, compare the fingerprint before you trust it. qfiles never connects to a host whose key has changed.

# Lost connections

The header says when the connection to the host of a tab is lost, and a click there opens this area. The tabs stay open and {reload} connects again, as does the next thing you do there.
