---
title: Vault
order: 3
keywords: [vault, passphrase, recovery key, encrypted, lock, delete]
screens: [vault, vault/locked, vault/open, vault/unlock, vault/passphrase, vault/again, vault/current, vault/renew, vault/recovery, vault/delete]
---
# What it is for

The vault keeps SSH keys, tokens for Git hosts and unsaved changes to protected files encrypted on this device. It is voluntary: without one, qfiles works and never asks for it. It never holds passwords, and it is never copied to a host.

# Open and lock

- {new} in the area Vault creates it.
- qfiles asks for the passphrase only when something needs the vault. {lock} opens or locks it at any time.
- The vault locks by itself after some minutes without use, which the settings change, and when qfiles ends.
- While it is locked, new entries wait encrypted and join the others once it opens.
- The page is empty and says so until a vault exists. A locked vault shows no entries, an open one lists its keys, tokens and unsaved changes.
- `Passphrase or recovery key` is asked hidden. {enter} opens the vault, and after a wrong one it asks again. Where something else needs the vault, the same question comes up by itself, and {back} declines.

# Passphrase and recovery key

Either of them opens the vault, and nothing else does, not even sudo or administrator rights. If you lose both, the content is lost.

- qfiles shows the recovery key once. Keep it away from this device.
- {vault.passphrase} sets a new passphrase with the old one or with the recovery key.

# The questions

- A new passphrase is asked twice. An empty one or two that differ are asked again. The new vault then shows its recovery key.
- To change the passphrase, qfiles asks for the new one twice and then for the passphrase until now or the recovery key. A wrong one is asked again.
- The recovery key shows in a notice, grouped to be written down. {back} closes it, and it never shows again.
- {vault.recovery} first asks `Make a new recovery key?`: {confirm} does it and the old one stops working, {back} leaves it.
- {delete} on an entry asks whether to delete it from the vault: {confirm} deletes it, which cannot be undone, {back} keeps it.
