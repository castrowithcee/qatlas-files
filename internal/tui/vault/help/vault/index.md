---
title: Vault
order: 3
keywords: [vault, SSH key, passphrase, recovery key, encrypted, lock]
screens: [vault]
---
# What it is for

The vault keeps SSH keys and unsaved changes to protected files encrypted on this device. It is voluntary: without one, qfiles works and never asks for it. It never holds passwords, and it is never copied to a host.

# Open and lock

- {vault} opens the page of the vault, and {vault.create} creates it there.
- qfiles asks for the passphrase only when something needs the vault. {lock} opens or locks it at any time.
- The vault locks by itself after some minutes without use, which the settings change, and when qfiles ends.
- While it is locked, new entries wait encrypted and join the others once it opens.

# SSH keys

A key in the vault logs in to hosts without ever being a file on this device. The keys in ~/.ssh and in your ssh-agent go on working beside it.

- {new} makes a new key, {vault.import} takes one from a file. qfiles does not delete that file.
- {vault.public} shows and copies the public half. Put that line into ~/.ssh/authorized_keys on the host.
- {vault.hosts} sets the hosts a key is for. qfiles then asks for the passphrase of the vault once such a host takes the key. A key without hosts is offered to every host, but only while the vault is open.
- A host you forward your agent to never sees the keys of the vault, only your own agent.

# Passphrase and recovery key

Either of them opens the vault, and nothing else does, not even sudo. If you lose both, the content is lost.

- qfiles shows the recovery key once. Keep it away from this device.
- {vault.passphrase} sets a new passphrase with the old one or with the recovery key.
- {vault.recovery} replaces the recovery key while the vault is open.
